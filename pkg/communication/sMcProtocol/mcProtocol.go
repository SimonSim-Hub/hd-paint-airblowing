package sMcProtocol

import (
	"fmt"
	"github.com/future-architect/go-mcprotocol/mcp"
	"iotedge-master/pkg/common/sConfig"
	"iotedge-master/pkg/common/sSystemLog"
	"iotedge-master/pkg/communication/sCommon"
	"sort"
	"strconv"
	"time"
)

// MCProtocolClient 구조체는 MC Protocol TCP 클라이언트를 정의합니다.
type MCProtocolClient struct {
	client mcp.Client
}

// InitMCProtocolClient 함수는 주어진 네트워크 설정을 사용하여 MC Protocol TCP 클라이언트를 초기화하고 연결합니다.
func InitMCProtocolClient(network *sConfig.MCProtocolNetwork) (*MCProtocolClient, error) {
	client, err := mcp.New3EClient(network.IP, network.Port, mcp.NewLocalStation())
	if err != nil {
		sSystemLog.Fmt("MC Protocol TCP 클라이언트 초기화 실패: %v", err)
		sSystemLog.Errorf("MC Protocol TCP 클라이언트 초기화 실패: %v", err)
		return nil, err
	}

	// Health Check 무한 재시도
	for {
		if err := client.HealthCheck(); err != nil {
			sSystemLog.Fmt("MC Protocol 클라이언트 연결 확인 실패: %v", err)
			sSystemLog.Errorf("MC Protocol 클라이언트 연결 확인 실패: %v", err)
			time.Sleep(1 * time.Second)
		} else {
			break
		}
	}

	sSystemLog.Infof("MC Protocol TCP 클라이언트 초기화 성공: IP %s, Port %d", network.IP, network.Port)
	sSystemLog.Fmt("MC Protocol TCP 클라이언트 초기화 성공: IP %s, Port %d", network.IP, network.Port)
	return &MCProtocolClient{client: client}, nil
}

// Read 함수는 지정된 주소에서 지정된 길이만큼 데이터를 읽습니다.
func (c *MCProtocolClient) Read(address string, length uint16) ([]byte, error) {
	var data []byte
	var err error

	sSystemLog.Fmt("Address: %s, Length: %d", address, length)

	deviceName := string(address[0])
	offset, err := strconv.ParseInt(address[1:], 10, 64)
	if err != nil {
		return nil, fmt.Errorf("주소 오프셋 파싱 실패: %v", err)
	}

	switch deviceName {
	case "D":
		data, err = c.client.Read("D", offset, int64(length))
	case "B":
		data, err = c.client.BitRead("B", offset, int64(length))
	default:
		err = fmt.Errorf("지원되지 않는 주소 형식: %s", address)
	}

	if err != nil {
		sSystemLog.Errorf("MC Protocol 데이터 읽기 실패: 주소=%s, 길이=%d, 오류: %v", address, length, err)
		return nil, err
	}

	registerBinary, err := mcp.NewParser().Do(data)
	if err != nil {
		sSystemLog.Errorf("데이터 파싱 실패: %v", err)
		return nil, err
	}

	return registerBinary.Payload, nil
}

// ReadAndProcessMCProtocolBlocks 함수는 D 번지와 B 번지 데이터를 각각 1개의 블록으로 읽고 처리합니다.
func ReadAndProcessMCProtocolBlocks(client *MCProtocolClient, tags []sConfig.Tag, networkCode string) error {
	// D 영역 처리 (1 블록으로 처리)
	dTags := filterTagsByDevice(tags, networkCode, "D")
	if len(dTags) > 0 {
		dBlock := calculateSingleBlock(dTags, "D")
		if err := processBlock(client, dBlock); err != nil {
			return err
		}
	}

	// B 영역 처리 (1 블록으로 처리)
	bTags := filterTagsByDevice(tags, networkCode, "B")
	if len(bTags) > 0 {
		bBlock := calculateSingleBlock(bTags, "B")
		if err := processBlock(client, bBlock); err != nil {
			return err
		}
	}
	return nil
}

// filterTagsByDevice 함수는 주어진 네트워크 코드와 장치 이름(D 또는 B)에 해당하는 태그를 필터링합니다.
func filterTagsByDevice(tags []sConfig.Tag, networkCode string, tagType string) []sConfig.Tag {
	var filteredTags []sConfig.Tag
	for _, tag := range tags {
		// networkCode가 동일하고, deviceName (첫 글자)이 태그 주소와 일치하는지 확인
		if tag.ParentCode == networkCode && string(tag.Address[0]) == tagType {
			filteredTags = append(filteredTags, tag)
		}
	}
	return filteredTags
}

// calculateSingleBlock 함수는 주어진 태그 목록을 연속된 하나의 데이터 블록으로 계산합니다.
func calculateSingleBlock(tags []sConfig.Tag, tagType string) DataBlock {
	if len(tags) == 0 {
		sSystemLog.Fmt("%s 태그가 없습니다.", tagType)
		return DataBlock{}
	}

	// 태그의 주소(Address)를 기준으로 오름차순 정렬
	sort.Slice(tags, func(i, j int) bool {
		addr1, _ := strconv.Atoi(tags[i].Address[1:]) // 주소의 첫 글자를 제외한 숫자를 가져옴 (예: 'D10'에서 '10'을 추출)
		addr2, _ := strconv.Atoi(tags[j].Address[1:]) // 두 번째 태그의 주소 숫자 추출
		return addr1 < addr2                          // 숫자를 비교하여 태그를 오름차순 정렬
	})

	// 시작 주소는 첫 번째 태그의 주소
	startAddr, _ := strconv.Atoi(tags[0].Address[1:])
	// 끝 주소는 마지막 태그의 주소 + 해당 태그의 길이 - 1
	lastAddr, _ := strconv.Atoi(tags[len(tags)-1].Address[1:])
	lastLength := sCommon.GetMCProtocolRegisterLength(tags[len(tags)-1])

	// 블록의 총 길이: 마지막 태그의 주소 + 해당 태그의 길이 - 첫 번째 태그의 주소
	totalLength := uint16(lastAddr-startAddr) + uint16(lastLength)

	return DataBlock{
		TagType:      tagType,     // "D" 또는 "B"
		StartAddress: startAddr,   // 블록의 시작 주소
		Length:       totalLength, // 블록의 길이 (워드 단위)
		Tags:         tags,        // 블록 내 태그 목록
	}
}

// processBlock 함수는 주어진 데이터 블록을 읽고 태그와 매핑합니다.
func processBlock(client *MCProtocolClient, block DataBlock) error {
	startAddr := block.StartAddress

	// 주소 차이에 따라 길이를 구함
	length := block.Length

	// 태그 유형에 따라 읽기 함수 분기
	var data []byte
	var err error
	if block.TagType == "D" {
		data, err = client.Read(fmt.Sprintf("D%d", startAddr), length)
	} else if block.TagType == "B" {
		data, err = client.Read(fmt.Sprintf("B%d", startAddr), length)
	} else {
		err = fmt.Errorf("지원되지 않는 태그 유형: %s", block.TagType)
	}

	if err != nil {
		sSystemLog.Errorf("MC Protocol 데이터 블록 읽기 실패: 시작주소=%d, 길이=%d, 오류: %v", startAddr, length, err)
		return err
	}

	// 블록 데이터를 블록 내 태그에 매핑
	mapBlockDataToTags(data, block.Tags, startAddr)
	return nil
}

// mapBlockDataToTags 함수는 읽어온 데이터를 태그와 매핑합니다.
func mapBlockDataToTags(data []byte, tags []sConfig.Tag, startAddress int) {
	for _, tag := range tags {
		address, _ := strconv.Atoi(tag.Address[1:])
		if address >= startAddress && address < startAddress+len(data)/2 {
			tagData := data[(address-startAddress)*2 : (address-startAddress+1)*2]

			// 태그 데이터를 변환하고 매핑하는 로직
			value, err := sCommon.ConvertBytesToTagType(tagData, tag.Type)
			if err != nil {
				sSystemLog.Errorf("데이터 변환 실패: 이름=%s, 주소=%s, 오류=%v", tag.Name, tag.Address, err)
				continue
			}

			var scaledValue interface{} = value
			if tag.Scaling {
				scaledValue = sCommon.ApplyScaling(value, tag.Scale, tag.Offset)
			}

			sCommon.CurrentTagDataMap.Store(tag.Code, sCommon.TagData{
				TagInfo: tag,
				Value:   scaledValue,
			})
		}
	}
}

// DataBlock 구조체는 데이터 블록의 시작 주소, 길이, 그리고 해당하는 태그 목록을 정의합니다.
type DataBlock struct {
	TagType      string        // "D" 또는 "B" 등의 태그 유형
	StartAddress int           // 블록의 시작 주소
	Length       uint16        // 블록의 길이 (워드 단위)
	Tags         []sConfig.Tag // 블록에 포함된 태그 목록
}

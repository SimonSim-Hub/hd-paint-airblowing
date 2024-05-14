package sModbus

import (
	"encoding/binary"
	"fmt"
	"github.com/goburrow/modbus"
	"iotedge-master/pkg/common/sConfig"
	"iotedge-master/pkg/common/sSystemLog"
	"iotedge-master/pkg/communication/sCommon"
	"sort"
	"strconv"
	"time"
)

// DataBlock 구조체는 데이터 블록의 시작 주소와 끝 주소를 정의합니다.
type DataBlock struct {
	Start uint16
	End   uint16
}

// Client 인터페이스는 Modbus 클라이언트의 기본 기능을 정의합니다.
type Client interface {
	ReadInputRegisters(address uint16, quantity uint16) ([]byte, error)
	ReadHoldingRegisters(address uint16, quantity uint16) ([]byte, error)
}

// InitModbusClient 함수는 주어진 네트워크 설정을 사용하여 Modbus TCP 클라이언트를 초기화하고 연결합니다.
func InitModbusClient(network *sConfig.ModbusTCPNetwork) (modbus.Client, error) {
	// Modbus TCP 클라이언트 핸들러 설정
	handler := modbus.NewTCPClientHandler(fmt.Sprintf("%s:%d", network.IP, network.Port))
	handler.Timeout = time.Duration(network.Timeout) * time.Millisecond // 네트워크 설정에서 지정한 타임아웃 적용
	handler.SlaveId = byte(network.SlaveID)                             // 슬레이브 ID 설정

	// 핸들러를 통한 연결 시도
	err := handler.Connect()
	if err != nil {
		sSystemLog.Errorf("Modbus TCP 연결 실패: IP %s, Port %d, 오류: %v", network.IP, network.Port, err)
		return nil, err
	}

	// 연결 성공 로그
	sSystemLog.Infof("Modbus TCP 연결 성공: IP %s, Port %d", network.IP, network.Port)
	return modbus.NewClient(handler), nil
}

// ReadAndProcessModbusData 함수는 Modbus에서 데이터를 읽고, 해당 데이터를 처리합니다.
func ReadAndProcessModbusData(client Client, tags []sConfig.Tag, networkCode string) error {
	dataBlocks := calculateDataBlocks(tags, networkCode) // 데이터 블록 계산

	for _, block := range dataBlocks {
		startAddress := block.Start
		quantity := uint16(block.End - block.Start + 1)

		var results []byte
		var err error

		// 주소 범위에 따라 적절한 Modbus 함수 호출
		if startAddress >= 30000 && startAddress < 40000 {
			results, err = client.ReadInputRegisters(startAddress-30001, quantity)
		} else if startAddress >= 40000 && startAddress < 50000 {
			// sSystemLog.Fmt("태그 데이터: 코드=%s, 시작_PLC=%v, 시작_TAG=%v, 길이=%v", networkCode, startAddress-40000, startAddress, quantity)

			results, err = client.ReadHoldingRegisters(startAddress-40001, quantity)
		} else {
			sSystemLog.Warnf("잘못된 주소 범위: %v", startAddress)
			sSystemLog.Fmt("잘못된 주소 범위: %v", startAddress)
			continue
		}

		if err != nil {
			sSystemLog.Errorf("Modbus 데이터 읽기 실패: %v, 주소 범위 %d-%d", err, startAddress, startAddress+quantity-1)
			sSystemLog.Fmt("Modbus 데이터 읽기 실패: %v, 주소 범위 %d-%d", err, startAddress, startAddress+quantity-1)
			return fmt.Errorf("Modbus 데이터 읽기 실패: %v", err)
		}

		// 읽은 데이터를 16비트 정수 배열로 변환
		var results16 []uint16
		for i := 0; i < len(results); i += 2 {
			if i+1 < len(results) {
				results16 = append(results16, binary.BigEndian.Uint16(results[i:i+2]))
			}
		}

		// 태그 데이터와 맵핑
		mapTagData(results16, tags, startAddress)
	}

	return nil
}

// mapTagData 함수는 16비트 결과 배열을 사용하여 각 태그 데이터와 맵핑합니다.
func mapTagData(results16 []uint16, tags []sConfig.Tag, startAddress uint16) {
	for _, tag := range tags {
		tagAddressInt, err := strconv.Atoi(tag.Address)
		if err != nil {
			sSystemLog.Errorf("태그 주소 파싱 실패: 이름=%s, 주소=%s, 오류=%v", tag.Name, tag.Address, err)
			sSystemLog.Fmt("태그 주소 파싱 실패: 이름=%s, 주소=%s, 오류=%v", tag.Name, tag.Address, err)
			continue
		}

		// 주소 계산 시 -1을 적용하여 1 기반 주소를 0 기반으로 변환
		addressOffset := tagAddressInt - int(startAddress)
		if addressOffset < 0 || addressOffset >= len(results16) {
			sSystemLog.Warnf("주소 범위 초과: 태그=%s, 주소=%d, 시작 주소=%d", tag.Name, tagAddressInt, startAddress)
			// sSystemLog.Fmt("주소 범위 초과: 태그=%s, 주소=%d, 시작 주소=%d, OFF=%d", tag.Name, tagAddressInt, startAddress, addressOffset)
			continue
		}

		// 필요한 바이트 수 계산
		byteCount := getByteCountForType(tag.Type, int(tag.Length))
		dataBytes := make([]byte, byteCount)

		// 바이트 배열을 채우는 과정
		for i := 0; i < byteCount/2; i++ {
			if (addressOffset + i) < len(results16) {
				binary.BigEndian.PutUint16(dataBytes[i*2:], results16[addressOffset+i])
			}
		}

		// 필요에 따라 바이트 스왑 수행
		if tag.ByteSwap {
			swappedBytes, err := sCommon.SwapBytes(dataBytes)
			if err != nil {
				sSystemLog.Errorf("바이트 스왑 실패: %v", err)
				sSystemLog.Fmt("바이트 스왑 실패: %v", err)
				continue
			}
			dataBytes = swappedBytes
		}

		// 데이터 타입에 따라 변환
		value, err := sCommon.ConvertBytesToTagType(dataBytes, tag.Type)
		if err != nil {
			sSystemLog.Errorf("데이터 변환 실패: 이름=%s, 주소=%s, 오류=%v", tag.Name, tag.Address, err)
			sSystemLog.Fmt("데이터 변환 실패: 이름=%s, 주소=%s, 오류=%v", tag.Name, tag.Address, err)
			continue
		}

		// 스케일링 적용
		var scaledValue interface{} = value
		if tag.Scaling {
			scaledValue = sCommon.ApplyScaling(value, tag.Scale, tag.Offset)
		}

		// 결과 로그 출력
		sSystemLog.Fmt("태그 데이터: 이름=%s, 타입=%s, 주소=%v, 값=%v, 스케일된 값=%v", tag.Name, tag.Type, tagAddressInt, value, scaledValue)
	}
}

// calculateDataBlocks 함수는 주어진 태그 배열에서 데이터 블록을 계산합니다.
func calculateDataBlocks(tags []sConfig.Tag, networkCode string) []DataBlock {
	var blocks []DataBlock
	if len(tags) == 0 {
		sSystemLog.Infof("태그 배열이 비어있습니다.")
		return blocks
	}

	// 네트워크 코드에 해당하는 태그만 필터링
	filteredTags := []sConfig.Tag{}
	for _, tag := range tags {
		if tag.ParentCode == networkCode {
			filteredTags = append(filteredTags, tag)
		}
	}

	if len(filteredTags) == 0 {
		sSystemLog.Infof("네트워크 코드 %s에 해당하는 태그가 없습니다.", networkCode)
		return blocks
	}

	// 주소 순으로 태그 정렬
	sort.Slice(filteredTags, func(i, j int) bool {
		addr1, _ := strconv.Atoi(filteredTags[i].Address)
		addr2, _ := strconv.Atoi(filteredTags[j].Address)
		return addr1 < addr2
	})

	start := 0
	end := 0
	maxRegisterCount := 125
	lastEndAddress := 0

	for i, tag := range filteredTags {
		address, _ := strconv.Atoi(tag.Address)
		endAddress := calculateTagEndAddress(address, tag)

		if start == 0 {
			start = address
			end = endAddress
		} else if address-lastEndAddress > 125 || endAddress-start+1 > maxRegisterCount {
			blocks = append(blocks, DataBlock{Start: uint16(start), End: uint16(end)})
			start = address
			end = endAddress
		} else if end < endAddress {
			if endAddress-start+1 > maxRegisterCount {
				blocks = append(blocks, DataBlock{Start: uint16(start), End: uint16(end)})
				start = address
			}
			end = endAddress
		}

		lastEndAddress = endAddress

		if i == len(filteredTags)-1 {
			blocks = append(blocks, DataBlock{Start: uint16(start), End: uint16(end)})
		}
	}

	return blocks
}

// calculateTagEndAddress 함수는 주어진 시작 주소와 태그 정보를 기반으로 해당 태그의 끝 주소를 계산합니다.
func calculateTagEndAddress(startAddress int, tag sConfig.Tag) int {
	readLength := sCommon.GetRegisterLength(tag) // 태그 타입에 따라 필요한 레지스터 길이를 반환
	return startAddress + readLength - 1
}

// getByteCountForType 함수는 데이터 타입과 길이를 기반으로 필요한 바이트 수를 계산합니다.
func getByteCountForType(dataType string, length int) int {
	switch dataType {
	case "int16", "uint16": // 16비트 정수 타입
		return 2
	case "int32", "uint32", "float": // 32비트 정수 또는 부동소수점 타입
		return 4
	case "double": // 64비트 부동소수점 타입
		return 8
	case "string": // 문자열 타입, 길이는 문자 수에 따라 결정
		return length
	default: // 기본적으로 2바이트를 가정
		return 2
	}
}

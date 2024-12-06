package sReadTagData

import (
	"github.com/goburrow/modbus"
	"iotedge-master/pkg/common/sConfig"
	"iotedge-master/pkg/common/sSystemLog"
	"iotedge-master/pkg/communication/sMcProtocol"
	"iotedge-master/pkg/communication/sModbus"
	"time"
)

// InitReadTagData 모니터링 시스템을 초기화하고 설정된 간격에 따라 네트워크에서 데이터를 읽습니다.
func InitReadTagData() {
	sSystemLog.Infof("모니터링 시스템 초기화를 시작합니다.")

	// 디바이스 설정을 로드합니다.
	devices, err := sConfig.ReadDevicesConfig(sConfig.ConfigPaths["devices"])
	if err != nil {
		sSystemLog.Errorf("디바이스 설정 로드에 실패했습니다: %v", err)
		return
	}

	// 네트워크 설정을 로드합니다.
	networks, err := sConfig.ReadNetworksConfig(sConfig.ConfigPaths["networks"])
	if err != nil {
		sSystemLog.Errorf("네트워크 설정 로드에 실패했습니다: %v", err)
		return
	}

	// 각 활성화된 디바이스에 대한 네트워크 데이터를 주기적으로 읽습니다.
	for _, device := range devices {
		if device.Enabled {
			for _, network := range networks {
				switch net := network.(type) {
				case *sConfig.ModbusTCPNetwork:
					if net.ParentCode == device.Code {
						go monitorModbusTCPSettings(net)
					}
				case *sConfig.OPCUANetwork:
					if net.ParentCode == device.Code {
						go monitorOPCUASettings(net)
					}
				case *sConfig.MCProtocolNetwork: // MCProtocol 지원 추가
					if net.ParentCode == device.Code {
						go monitorMCProtocolSettings(net)
					}
				}
			}
		}
	}

	sSystemLog.Infof("모니터링 시스템 초기화가 완료되었습니다.")
}

// monitorModbusTCPSettings 함수는 Modbus TCP 네트워크의 태그 데이터를 읽습니다.
func monitorModbusTCPSettings(network *sConfig.ModbusTCPNetwork) {
	var client modbus.Client
	var err error

	for {
		client, err = sModbus.InitModbusClient(network)
		if err == nil {
			break
		}

		sSystemLog.Errorf("Modbus TCP 클라이언트 초기화 실패, 재시도 중: %v", err)
		sSystemLog.Fmt("Modbus TCP 클라이언트 초기화 실패, 재시도 중: %v", err)

		retryInterval := time.Second * 2 // 10초마다 재시도
		time.Sleep(retryInterval)        // 다음 재시도까지 대기
	}

	ticker := time.NewTicker(time.Duration(network.Interval) * time.Millisecond)
	defer ticker.Stop()

	// 전체 태그 목록을 로드합니다.
	tags, err := sConfig.ReadTagsConfig()
	if err != nil {
		sSystemLog.Errorf("태그 정보 로드 실패: %v", err)
		return
	}

	// ModbusTCP 네트워크에 해당하는 태그만 필터링합니다.
	modbusTags := filterTagsByNetworkCode(tags, network.Code)

	for range ticker.C {
		if err := sModbus.ReadAndProcessModbusData(client, modbusTags, network.Code); err != nil {
			sSystemLog.Errorf("Modbus 데이터 처리 중 에러: %v", err)
		}
	}
}

func monitorOPCUASettings(network *sConfig.OPCUANetwork) {
	if !network.RestApiUseYN {
		sSystemLog.Infof("%s 네트워크 사용 설정이 비활성화됨", network.Name)
		return
	}

	sSystemLog.Infof("%s OPC UA 네트워크 모니터링 시작", network.Name)
	ticker := time.NewTicker(time.Duration(network.Interval) * time.Millisecond)
	defer ticker.Stop()

	tags, err := sConfig.ReadTagsConfig()
	if err != nil {
		sSystemLog.Errorf("태그 정보 로드 실패: %v", err)
		return
	}

	for range ticker.C {
		for _, tag := range tags {
			if tag.ParentCode == network.Code {
				// sSystemLog.Fmt("태그 정보: 이름=%s, 코드=%s, 주소=%s, 타입=%s, 길이=%d, 스케일링=%t, 스케일=%.2f, 오프셋=%.2f, 바이트 스왑=%t", tag.Name, tag.Code, tag.Address, tag.Type, tag.Length, tag.Scaling, tag.Scale, tag.Offset, tag.ByteSwap)
			}
		}
	}
}

// monitorMCProtocolSettings 함수는 MC Protocol 네트워크의 태그 데이터를 읽습니다.
func monitorMCProtocolSettings(network *sConfig.MCProtocolNetwork) {
	client, err := sMcProtocol.InitMCProtocolClient(network)
	if err != nil {
		sSystemLog.Errorf("MC Protocol 클라이언트 초기화 실패: %v", err)
		return
	}

	ticker := time.NewTicker(time.Duration(network.Interval) * time.Millisecond)
	defer ticker.Stop()

	// 전체 태그 목록을 로드합니다.
	tags, err := sConfig.ReadTagsConfig()
	if err != nil {
		sSystemLog.Errorf("태그 정보 로드 실패: %v", err)
		return
	}

	// MC Protocol 네트워크에 해당하는 태그만 필터링합니다.
	mcTags := filterTagsByNetworkCode(tags, network.Code)

	for range ticker.C {
		if err := sMcProtocol.ReadAndProcessMCProtocolBlocks(client, mcTags, network.Code); err != nil {
			sSystemLog.Errorf("MC Protocol 데이터 처리 중 에러: %v", err)
		}
	}
}

// filterTagsByNetworkCode 함수는 주어진 네트워크 코드에 해당하는 태그만 반환합니다.
func filterTagsByNetworkCode(tags []sConfig.Tag, networkCode string) []sConfig.Tag {
	var filteredTags []sConfig.Tag
	for _, tag := range tags {
		if tag.ParentCode == networkCode {
			filteredTags = append(filteredTags, tag)
		}
	}
	return filteredTags
}

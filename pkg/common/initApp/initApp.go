package initApp

import (
	"iotedge-master/pkg/common/globals/deviceInfo"
	"iotedge-master/pkg/communication/restAPI/configRestAPI"
	"iotedge-master/pkg/config"
	"iotedge-master/pkg/logger"
	"iotedge-master/pkg/monitoring"
)

// Init ***************************************************************************************
// ********** 기능		: iotedge-master 프로그램 초기화
// ********** INPUT		: 없음
// ********** OUTPUT	: 없음
// ********** 비고		: 로깅, MAC 주소 조회, REST API 초기화, 설정 파일 로드 및 장치 모니터링
// ********************************************************************************************
func Init() {
	log := logger.GetLogger()
	log.Info("[pkg/common/initApp/init.go] [Init()] iotedge-master 프로그램 초기화 시작")

	// MAC 주소 조회
	var err error
	deviceInfo.MACAddress, err = deviceInfo.GetMACAddress()
	if err != nil {
		log.Errorf("[pkg/common/initApp/init.go] [Init()] MAC Address 조회 실패: %v", err)
	} else {
		log.Debug("[pkg/common/initApp/init.go] [Init()] MAC Address 조회 성공")
	}

	// REST API 초기화 시작
	log.Debug("[pkg/common/initApp/init.go] [Init()] REST API 초기화 시작")
	go configRestAPI.Init()

	// 설정 파일 로드
	log.Debug("[pkg/common/initApp/init.go] [Init()] 설정 파일 로드 시작")
	configData, err := config.InitConfig("config/devices.json", "config/networks.json", "config/tags.json")
	if err != nil {
		log.Errorf("[pkg/common/initApp/init.go] [Init()] 설정파일 초기화 오류: %v", err)
	} else {
		log.Info("[pkg/common/initApp/init.go] [Init()] 설정파일 로드 성공")
	}

	// 장치 및 네트워크 모니터링 초기화
	for _, device := range configData.Devices {
		if device.Enabled {
			for _, rawNetwork := range configData.Networks {
				switch n := rawNetwork.(type) {
				case *config.ModbusTCPNetwork:
					if n.Device == device.Name {
						logger.LogInfoWithThrottle("[pkg/common/initApp/init.go] [Init()] modbus monitoring : [%s] 스레드 시작", device.Name)
						go monitoring.MonitorModbusTCPAndReadTags(n, configData.Tags)
					}
				case *config.OPCUANetwork:
					if n.Device == device.Name {
						logger.LogInfoWithThrottle("[pkg/common/initApp/init.go] [Init()] opcua monitoring : [%s] 스레드 시작", device.Name)
						go monitoring.MonitorOPCUAAndReadTags(n, configData.Tags)
					}
				default:
					log.Debug("[pkg/common/initApp/init.go] [Init()] 알 수 없는 네트워크 유형 감지")
				}
			}
		} else {
			log.Debugf("[pkg/common/initApp/init.go] [Init()] 비활성화된 장치: %s", device.Name)
		}
	}

	// 무한 대기 상태로 전환하여 프로그램 종료 방지
	log.Info("[pkg/common/initApp/init.go] [Init()] 초기화 완료. 서비스 대기 중...")
	select {}
}

package initApp

import (
	"iotedge-master/pkg/common/globals/deviceInfo"
	"iotedge-master/pkg/config"
	"iotedge-master/pkg/logger"
	"iotedge-master/pkg/monitoring"
	"iotedge-master/pkg/restAPI/configRestAPI"
)

func Init() {
	log := logger.GetLogger()
	log.Info("[initApp/init.go] [Init()] iotedge-master 프로그램 초기화 시작")

	var err error
	deviceInfo.MACAddress, err = deviceInfo.GetMACAddress()
	if err != nil {
		log.Errorf("[initApp/init.go] [Init()] MAC Address 조회 실패: %v", err)
	}

	go configRestAPI.Init()

	configData, err := config.InitConfig("config/devices.json", "config/networks.json", "config/tags.json")
	if err != nil {
		log.Errorf("[initApp/init.go] [Init()] 설정파일 초기화 오류: %v", err)
	}

	for _, device := range configData.Devices {
		if device.Enabled {
			for _, rawNetwork := range configData.Networks {
				switch n := rawNetwork.(type) {
				case *config.ModbusTCPNetwork:
					if n.Device == device.Name {
						log.Infof("[initApp/init.go] [Init()] modbus monitoring : [%s] 스레드 시작", device.Name)
						go monitoring.MonitorModbusTCPAndPrintTags(n, configData.Tags)
					}
				case *config.OPCUANetwork:
					if n.Device == device.Name {
						log.Infof("[initApp/init.go] [Init()] opcua monitoring : [%s] 스레드 시작", device.Name)
						go monitoring.MonitorOPCUAAndPrintTags(n, configData.Tags)
					}
				}
			}
		}
	}

	select {}
}

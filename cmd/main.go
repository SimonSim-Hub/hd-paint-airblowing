package main

import (
	"iotedge-master/pkg/config"
	"iotedge-master/pkg/logger"
	"iotedge-master/pkg/monitoring"
	"iotedge-master/pkg/restAPI/configRestAPI"
)

var log = logger.GetLogger()

func main() {
	log.Info("[cmd/main/main.go] [main()] iotedge-master 프로그램 시작")

	go configRestAPI.Init()

	configData, err := config.InitConfig("config/devices.json", "config/networks.json", "config/tags.json")
	if err != nil {
		log.Error("[cmd/main/main.go] [main()] 설정파일 초기화 오류: %v", err)
	}

	for _, device := range configData.Devices {
		if device.Enabled {
			for _, rawNetwork := range configData.Networks {
				switch n := rawNetwork.(type) {
				case *config.ModbusTCPNetwork:
					if n.Device == device.Name {
						log.Infof("[cmd/main/main.go] [main()] modbus monitoring : [%s] 스레드 시작", device.Name)
						go monitoring.MonitorModbusTCPAndPrintTags(n, configData.Tags)
					}
				case *config.OPCUANetwork:
					if n.Device == device.Name {
						log.Infof("[cmd/main/main.go] [main()] opcua monitoring : [%s] 스레드 시작", device.Name)
						go monitoring.MonitorOPCUAAndPrintTags(n, configData.Tags)
					}
				}
			}
		}
	}

	select {}
}

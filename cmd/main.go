package main

import (
	"iotedge-master/pkg/config"
	"iotedge-master/pkg/monitoring"
	"iotedge-master/pkg/restAPI/configRestAPI"
	"log"
)

func main() {
	go configRestAPI.Init()

	configData, err := config.InitConfig("config/devices.json", "config/networks.json", "config/tags.json")
	if err != nil {
		log.Fatalf("Failed to initialize config: %v", err)
	}

	for _, device := range configData.Devices {
		if device.Enabled {
			for _, rawNetwork := range configData.Networks {
				switch n := rawNetwork.(type) {
				case *config.ModbusTCPNetwork:
					if n.Device == device.Name {
						go monitoring.MonitorModbusTCPAndPrintTags(n, configData.Tags)
					}
				case *config.OPCUANetwork:
					if n.Device == device.Name {
						go monitoring.MonitorOPCUAAndPrintTags(n, configData.Tags)
					}
				}
			}
		}
	}

	select {}
}

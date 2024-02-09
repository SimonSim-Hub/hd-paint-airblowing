package main

import (
	"iotedge-master/pkg/config"
	"iotedge-master/pkg/monitoring" // 새로 생성한 monitoring 패키지를 import
	"iotedge-master/pkg/restAPI/configRestAPI"
	"log"
)

func main() {
	go configRestAPI.Init() // restAPI 서버 초기화 및 실행

	// 설정 파일 읽기 로직은 유지
	devices, err := config.ReadDevicesConfig("config/devices.json")
	if err != nil {
		log.Fatalf("Failed to read devices config: %v", err)
	}

	rawNetworks, err := config.ReadNetworksConfig("config/networks.json")
	if err != nil {
		log.Fatalf("Failed to read networks config: %v", err)
	}

	tags, err := config.ReadTagsConfig("config/tags.json")
	if err != nil {
		log.Fatalf("Failed to read tags config: %v", err)
	}

	// 네트워크 모니터링 및 태그 정보 출력 로직
	for _, device := range devices {
		if device.Enabled {
			for _, rawNetwork := range rawNetworks {
				switch n := rawNetwork.(type) {
				case *config.ModbusTCPNetwork:
					if n.Device == device.Name {
						go monitoring.MonitorModbusTCPAndPrintTags(n, tags)
					}
				case *config.OPCUANetwork:
					if n.Device == device.Name {
						go monitoring.MonitorOPCUAAndPrintTags(n, tags)
					}
				}
			}
		}
	}

	// 메인 고루틴이 종료되지 않도록 대기
	select {}
}

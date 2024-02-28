package monitoring

import (
	"iotedge-master/pkg/common/config"
	timeUtil "iotedge-master/pkg/common/util/time"
	"iotedge-master/pkg/communication/modbus"
	"iotedge-master/pkg/logger"
	"iotedge-master/pkg/workers/common"
	"iotedge-master/pkg/workers/monitoring"
	"sync"
	"time"
)

var (
	log           = logger.GetLogger()
	workerConfigs []common.WorkerConfigEntry
)

func InitMonitoring() {
	log.Infof("[pkg/monitoring/monitoring.go] [InitMonitoring()] 모니터링 초기화 시작")

	filePath := "config/workers.json" // 설정 파일의 실제 경로로 대체
	workerConfigs = common.LoadWorkerConfig(filePath)

	for _, worker := range workerConfigs {
		if worker.Enabled {
			log.Infof("[pkg/monitoring/monitoring.go] [InitMonitoring()] 워커 초기화: %s    %s", worker.Code, worker.Name)
			switch worker.Code {
			case "N000001":
				monitoring.InitTagDataDBInsertDBWorkers(worker.Size)
			case "N000002":
				monitoring.InitTagDataSendMQTTWorkers(worker.Size)
			case "N000003":
				monitoring.InitTagDataMemoryUpdateWorkers(worker.Size)
			default:
				log.Warnf("[pkg/monitoring/monitoring.go] [InitMonitoring()] 알 수 없거나 비활성화된 워커 코드: %s    %s", worker.Code, worker.Name)
			}
		}
	}

	for _, device := range config.GlobalConfig.Devices {
		log.Infof("[pkg/monitoring/monitoring.go] [InitMonitoring()] 디바이스 모니터링 시작: %s    %s", device.Code, device.Name)
		go monitoringDevice(device.Code)
	}

	log.Infof("[pkg/monitoring/monitoring.go] [InitMonitoring()] 모니터링 초기화 완료")
}

func monitoringDevice(deviceCode string) {
	log := logger.GetLogger()
	log.Infof("[pkg/monitoring/monitoring.go] [monitoringDevice()] 디바이스 모니터링 시작: %s", deviceCode)

	var wg sync.WaitGroup

	for _, device := range config.GlobalConfig.Devices {
		if device.Code == deviceCode && device.Enabled {
			for _, network := range config.GlobalConfig.Networks {
				switch n := network.(type) {
				case *config.ModbusTCPNetwork:
					if n.ParentCode == device.Code {
						wg.Add(1)
						go func(n *config.ModbusTCPNetwork) {
							defer wg.Done()
							for {
								err := modbus.NewModbusTCPClient(n)
								if err != nil {
									log.Errorf("[pkg/monitoring/monitoring.go] [monitoringDevice()] 모드버스 클라이언트 생성 실패: %v. 재시도합니다.", err)
									time.Sleep(2 * time.Second)
									continue
								}
								log.Infof("[pkg/monitoring/monitoring.go] [monitoringDevice()] 모드버스 클라이언트 생성 완료: %s    %s", n.Code, n.Name)
								monitorModbusTCPNetwork(n)
								break
							}
						}(n)
					}
				case *config.OPCUANetwork:
					// OPC UA 클라이언트 생성 및 모니터링 로직
				}
			}
			break
		}
	}

	wg.Wait()
	log.Infof("[pkg/monitoring/monitoring.go] [monitoringDevice()] 디바이스 모니터링 완료: %s", deviceCode)
}

func monitorModbusTCPNetwork(network *config.ModbusTCPNetwork) {
	networkCode := network.Code
	networkInterval := network.Interval
	ticker := time.NewTicker(time.Duration(networkInterval) * time.Millisecond)
	isReading := false
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if isReading {
				log.Debugf("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] 이전 읽기 요청 처리 중: %s", networkCode)
				continue
			}

			isReading = true
			for _, tag := range config.GlobalConfig.Tags {
				if tag.ParentCode == networkCode {
					value, err := modbus.ReadModbusValue(networkCode, tag)
					if err != nil {
						log.Errorf("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] 태그 데이터 읽기 실패 - 태그명: %s, 오류: %v\n", tag.Name, err)
						reconnected, err := modbus.Reconnect(networkCode)
						if err != nil || !reconnected {
							log.Errorf("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] 재연결 시도 실패: %s, 오류: %v\n", networkCode, err)
							isReading = false // 재연결 실패 시 읽기 상태 초기화
							break
						}
						log.Infof("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] 재연결 성공: %s\n", networkCode)
					} else {
						// fmt.Printf("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] 태그명: %s, 값: %v\n", tag.Name, value)

						for _, worker := range workerConfigs {
							if worker.Enabled {
								switch worker.Code {
								case "N000001":
									request := monitoring.TagDataDBInsertRequest{
										Tag:         tag,
										ScaledValue: value,
										Otime:       timeUtil.GetCurrentTimeAsString(),
									}
									monitoring.TagDataDBInsertQueue <- request
									log.Debugf("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] DB 삽입 큐로 데이터 전송: %s", tag.Name)
								case "N000002":
									request := monitoring.TagDataSendMQTTRequest{
										Tag:         tag,
										ScaledValue: value,
										Otime:       timeUtil.GetCurrentTimeAsString(),
									}
									monitoring.TagDataSendMQTTQueue <- request
									log.Debugf("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] MQTT 전송 큐로 데이터 전송: %s", tag.Name)
								case "N000003":
									request := monitoring.TagDataMemoryUpdateRequest{
										Tag:         tag,
										ScaledValue: value,
										Otime:       timeUtil.GetCurrentTimeAsString(),
									}
									monitoring.TagDataMemoryUpdateQueue <- request
									log.Debugf("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] 메모리 업데이트 큐로 데이터 전송: %s", tag.Name)
								default:
									log.Warnf("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] 알 수 없거나 비활성화된 워커 코드: %s", worker.Code)
								}
							}
						}
					}
				}
			}
			isReading = false // 읽기 완료 후 상태 초기화

			// 인터벌 업데이트 확인 및 적용
			newInterval := getNetworkInterval(networkCode)
			if newInterval != networkInterval {
				log.Infof("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] 인터벌 업데이트: %s, 새 인터벌: %d ms", networkCode, newInterval)
				ticker.Reset(time.Duration(newInterval) * time.Millisecond)
				networkInterval = newInterval
			}
		}
	}
}

func getNetworkInterval(networkCode string) int {
	for _, network := range config.GlobalConfig.Networks {
		switch n := network.(type) {
		case *config.ModbusTCPNetwork:
			if n.Code == networkCode {
				return n.Interval
			}
		case *config.OPCUANetwork:
			if n.Code == networkCode {
				return n.Interval
			}
		}
	}
	return 0
}

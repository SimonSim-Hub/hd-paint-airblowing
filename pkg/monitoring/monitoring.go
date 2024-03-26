package monitoring

import (
	"iotedge-master/pkg/common/config"
	"iotedge-master/pkg/common/systemLog"
	timeUtil "iotedge-master/pkg/common/util/time"
	"iotedge-master/pkg/communication/modbus"
	"iotedge-master/pkg/system/script"
	"iotedge-master/pkg/workers/common"
	"iotedge-master/pkg/workers/monitoring"
	"sync"
	"time"
)

var (
	workerConfigs []common.WorkerConfigEntry
	configMutex   sync.RWMutex
)

// InitMonitoring *********************************************************************
// ********** 기능		: 모니터링 시스템을 초기화하고, 설정에 따라 각각의 워커를 시작합니다.
// ********** INPUT		: 없음
// ********** OUTPUT	: 없음
// ********** 비고		: 설정 파일을 로드하여 활성화된 워커를 초기화하고, 각 디바이스에 대한 모니터링을 시작합니다.
// ************************************************************************************
func InitMonitoring() {
	systemLog.Infof("[pkg/monitoring/monitoring.go] [InitMonitoring()] 모니터링 초기화 시작")

	script.SetupTagChangeListeners()

	filePath := "config/worker/workers.json" // 설정 파일의 실제 경로로 대체
	workerConfigs = common.LoadWorkerConfig(filePath)

	for _, worker := range workerConfigs {
		if worker.Enabled {
			systemLog.Infof("[pkg/monitoring/monitoring.go] [InitMonitoring()] 워커 초기화: %s    %s", worker.Code, worker.Name)
			switch worker.Code {
			case "N000001":
				// monitoring.InitTagDataDBInsertDBWorkers(worker.Size)
			case "N000002":
				monitoring.InitTagDataSendMQTTWorkers(worker.Size)
			case "N000003":
				monitoring.InitTagDataMemoryUpdateWorkers(worker.Size)
			default:
				systemLog.Infof("[pkg/monitoring/monitoring.go] [InitMonitoring()] 알 수 없거나 비활성화된 워커 코드: %s    %s", worker.Code, worker.Name)
			}
		}
	}

	configMutex.RLock()
	for _, device := range config.GlobalConfig.Devices {
		systemLog.Infof("[pkg/monitoring/monitoring.go] [InitMonitoring()] 디바이스 모니터링 시작: %s    %s", device.Code, device.Name)
		go monitoringDevice(device.Code)
	}
	configMutex.RUnlock()

	systemLog.Infof("[pkg/monitoring/monitoring.go] [InitMonitoring()] 모니터링 초기화 완료")
}

// monitoringDevice ******************************************************************
// ********** 기능		: 특정 디바이스 코드에 대한 모니터링을 시작합니다.
// ********** INPUT		: deviceCode string - 모니터링할 디바이스의 코드
// ********** OUTPUT	: 없음
// ********** 비고		: 디바이스 코드에 해당하는 모든 네트워크를 순회하며 해당 네트워크 유형에 맞는 모니터링 함수를 호출합니다.
// ***********************************************************************************
func monitoringDevice(deviceCode string) {
	systemLog.Infof("[pkg/monitoring/monitoring.go] [monitoringDevice()] 디바이스 모니터링 시작: %s", deviceCode)

	var wg sync.WaitGroup

	configMutex.RLock()
	for _, device := range config.GlobalConfig.Devices {
		if device.Code == deviceCode && device.Enabled {
			for _, globalNetwork := range config.GlobalConfig.Networks {
				switch network := globalNetwork.(type) {
				case *config.ModbusTCPNetwork:
					if network.ParentCode == device.Code {
						wg.Add(1)
						go func(n *config.ModbusTCPNetwork) {
							defer wg.Done()
							for {
								err := modbus.NewModbusTCPClient(n)
								if err != nil {
									errString := err.Error() // err을 string으로 변환
									systemLog.RateLimitedErrorf("[pkg/monitoring/monitoring.go] [monitoringDevice()] 모드버스 클라이언트 생성 실패: %v. 재시도합니다.", errString)
									time.Sleep(2 * time.Second)
									continue
								}
								systemLog.Infof("[pkg/monitoring/monitoring.go] [monitoringDevice()] 모드버스 클라이언트 생성 완료: %s    %s", network.Code, network.Name)
								monitorModbusTCPNetwork(deviceCode, network)
								break
							}
						}(network)
					}
				case *config.OPCUANetwork:
					// OPC UA 클라이언트 생성 및 모니터링 로직
				}
			}
			break
		}
	}
	configMutex.RUnlock()

	wg.Wait()
	systemLog.Infof("[pkg/monitoring/monitoring.go] [monitoringDevice()] 디바이스 모니터링 완료: %s", deviceCode)
}

// monitorModbusTCPNetwork ***********************************************************
// ********** 기능		: Modbus TCP 네트워크에 대한 모니터링을 수행합니다.
// ********** INPUT		: deviceCode string - 모니터링할 디바이스의 코드
// **********            network *config.ModbusTCPNetwork - 모니터링할 Modbus TCP 네트워크의 설정 정보
// ********** OUTPUT	: 없음
// ********** 비고		: 지정된 간격으로 Modbus TCP 네트워크의 태그 데이터를 읽고, 읽은 데이터를 처리합니다. 네트워크 장애 발생 시 재연결 시도를 포함합니다.
// ***********************************************************************************
func monitorModbusTCPNetwork(deviceCode string, network *config.ModbusTCPNetwork) {
	networkCode := network.Code
	networkInterval := network.Interval
	ticker := time.NewTicker(time.Duration(networkInterval) * time.Millisecond)
	isReading := false
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			//startTime := time.Now() // AAA - 코드 실행 시간 측정 시작

			readStartTime := timeUtil.GetCurrentTimeAsString()

			if isReading {
				systemLog.Debugf("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] 이전 읽기 요청 처리 중: %s", networkCode)
				continue
			}

			isReading = true

			configMutex.RLock()
			for _, device := range config.GlobalConfig.Devices {
				if device.Code == deviceCode && device.Enabled {
					// 네트워크 연결 상태 확인 및 필요시 재연결 시도
					if !modbus.CheckConnection(networkCode) {
						reconnected, err := modbus.Reconnect(networkCode)
						if err != nil || !reconnected {
							systemLog.RateLimitedErrorf("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] 재연결 시도 실패: %s, 오류: %v", networkCode, err)
							continue // 재연결 실패 시 다음 주기까지 기다립니다.
						} else {
							systemLog.Debugf("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] 재연결 성공: %s\n", networkCode)
						}
					}

					for _, tag := range config.GlobalConfig.Tags {
						if tag.ParentCode == networkCode {
							// 순차적으로 태그 데이터 읽기
							value, err := modbus.ReadModbusValue(readStartTime, networkCode, tag)
							if err != nil {
								systemLog.RateLimitedErrorf("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] 태그 데이터 읽기 실패 - 태그명: %s, 오류: %v\n", tag.Name, err)
							} else {
								// 데이터 처리 로직
								for _, worker := range workerConfigs {
									if worker.Enabled {
										switch worker.Code {
										case "N000001":
											/*if len(monitoring.TagDataDBInsertQueue) > 2000 {
												systemLog.LogInfoWithThrottle("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] DB 삽입 큐 사이즈가 2000을 초과함: %d", len(monitoring.TagDataDBInsertQueue))
												continue // 이 경우 데이터 전송을 스킵합니다.
											}

											request := value
											monitoring.TagDataDBInsertQueue <- monitoring.TagDataDBInsertRequest(request)
											log.Debugf("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] DB 삽입 큐로 데이터 전송: %s", tag.Name)*/
										case "N000002":
											/*if len(monitoring.TagDataSendMQTTQueue) > 2000 {
												systemLog.LogInfoWithThrottle("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] MQTT 전송 큐 사이즈가 2000을 초과함: %d", len(monitoring.TagDataSendMQTTQueue))
												continue // 이 경우 데이터 전송을 스킵합니다.
											}

											request := value
											monitoring.TagDataSendMQTTQueue <- monitoring.TagDataSendMQTTRequest(request)
											log.Debugf("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] MQTT 전송 큐로 데이터 전송: %s", tag.Name)*/
										case "N000003":
											if len(monitoring.TagDataMemoryUpdateQueue) > 2000 {
												systemLog.Infof("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] 메모리 업데이트 큐 사이즈가 2000을 초과함: %d", len(monitoring.TagDataMemoryUpdateQueue))
												continue // 이 경우 데이터 전송을 스킵합니다.
											}

											request := value
											monitoring.TagDataMemoryUpdateQueue <- monitoring.TagDataMemoryUpdateRequest(request)
											systemLog.Debugf("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] 메모리 업데이트 큐로 데이터 전송: %s", tag.Name)
										default:
											systemLog.Warnf("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] 알 수 없거나 비활성화된 워커 코드: %s", worker.Code)
										}
									}
								}
							}
						}
					}
				}
			}
			configMutex.RUnlock()

			isReading = false // 읽기 완료 후 상태 초기화

			// 인터벌 업데이트 확인 및 적용
			newInterval := getNetworkInterval(networkCode)
			if newInterval != networkInterval {
				systemLog.Infof("[pkg/monitoring/monitoring.go] [monitorModbusTCPNetwork()] 인터벌 업데이트: %s, 새 인터벌: %d ms", networkCode, newInterval)
				ticker.Reset(time.Duration(newInterval) * time.Millisecond)
				networkInterval = newInterval
			}

			//executionTime := time.Since(startTime) // 실행 시간 계산
			//fmt.Printf("===================== Code execution time from AAA to BBB: %v ms\n", executionTime.Milliseconds())
		}
	}
}

// getNetworkInterval ****************************************************************
// ********** 기능		: 지정된 네트워크 코드에 대한 폴링 간격을 반환합니다.
// ********** INPUT		: networkCode string - 간격을 조회할 네트워크의 코드
// ********** OUTPUT	: int - 지정된 네트워크의 폴링 간격(밀리초 단위)
// ********** 비고		: 네트워크 코드가 유효하지 않거나 찾을 수 없는 경우 0을 반환합니다.
// ***********************************************************************************
func getNetworkInterval(networkCode string) int {
	configMutex.RLock()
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
	configMutex.RUnlock()
	return 0
}

package monitoring

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"iotedge-master/pkg/common/config"
	"iotedge-master/pkg/communication/modbus"
	"iotedge-master/pkg/logger"
	"time"
)

var log = logger.GetLogger()

type WorkerConfigEntry struct {
	Name    string `json:"name"`
	Code    string `json:"code"`
	Enabled bool   `json:"enabled"`
}

func InitMonitoring() {
	log := logger.GetLogger()
	log.Info("[pkg/monitoring/monitoring.go] [InitMonitoring()] 모니터링 초기화 시작")

	// config.GlobalConfig에서 모든 디바이스에 대해 반복
	for _, device := range config.GlobalConfig.Devices {
		// 디바이스 코드를 인자로 하여 각 디바이스마다 go루틴을 시작
		go monitoringDevice(device.Code)
	}

	log.Info("[pkg/monitoring/monitoring.go] [InitMonitoring()] 모니터링 초기화 완료")
}

func monitoringDevice(deviceCode string) {
	log := logger.GetLogger()
	log.Infof("[pkg/monitoring/monitoring.go] [monitoringDevice()] 디바이스 모니터링 시작: %s", deviceCode)

	deviceFound := false
	var networkInterval int
	var networkCode string

	for _, device := range config.GlobalConfig.Devices {
		if device.Code == deviceCode && device.Enabled {
			for _, network := range config.GlobalConfig.Networks {
				switch n := network.(type) {
				case *config.ModbusTCPNetwork:
					if n.ParentCode == device.Code {
						deviceFound = true
						networkInterval = n.Interval
						networkCode = n.Code
						log.Infof("[pkg/monitoring/monitoring.go] [monitoringDevice()] Modbus TCP 네트워크 모니터링 시작: %s", networkCode)
					}
				case *config.OPCUANetwork:
					if n.ParentCode == device.Code {
						deviceFound = true
						networkInterval = n.Interval
						networkCode = n.Code
						log.Infof("[pkg/monitoring/monitoring.go] [monitoringDevice()] OPC UA 네트워크 모니터링 시작: %s", networkCode)
					}
				}
			}
			break
		}
	}

	if deviceFound {
		currentInterval := networkInterval
		ticker := time.NewTicker(time.Duration(networkInterval) * time.Millisecond)

		for {
			select {
			case <-ticker.C:
				monitorModbusTCPAndReadTags(networkCode)

				newInterval := getNetworkInterval(networkCode)

				if newInterval != currentInterval {
					ticker.Stop()
					ticker = time.NewTicker(time.Duration(newInterval) * time.Millisecond)
					currentInterval = newInterval
				}
			}
		}
	} else {
		log.Infof("[monitoringDevice()] 활성화된 디바이스 또는 네트워크를 찾을 수 없음: %s", deviceCode)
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

func monitorModbusTCPAndReadTags(networkCode string) {

	// 글로벌 변수에서 네트워크 설정 찾기
	var networkConfig *config.ModbusTCPNetwork
	for _, network := range config.GlobalConfig.Networks {
		if n, ok := network.(*config.ModbusTCPNetwork); ok && n.Code == networkCode {
			networkConfig = n
			break
		}
	}

	if networkConfig == nil {
		log.Errorf("모드버스 TCP 네트워크 설정을 찾을 수 없습니다: %s", networkCode)
		return
	}

	// ModbusTCP 클라이언트 생성 및 연결
	modbusClient := modbus.NewModbusClient()
	err := modbusClient.ConnectClient(networkConfig)
	if err != nil {
		log.Errorf("모드버스 TCP 클라이언트 연결 실패: %v", err)
		return
	}
	defer modbusClient.CloseClient()

	log.Infof("모드버스 TCP 클라이언트 연결 성공: %s", networkConfig.Name)

	// 해당 네트워크의 모든 태그 데이터 읽기
	for _, tag := range config.GlobalConfig.Tags {
		if tag.ParentCode == networkConfig.Code {
			value, err := modbusClient.ReadTagData(tag)
			if err != nil {
				log.Errorf("태그 데이터 읽기 실패 - 태그명: %s, 오류: %v", tag.Name, err)
				continue
			}
			fmt.Printf("태그명: %s, 값: %v\n", tag.Name, value)
		}
	}
}

func monitorOPCUAAndReadTags(networkCode string) {

}

func LoadWorkerConfig(filePath string) []WorkerConfigEntry {
	log.Debug("[pkg/monitoring/monitoring.go] [LoadWorkerConfig] 시작")
	var config []WorkerConfigEntry
	bytes, err := ioutil.ReadFile(filePath)
	if err != nil {
		log.Errorf("[pkg/monitoring/monitoring.go] [LoadWorkerConfig] 워커 설정파일 읽기 오류: %v", err)
		return nil
	}
	err = json.Unmarshal(bytes, &config)
	if err != nil {
		log.Errorf("[pkg/monitoring/monitoring.go] [LoadWorkerConfig] 워커 설정파일 Unmarshal 오류: %v", err)
		return nil
	}
	log.Info("[pkg/monitoring/monitoring.go] [LoadWorkerConfig] 워커 설정 파일 로드 성공")
	return config
}

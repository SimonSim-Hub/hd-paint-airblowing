package monitoring

import (
	"encoding/json"
	"io/ioutil"
	timeUtil "iotedge-master/pkg/common/util/time"
	"iotedge-master/pkg/communication/modbus"
	"iotedge-master/pkg/config"
	"iotedge-master/pkg/workers"
	"log"
	"time"
)

// WorkerConfigEntry 구조체는 개별 워커의 구성을 나타냅니다.
type WorkerConfigEntry struct {
	Name    string `json:"name"`
	Code    string `json:"code"`
	Enabled bool   `json:"enabled"`
}

// 모든 태그를 모니터링하고 ModbusTCP 네트워크에 대한 태그 값을 출력합니다.
func MonitorModbusTCPAndPrintTags(network *config.ModbusTCPNetwork, tags []config.Tag) {
	workers.InitTagDataMemoryUpdateWorkers() // DB 저장 워커 초기화
	workers.InitTagDataDBInsertDBWorkers()   // 메모리 태그 업데이트 워커 초기화
	workers.InitTagDataSendMQTTWorkers()

	client := modbus.NewModbusClient()   // ModbusClient 인스턴스 생성
	err := client.ConnectClient(network) // 네트워크 설정을 기반으로 Modbus 서버에 연결
	if err != nil {
		log.Fatalf("Failed to connect Modbus TCP client: %v", err)
		return
	}
	defer client.CloseClient() // 함수 종료 시 클라이언트 연결을 닫습니다.

	ticker := time.NewTicker(time.Millisecond * time.Duration(network.Interval))
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			otime := timeUtil.GetCurrentTimeAsString()

			PrintModbusTags(client, network, tags, otime) // client 인스턴스를 PrintModbusTags 함수에 전달
		}
	}
}

func MonitorOPCUAAndPrintTags(network *config.OPCUANetwork, tags []config.Tag) {
	ticker := time.NewTicker(time.Millisecond * time.Duration(network.Interval))
	defer ticker.Stop()

	for {
		<-ticker.C
		PrintOPCUATags(network, tags)
	}
}

func PrintModbusTags(client *modbus.ModbusClient, network *config.ModbusTCPNetwork, tags []config.Tag, otime string) {
	// 워커 구성 로드
	workerConfigs := LoadWorkerConfig("config/workers.json")
	enabledWorkers := make(map[string]bool)
	for _, wc := range workerConfigs {
		enabledWorkers[wc.Code] = wc.Enabled
	}

	for _, tag := range tags {
		if tag.Device != network.Device {
			continue
		}

		scaledValue, err := client.ReadTagData(tag)
		if err != nil {
			log.Printf("Error reading or processing data for tag %s: %v", tag.Name, err)
			continue
		}

		// 워커 활성화 여부에 따라 조건부 작업 수행
		if enabledWorkers["dbWorker"] {
			workers.TagDataDBInsertQueue <- workers.TagDataDBInsertRequest{Tag: tag, ScaledValue: scaledValue, Otime: otime}
		}
		if enabledWorkers["memoryTagWorker"] {
			workers.TagDataMemoryUpdateQueue <- workers.TagDataMemoryUpdateRequest{Tag: tag, ScaledValue: scaledValue, Otime: otime}
		}
		if enabledWorkers["queueWorker"] { // 이 예제에서는 코드와 설명이 일치하지 않을 수 있으므로, 실제 코드에 맞게 조정하세요.
			workers.TagDataSendMQTTQueue <- workers.TagDataSendMQTTRequest{Tag: tag, ScaledValue: scaledValue, Otime: otime}
		}
	}
}

func PrintOPCUATags(network *config.OPCUANetwork, tags []config.Tag) {
	// fmt.Printf("OPCUA Network - Name: %s, Type: %s, URL: %s, Device: %s, Interval: %dms, Timeout: %dms\n", network.Name, network.Type, network.IP, network.Device, network.Interval, network.Timeout)
	for _, tag := range tags {
		if tag.Device == network.Device {
			// fmt.Printf("  Tag - Name: %s, Code: %s, Device: %s, Address: %s, Scaling: %t, Scale: %f, Offset: %f\n", tag.Name, tag.Code, tag.Device, tag.Address, tag.Scaling, tag.Scale, tag.Offset)
		}
	}
}

// LoadWorkerConfig 함수는 JSON 파일에서 워커 구성을 로드합니다.
func LoadWorkerConfig(filePath string) []WorkerConfigEntry {
	var config []WorkerConfigEntry
	bytes, err := ioutil.ReadFile(filePath)
	if err != nil {
		log.Fatalf("Failed to read worker config file: %v", err)
	}
	err = json.Unmarshal(bytes, &config)
	if err != nil {
		log.Fatalf("Failed to unmarshal worker config: %v", err)
	}
	return config
}

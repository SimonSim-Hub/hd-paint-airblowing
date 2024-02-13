package monitoring

import (
	"encoding/json"
	"io/ioutil"
	timeUtil "iotedge-master/pkg/common/util/time"
	"iotedge-master/pkg/communication/modbus"
	"iotedge-master/pkg/config"
	"iotedge-master/pkg/logger"
	"iotedge-master/pkg/workers"
	"time"
)

var log = logger.GetLogger()

type WorkerConfigEntry struct {
	Name    string `json:"name"`
	Code    string `json:"code"`
	Enabled bool   `json:"enabled"`
}

func MonitorModbusTCPAndPrintTags(network *config.ModbusTCPNetwork, tags []config.Tag) {
	workers.InitTagDataMemoryUpdateWorkers()
	workers.InitTagDataDBInsertDBWorkers()
	workers.InitTagDataSendMQTTWorkers()

	client := modbus.NewModbusClient()
	err := client.ConnectClient(network)
	if err != nil {
		log.Errorf("[pkg/monitoring/monitoring.go] [MonitorModbusTCPAndPrintTags()] Modbus TCP 연결 실패: %v", err)
		return
	}
	defer client.CloseClient()

	ticker := time.NewTicker(time.Millisecond * time.Duration(network.Interval))
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			otime := timeUtil.GetCurrentTimeAsString()

			PrintModbusTags(client, network, tags, otime)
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
			log.Errorf("[pkg/monitoring/monitoring.go] [PrintModbusTags()] 태그 데이터 읽기 오류: %s: %v", tag.Name, err)
			continue
		}

		if enabledWorkers["dbWorker"] {
			workers.TagDataDBInsertQueue <- workers.TagDataDBInsertRequest{Tag: tag, ScaledValue: scaledValue, Otime: otime}
		}
		if enabledWorkers["memoryTagWorker"] {
			workers.TagDataMemoryUpdateQueue <- workers.TagDataMemoryUpdateRequest{Tag: tag, ScaledValue: scaledValue, Otime: otime}
		}
		if enabledWorkers["queueWorker"] {
			workers.TagDataSendMQTTQueue <- workers.TagDataSendMQTTRequest{Tag: tag, ScaledValue: scaledValue, Otime: otime}
		}
	}
}

func PrintOPCUATags(network *config.OPCUANetwork, tags []config.Tag) {
	for _, tag := range tags {
		if tag.Device == network.Device {
			// fmt.Printf("  Tag - Name: %s, Code: %s, Device: %s, Address: %s, Scaling: %t, Scale: %f, Offset: %f\n", tag.Name, tag.Code, tag.Device, tag.Address, tag.Scaling, tag.Scale, tag.Offset)
		}
	}
}

func LoadWorkerConfig(filePath string) []WorkerConfigEntry {
	var config []WorkerConfigEntry
	bytes, err := ioutil.ReadFile(filePath)
	if err != nil {
		log.Errorf("[pkg/monitoring/monitoring.go] [LoadWorkerConfig()] 워커 설정파일 읽기 오류: %v", err)
	}
	err = json.Unmarshal(bytes, &config)
	if err != nil {
		log.Errorf("[pkg/monitoring/monitoring.go] [LoadWorkerConfig()] 워커 설정파일 Unmarshal 오류: %v", err)
	}
	return config
}

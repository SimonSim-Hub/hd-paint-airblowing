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

// MonitorModbusTCPAndReadTags ****************************************************************
// ********** 함수기능	: Modbus TCP 프로토콜을 통해 태그 데이터 모니터링 및 읽기
// ********** INPUT		: [network: ModbusTCPNetwork 구조체 포인터], [tags: 태그 배열]
// ********** OUTPUT		: 없음
// ********** 비고		: Modbus 클라이언트 연결 및 정기적 태그 데이터 조회
// ********************************************************************************************
func MonitorModbusTCPAndReadTags(network *config.ModbusTCPNetwork, tags []config.Tag) {
	log.Debug("[MonitorModbusTCPAndReadTags] 시작")
	workers.InitTagDataMemoryUpdateWorkers()
	workers.InitTagDataDBInsertDBWorkers()
	workers.InitTagDataSendMQTTWorkers()

	client := modbus.NewModbusClient()
	err := client.ConnectClient(network)
	if err != nil {
		logger.LogInfoWithThrottle("[pkg/monitoring/monitoring.go] [MonitorModbusTCPAndReadTags] Modbus TCP 연결 실패: %v", err)
		return
	}
	log.Info("[pkg/monitoring/monitoring.go] [MonitorModbusTCPAndReadTags] Modbus TCP 연결 성공")
	defer client.CloseClient()

	ticker := time.NewTicker(time.Millisecond * time.Duration(network.Interval))
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			otime := timeUtil.GetCurrentTimeAsString()
			ReadModbusTags(client, network, tags, otime)
		}
	}
}

// MonitorOPCUAAndReadTags *********************************************************************
// ********** 함수기능	: OPC UA 프로토콜을 통해 태그 데이터 모니터링 및 읽기
// ********** INPUT		: [network: OPCUANetwork 구조체 포인터], [tags: 태그 배열]
// ********** OUTPUT	: 없음
// ********** 비고		: 정기적 태그 데이터 조회
// ********************************************************************************************
func MonitorOPCUAAndReadTags(network *config.OPCUANetwork, tags []config.Tag) {
	log.Debug("[pkg/monitoring/monitoring.go] [MonitorOPCUAAndReadTags] 시작")
	ticker := time.NewTicker(time.Millisecond * time.Duration(network.Interval))
	defer ticker.Stop()

	for {
		<-ticker.C
		ReadOPCUATags(network, tags)
	}
}

// ReadModbusTags *****************************************************************************
// ********** 함수기능	: Modbus 태그 데이터 읽기 및 워커에 전달
// ********** INPUT		: [client: ModbusClient 포인터], [network: ModbusTCPNetwork 구조체 포인터], [tags: 태그 배열], [otime: 문자열 형태의 시간]
// ********** OUTPUT	: 없음
// ********** 비고		: 태그 데이터 읽기 실패시 로그 기록
// ********************************************************************************************
func ReadModbusTags(client *modbus.ModbusClient, network *config.ModbusTCPNetwork, tags []config.Tag, otime string) {
	log.Debug("[pkg/monitoring/monitoring.go] [ReadModbusTags] 시작")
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
			logger.LogInfoWithThrottle("[pkg/monitoring/monitoring.go] [ReadModbusTags] 태그 데이터 읽기 오류: %s: %v", tag.Name, err)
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

// ReadOPCUATags ******************************************************************************
// ********** 함수기능	: OPC UA 태그 데이터 읽기
// ********** INPUT		: [network: OPCUANetwork 구조체 포인터], [tags: 태그 배열]
// ********** OUTPUT	: 없음
// ********** 비고		: 현재 함수 내부 구현 없음
// ********************************************************************************************
func ReadOPCUATags(network *config.OPCUANetwork, tags []config.Tag) {
	log.Debug("[pkg/monitoring/monitoring.go] [ReadOPCUATags] 시작")
	// OPC UA 태그 데이터 처리 로직
}

// LoadWorkerConfig ***************************************************************************
// ********** 함수기능	: 워커 설정 파일 로드
// ********** INPUT		: [filePath: 설정 파일 경로 문자열]
// ********** OUTPUT	: [config: WorkerConfigEntry 배열]
// ********** 비고		: 설정 파일 읽기 및 JSON 파싱 오류 로그 기록
// ********************************************************************************************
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

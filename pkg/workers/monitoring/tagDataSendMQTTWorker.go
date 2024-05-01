package monitoring

import (
	"encoding/json"
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"io/ioutil"
	"iotedge-master/pkg/common/config"
	"iotedge-master/pkg/common/systemLog"
)

type TagDataSendMQTTRequest struct {
	Tag         config.Tag
	ScaledValue interface{}
	Otime       string
}

var (
	TagDataSendMQTTQueue = make(chan TagDataSendMQTTRequest, 10000)
)

// InitTagDataSendMQTTWorkers **********************************************************************
// ********** 기능		: MQTT를 통해 태그 데이터를 전송하는 워커를 초기화하고 실행합니다.
// ********** INPUT		: 없음
// ********** OUTPUT	: 없음
// ********** 비고		: simon_mqtt 클라이언트를 설정하고 연결 후, 데이터 전송 워커를 실행합니다.
// **************************************************************************************************
func InitTagDataSendMQTTWorkers(size int) {
	opts := mqtt.NewClientOptions().AddBroker("tcp://192.168.10.44:1883")
	opts.SetClientID("SIMON_SIM")

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		systemLog.Errorf("[pkg/workers/monitoring/tagDataMemoryUpdateWorker.go] [InitTagDataSendMQTTWorkers()] MQTT에 연결 실패: %v", token.Error())
	}

	for i := 0; i < size; i++ {
		go TagDataSendMQTTWorker(client)
	}
}

// TagDataSendMQTTWorker **************************************************************************
// ********** 기능		: MQTT를 통해 태그 데이터를 전송합니다.
// ********** INPUT		: client mqtt.Client - simon_mqtt 클라이언트 인스턴스
// ********** OUTPUT	: 없음
// ********** 비고		: 사이트 설정을 로드하고, simon_mqtt 토픽을 구성하여 메시지를 전송합니다.
// **************************************************************************************************
func TagDataSendMQTTWorker(client mqtt.Client) {
	// 사이트 설정 로드
	siteConfig, err := LoadSiteConfig("config/common/site.json")
	if err != nil {
		systemLog.Errorf("[pkg/workers/monitoring/tagDataMemoryUpdateWorker.go] [TagDataSendMQTTWorker()] 사이트 설정 로드 실패: %v", err)
		return
	}

	// 토픽 이름 조합
	topicName := fmt.Sprintf("%s|%s|%s", siteConfig.Name, "TAG_DATA_CTOS", config.MACAddress)

	for request := range TagDataSendMQTTQueue {
		messageBody := fmt.Sprintf("Tag: %s, Value: %v, Time: %s", request.Tag.Name, request.ScaledValue, request.Otime)
		token := client.Publish(topicName, 0, false, messageBody)
		token.Wait()
		if token.Error() != nil {
			systemLog.Errorf("[pkg/workers/monitoring/tagDataMemoryUpdateWorker.go] [TagDataSendMQTTWorker()] 메시지 전송 실패: %v", token.Error())
		} else {
			systemLog.Debugf("[pkg/workers/monitoring/tagDataMemoryUpdateWorker.go] [TagDataSendMQTTWorker()] MQTT로 메시지 전송됨: %s", messageBody) // systemLog 패키지의 사용법에 따라 적절히 수정
		}
	}
}

// SiteConfig 구조체 정의
type SiteConfig struct {
	Name string `json:"name"`
}

// LoadSiteConfig *********************************************************************************
// ********** 기능		: 사이트 설정 파일을 로드합니다.
// ********** INPUT		: filePath string - 설정 파일의 경로
// ********** OUTPUT	: SiteConfig, error - 로드된 사이트 설정 및 발생할 수 있는 오류
// ********** 비고		: 설정 파일에서 사이트 이름 등의 설정을 로드합니다.
// **************************************************************************************************
func LoadSiteConfig(filePath string) (SiteConfig, error) {
	var config SiteConfig
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return config, err
	}
	err = json.Unmarshal(data, &config)
	return config, err
}

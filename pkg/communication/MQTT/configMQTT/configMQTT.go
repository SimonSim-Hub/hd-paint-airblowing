package configMQTT

import (
	"encoding/json"
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"io/ioutil"
	"iotedge-master/pkg/common/config"
	"iotedge-master/pkg/common/systemLog"
	"strings"
)

// SiteConfig 구조체 정의
type SiteConfig struct {
	Name string `json:"name"`
}

// InitMQTTClient 함수는 MQTT 클라이언트를 초기화하고, 동적으로 토픽 이름을 생성하여 구독을 설정합니다.
func InitMQTTClient(brokerURL, clientID, baseTopic, suffix string) {
	// 사이트 설정 로드
	siteConfig, err := LoadSiteConfig("config/site.json")
	if err != nil {
		systemLog.Errorf("[pkg/communication/MQTT/configMQTT.go] [InitMQTTClient()] 사이트 설정 로드 실패: %v", err)
		return
	}

	// MAC 주소 가져오기
	macAddress := config.GetMACAddress()

	// 동적으로 토픽 이름 생성
	topicName := fmt.Sprintf("%s/%s_%s_%s", baseTopic, siteConfig.Name, macAddress, suffix)

	opts := mqtt.NewClientOptions().AddBroker(brokerURL).SetClientID(clientID)
	opts.OnConnect = func(c mqtt.Client) {
		if token := c.Subscribe(topicName, 1, handleMessage); token.Wait() && token.Error() != nil {
			systemLog.Errorf("[pkg/communication/MQTT/configMQTT.go] [InitMQTTClient()] 구독할 수 없습니다. topic %s: %v", topicName, token.Error())
		} else {
			systemLog.Infof("[pkg/communication/MQTT/configMQTT.go] [InitMQTTClient()] 주제를 구독했습니다. : %s", topicName)
		}
	}

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		systemLog.Errorf("[pkg/communication/MQTT/configMQTT.go] [InitMQTTClient()] MQTT 브로커에 연결하지 못했습니다. : %v", token.Error())
	} else {
		systemLog.Infof("[pkg/communication/MQTT/configMQTT.go] [InitMQTTClient()] MQTT 브로커에 연결됨 : %s", brokerURL)
	}
}

func handleMessage(client mqtt.Client, msg mqtt.Message) {
	// 요청 분석
	payload := string(msg.Payload())
	parts := strings.SplitN(payload, " ", 3) // 예: "get deviceName" 또는 "send deviceName {jsondata}"
	action := parts[0]
	name := parts[1]

	switch action {
	case "get":
		handleGetRequest(client, msg.Topic(), name)
	case "send":
		if len(parts) < 3 {
			// 오류 처리: 데이터 누락
			return
		}
		jsonData := parts[2]
		handleSendRequest(client, msg.Topic(), name, jsonData)
	default:
		// 오류 처리: 알 수 없는 명령
	}
}

func handleGetRequest(client mqtt.Client, topic, name string) {
	filePath := fmt.Sprintf("config/%s.json", name)
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		// 오류 처리
		systemLog.Errorf("[pkg/communication/MQTT/configMQTT.go] [handleGetRequest()] 파일을 읽는 중 오류가 발생했습니다. :", err)
		return
	}
	responseTopic := topic + "/response"
	client.Publish(responseTopic, 0, false, data)
}

func handleSendRequest(client mqtt.Client, topic, name, jsonData string) {
	filePath := fmt.Sprintf("config/%s.json", name)
	err := ioutil.WriteFile(filePath, []byte(jsonData), 0644)
	if err != nil {
		// 오류 처리
		systemLog.Errorf("[pkg/communication/MQTT/configMQTT.go] [handleSendRequest()] 파일 쓰기 오류 :", err)
		return
	}
	// 성공 응답 보내기 (선택적)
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

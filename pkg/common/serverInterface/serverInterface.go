package serverInterface

import (
	"encoding/json"
	"io/ioutil"
	"iotedge-master/pkg/communication/simon_mqtt"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"iotedge-master/pkg/common/systemLog"
)

var (
	configMutex sync.RWMutex
)

// SiteConfig JSON 파일 형식과 일치하도록 구조를 지정합니다.
type SiteConfig struct {
	Name         string `json:"name"`
	Code         string `json:"code"`
	MqttUrl      string `json:"mqttUrl"`
	MqttInterval int    `json:"mqttInterval"`
	MqttUseYN    bool   `json:"mqttUseYN"`
	Mac          string `json:"mac"`
}

// ServerConfigurationInterface JSON 파일의 설정을 사용하여 MQTT 클라이언트 연결을 초기화합니다.
func ServerConfigurationInterface() {
	systemLog.Infof("사이트 정보 인터페이스 초기화 시작")

	configMutex.RLock()
	siteConfig, err := readSiteConfig()
	if err != nil {
		systemLog.Errorf("설정파일 읽기 실패: %v", err)
		configMutex.RUnlock()
		return
	}
	configMutex.RUnlock()

	if siteConfig.MqttUseYN {
		var client mqtt.Client
		for {
			client, err = simon_mqtt.ConnectMQTT(siteConfig.MqttUrl, siteConfig.Name, false, "", "")
			if err != nil {
				systemLog.Errorf("MQTT 연결 초기화 중 에러: %v", err)

				time.Sleep(10 * time.Second)

				continue
			}
			break
		}

		systemLog.Infof("MQTT에 연결 성공.")
		go sendSiteConfigViaMqtt(client, siteConfig)
	} else {
		systemLog.Infof("서버 인터페이스 MQTT 비활성.")
	}

	systemLog.Infof("사이트 정보 인터페이스 초기화 종료")
}

// readSiteConfig  JSON 파일에서 사이트 구성을 읽습니다.
func readSiteConfig() (*SiteConfig, error) {
	filePath := "config/common/site.json"
	fileData, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	var siteConfig SiteConfig
	err = json.Unmarshal(fileData, &siteConfig)
	if err != nil {
		return nil, err
	}
	return &siteConfig, nil
}

// sendSiteConfigViaMqtt MQTT를 통해 사이트 구성 데이터를 전송합니다.
func sendSiteConfigViaMqtt(client mqtt.Client, siteConfig *SiteConfig) {
	topicName := "site/configuration"

	sendConfig := func() {
		if !client.IsConnectionOpen() {
			systemLog.Errorf("MQTT 클라이언트 연결 끊김, 재연결 시도")
			simon_mqtt.CheckAndReconnectMQTTClient(client)
			return // 재연결 후 함수를 종료
		}

		siteJson, err := json.Marshal(siteConfig)
		if err != nil {
			systemLog.Errorf("Site Interface 데이터 JSON 변환 실패: %s", err.Error())
			return
		}

		messageBody := string(siteJson)
		// QoS 0으로 설정하여 메시지 전송을 시도합니다.
		if err := simon_mqtt.PublishMessage(client, topicName, 0, messageBody); err != nil {
			systemLog.Errorf("MQTT로 메시지 전송 실패: %s", err)
		} else {
			systemLog.Debugf("MQTT로 메시지 전송 성공: %s", messageBody)
		}
	}

	sendConfig() // 초기 설정 전송

	ticker := time.NewTicker(time.Duration(siteConfig.MqttInterval) * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			sendConfig()
		}
	}
}

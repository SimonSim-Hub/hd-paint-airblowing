package sServerInterface

import (
	"encoding/json"
	"fmt"
	"iotedge-master/pkg/common/sConfig"
	"iotedge-master/pkg/common/sSystemLog"
	"iotedge-master/pkg/communication/sMqtt"
	"net"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func InitMQTT() {
	sSystemLog.Infof("MQTT 서버 설정 시작")

	configMutex.RLock()
	siteConfig, err := sConfig.ReadSiteConfig()
	if err != nil {
		sSystemLog.Errorf("설정 파일 읽기 실패: %v", err)
		configMutex.RUnlock()
		return
	}
	configMutex.RUnlock()

	if !siteConfig.MqttUseYN {
		sSystemLog.Infof("서버 인터페이스 MQTT 비활성화")
		return
	}

	client, err := sMqtt.ConnectMQTT(siteConfig.MqttUrl, siteConfig.Name, false, "", "")
	if err != nil {
		sSystemLog.Errorf("MQTT 연결 실패: %v", err)
		return
	}

	macAddress, err := getMacAddress()
	if err != nil {
		sSystemLog.Errorf("MAC 주소 가져오기 실패: %v", err)
		return
	}

	// Configuration get and set topics with MAC address
	getTopic := fmt.Sprintf("api/config/get/%s/#", macAddress)
	setTopic := fmt.Sprintf("api/config/set/%s/#", macAddress)

	client.Subscribe(getTopic, 0, func(client mqtt.Client, msg mqtt.Message) {
		handleGetConfig(client, msg, siteConfig)
	})

	client.Subscribe(setTopic, 0, func(client mqtt.Client, msg mqtt.Message) {
		handleSetConfig(client, msg)
	})

	go sendSiteConfigViaMqtt(client, siteConfig)

	sSystemLog.Infof("MQTT 서버 설정 완료")
}

func getMacAddress() (string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return "", err
	}
	for _, interf := range interfaces {
		if mac := interf.HardwareAddr; len(mac) > 0 {
			sSystemLog.Fmt("MAC Address: %s", mac.String())
			return mac.String(), nil
		}
	}
	return "", fmt.Errorf("no MAC address found")
}

func handleGetConfig(client mqtt.Client, msg mqtt.Message, siteConfig *sConfig.SiteConfig) {
	// 테스트 토픽 : api/config/get/a0:ce:c8:f4:5d:57
	// 요청 메시지 : devices

	configType := string(msg.Payload())
	configPath, ok := sConfig.ConfigPaths[configType]
	if !ok {
		sSystemLog.Fmt("잘못된 설정 유형 요청됨: %s", configType)
		return
	}
	data, err := sConfig.ReadFile(configPath)
	if err != nil {
		sSystemLog.Fmt("설정 파일을 읽지 못했습니다: %v", err)
		return
	}

	macAddress, err := getMacAddress()
	if err != nil {
		sSystemLog.Fmt("MAC 주소를 가져오는데 실패하였습니다: %v", err)
		return
	}

	topic := fmt.Sprintf("api/config/data/%s/%s", macAddress, configType)
	sSystemLog.Fmt("설정 데이터를 MQTT로 보냅니다: 토픽 - %s", topic)
	if err := sMqtt.PublishMessage(client, topic, 0, string(data)); err != nil {
		sSystemLog.Fmt("MQTT로 메시지 전송 실패: %s", err)
	} else {
		sSystemLog.Fmt("MQTT로 메시지 전송 성공: 토픽 - %s, 데이터 - %s", topic, string(data))
	}
}

func handleSetConfig(client mqtt.Client, msg mqtt.Message) {
	// 테스트 토픽 : api/config/set/a0:ce:c8:f4:5d:57/devices
	// 요청 메시지 : 항목 설정 json 데이터

	topicParts := strings.Split(msg.Topic(), "/")
	if len(topicParts) != 5 { // 토픽 파트의 수 확인 수정
		sSystemLog.Fmt("잘못된 설정 주소: %s", msg.Topic())
		return
	}
	macAddress := topicParts[3] // MAC 주소 추출
	configType := topicParts[4] // 설정 유형 추출

	sSystemLog.Fmt("처리중인 설정 유형: %s, MAC 주소: %s", configType, macAddress)

	configPath, ok := sConfig.ConfigPaths[configType]
	if !ok {
		sSystemLog.Fmt("잘못된 설정 유형 요청됨: %s", configType)
		return
	}

	var configData json.RawMessage
	if err := json.Unmarshal(msg.Payload(), &configData); err != nil {
		sSystemLog.Fmt("JSON 데이터 파싱 실패: %v", err)
		return
	}

	if err := sConfig.WriteFile(configPath, configData); err != nil {
		sSystemLog.Fmt("설정 파일 쓰기 실패: %v", err)
		return
	}

	sSystemLog.Fmt("설정이 성공적으로 업데이트되었습니다: %s, MAC 주소: %s", configType, macAddress)
	sMqtt.PublishMessage(client, fmt.Sprintf("api/config/updated/%s/%s", macAddress, configType), 0, "Updated successfully")
}

func sendSiteConfigViaMqtt(client mqtt.Client, siteConfig *sConfig.SiteConfig) {
	topicName := "site/configuration"
	ticker := time.NewTicker(time.Duration(siteConfig.MqttInterval) * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if !client.IsConnectionOpen() {
				sSystemLog.Errorf("MQTT 클라이언트 연결 끊김, 재연결 시도")
				sMqtt.CheckAndReconnectMQTTClient(client)
				continue
			}
			siteJson, err := json.Marshal(siteConfig)
			if err != nil {
				sSystemLog.Errorf("Site Interface 데이터 JSON 변환 실패: %s", err.Error())
				continue
			}
			messageBody := string(siteJson)
			if err := sMqtt.PublishMessage(client, topicName, 0, messageBody); err != nil {
				sSystemLog.Errorf("MQTT로 메시지 전송 실패: %s", err)
			} else {
				sSystemLog.Debugf("MQTT로 메시지 전송 성공: %s", messageBody)
			}
		}
	}
}

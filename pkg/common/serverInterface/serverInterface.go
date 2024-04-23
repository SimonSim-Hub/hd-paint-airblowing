package serverInterface

import (
	"encoding/json"
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"iotedge-master/pkg/common/config"
	"iotedge-master/pkg/common/systemLog"
	"iotedge-master/pkg/communication/mqtt/common"
	"sync"
	"time"
)

var (
	configMutex sync.RWMutex
)

// ServerConfigurationInterface ********************************************************************
// ********** 기능    : mqtt 클라이언트 옵션을 설정하고, 클라이언트를 연결합니다.
// ********** INPUT   : 없음
// ********** OUTPUT  : 없음
// ********** 비고    : 클라이언트 ID를 설정하고, 지정된 mqtt 브로커에 연결 시도를 합니다. 연결 실패 시 로그를 남깁니다.
// **************************************************************************************************
func ServerConfigurationInterface() {
	configMutex.RLock()
	mqttUseYN := config.GlobalConfig.Site.MqttUseYN
	mqttUrl := config.GlobalConfig.Site.MqttUrl
	siteName := config.GlobalConfig.Site.Name
	configMutex.RUnlock()

	if mqttUseYN {
		client, err := common.ConnectMQTT(mqttUrl, siteName, false, "", "")
		if err != nil {
			systemLog.Errorf("[pkg/common/serverInterface/serverInterface.go] [ServerConfigurationInterface()] MQTT 연결 초기화 중 에러: %v", err)
			return
		}
		systemLog.Infof("[pkg/common/serverInterface/serverInterface.go] [ServerConfigurationInterface()] MQTT에 연결 성공.")
		go sendSiteConfigViaMqtt(client)
	} else {
		systemLog.Infof("[pkg/common/serverInterface/serverInterface.go] [ServerConfigurationInterface()] 서버 인터페이스 MQTT 비활성.")
	}
}

// sendSiteConfigViaMqtt **************************************************************************
// ********** 기능    : MQTT를 통해 사이트 설정 데이터를 전송합니다.
// ********** INPUT   : client mqtt.Client - mqtt 클라이언트 인스턴스
// ********** OUTPUT  : 없음
// ********** 비고    : 사이트 설정을 JSON으로 변환하여 mqtt 토픽에 발행합니다. 최초 실행 후 60초마다 반복됩니다.
// **************************************************************************************************
func sendSiteConfigViaMqtt(client mqtt.Client) {
	// 토픽 이름 조합
	topicName := fmt.Sprintf("%s", "site/configuration")

	// 사이트 설정을 JSON으로 변환 및 전송하는 로직을 함수로 분리
	sendConfig := func() {
		configMutex.RLock() // 읽기 잠금
		// SiteConfig 인스턴스를 JSON으로 변환
		siteJson, err := json.Marshal(config.GlobalConfig.Site)
		configMutex.RUnlock() // 함수 종료 시 읽기 잠금 해제
		if err != nil {
			systemLog.RateLimitedErrorf("[pkg/common/serverInterface/serverInterface.go] [sendSiteConfigViaMqtt()] Site Interface 데이터 JSON 변환 실패: %s", err.Error())
			return
		}

		// JSON 문자열을 메시지 바디로 사용
		messageBody := string(siteJson)

		token := client.Publish(topicName, 0, false, messageBody)
		token.Wait()
		if token.Error() != nil {
			systemLog.RateLimitedErrorf("[pkg/system/script/serverScript.go] [sendSiteConfigViaMqtt()] MQTT로 메시지 전송 실패: %s", "")
		} else {
			systemLog.RateLimitedDebugf("[pkg/system/script/serverScript.go] [sendSiteConfigViaMqtt()] MQTT로 메시지 전송 성공: %s", messageBody)
		}

	}

	// 최초 실행 시 바로 설정 전송
	sendConfig()

	configMutex.RLock() // 읽기 잠금
	// 이후 60초마다 반복 실행
	ticker := time.NewTicker(time.Duration(config.GlobalConfig.Site.MqttInterval) * time.Millisecond)
	configMutex.RUnlock() // 함수 종료 시 읽기 잠금 해제

	for {
		select {
		case <-ticker.C:
			sendConfig()
		}
	}
}

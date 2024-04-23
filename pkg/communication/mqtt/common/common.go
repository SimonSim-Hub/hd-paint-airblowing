package common

import (
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"iotedge-master/pkg/common/systemLog"
	"sync"
	"time"
)

var (
	reconnectingStatus = false
	reconnectLock      sync.Mutex
)

// ConnectMQTT ********************************************************************************************
// 기능    : 주어진 설정을 사용하여 MQTT 서버에 연결하고, 클라이언트 인스턴스를 반환합니다.
//   - 연결 실패 시 재연결을 시도합니다.
//
// INPUT   : brokerURL - MQTT 브로커의 URL, clientID - 사용할 클라이언트 ID
// OUTPUT  : mqtt.Client - MQTT 클라이언트 인스턴스, error - 연결 시도 중 발생한 오류
// 비고    : mqtt.NewClientOptions를 사용하여 MQTT 클라이언트 옵션을 설정합니다.
//   - 연결 실패 시 CheckAndReconnectMQTTClient 함수를 비동기적으로 호출합니다.
//
// *******************************************************************************************************
func ConnectMQTT(brokerURL string, clientID string, useAuth bool, username string, password string) (mqtt.Client, error) {
	opts := mqtt.NewClientOptions().
		AddBroker(brokerURL).
		SetClientID(clientID).
		SetCleanSession(true)

	// 인증 정보 사용 여부에 따라 인증 설정
	if useAuth {
		opts.SetUsername(username)
		opts.SetPassword(password)
	}

	client := mqtt.NewClient(opts)

	if token := client.Connect(); token.Wait() && token.Error() != nil {
		systemLog.RateLimitedWarnf("[pkg/communication/mqtt/common/common.go] [ConnectMQTT()] MQTT 브로커에 대한 초기 연결 실패.%s", "")
		fmt.Println("[pkg/communication/mqtt/common/common.go] [ConnectMQTT()] MQTT 브로커에 대한 초기 연결 실패")
		return nil, fmt.Errorf("[pkg/communication/mqtt/common/common.go] [ConnectMQTT()] MQTT 브로커에 대한 초기 연결 실패: %v", token.Error())
	}

	systemLog.RateLimitedInfof("[pkg/communication/mqtt/common/common.go] [ConnectMQTT()] MQTT 브로커에 성공적으로 연결되었습니다.%s", "")
	fmt.Println("[pkg/communication/mqtt/common/common.go] [ConnectMQTT()] MQTT 브로커에 성공적으로 연결되었습니다.")
	return client, nil
}

// CheckAndReconnectMQTTClient ****************************************************************************
// 기능    : 클라이언트의 연결 상태를 주기적으로 확인하고, 연결이 끊어진 경우 재연결을 시도합니다.
// INPUT   : client - 연결 상태를 확인하고 재연결을 시도할 MQTT 클라이언트 인스턴스
// OUTPUT  : 없음
// 비고    : 연결이 끊어진 것으로 감지되면, 30초마다 재연결 시도를 합니다.
//   - 이미 재연결 시도 중인 경우 추가 시도를 하지 않습니다.
//
// *******************************************************************************************************
func CheckAndReconnectMQTTClient(client mqtt.Client) {
	reconnectLock.Lock()
	if reconnectingStatus {
		systemLog.RateLimitedWarnf("[pkg/communication/mqtt/common/common.go] [ReconnectMQTT()] 이미 재연결 시도 중입니다...%s", "")
		reconnectLock.Unlock()
		return
	}
	reconnectingStatus = true
	reconnectLock.Unlock()

	// 30초마다 재연결 시도
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if client.IsConnectionOpen() {
			systemLog.Infof("[pkg/communication/mqtt/common/common.go] [ReconnectMQTT()] 클라이언트가 재연결되었습니다.")
			reconnectLock.Lock()
			reconnectingStatus = false
			reconnectLock.Unlock()
			return
		}
		systemLog.Debugf("[pkg/communication/mqtt/common/common.go] [ReconnectMQTT()] 재연결 시도...")
		client.Connect()
	}
}

// PublishMessage ****************************************************************************************
// 기능    : 지정된 MQTT 클라이언트와 토픽을 사용하여 메시지를 전송합니다.
// INPUT   : client - 메시지를 전송할 MQTT 클라이언트 인스턴스, topic - 메시지를 전송할 토픽 이름,
//   - message - 전송할 메시지 내용
//
// OUTPUT  : error - 메시지 전송 시 발생한 오류
// 비고    : 클라이언트가 MQTT 브로커에 연결되어 있지 않은 경우, 오류를 반환하거나 특정 조치를 취할 수 있습니다.
//   - QoS 0으로 메시지를 발행하며, retained 메시지는 아닙니다.
//
// *******************************************************************************************************
func PublishMessage(client mqtt.Client, topic string, message string) error {
	systemLog.Debugf("[pkg/communication/mqtt/common/common.go] [PublishMessage()] 메시지 발행 시도: '%s' -> '%s'", message, topic)

	if !client.IsConnectionOpen() {
		systemLog.Warnf("[pkg/communication/mqtt/common/common.go] [PublishMessage()] 클라이언트가 MQTT 브로커에 연결되어 있지 않습니다.")
		return nil // 또는 연결되어 있지 않을 때 오류를 반환하도록 설정할 수 있습니다.
	}

	// QoS 0으로 메시지 발행, retained 메시지는 아님
	token := client.Publish(topic, 0, false, message)
	token.Wait() // 메시지 전송이 완료될 때까지 대기

	if token.Error() != nil {
		systemLog.Errorf("[pkg/communication/mqtt/common/common.go] [PublishMessage()] 메시지 전송 실패: %v\n", token.Error())
		return token.Error()
	}

	systemLog.Debugf("[pkg/communication/mqtt/common/common.go] [PublishMessage()] 메시지 '%s'를 토픽 '%s'에 성공적으로 전송했습니다.\n", message, topic)
	return nil
}

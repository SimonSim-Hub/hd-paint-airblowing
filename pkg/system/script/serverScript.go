package script

import (
	"encoding/json"
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"iotedge-master/pkg/common/config"
	"iotedge-master/pkg/common/systemLog"
	"iotedge-master/pkg/communication/modbus"
	"sync"
	"time"
)

var configMutex sync.RWMutex

// InitServerScript ********************************************************************************
// ********** 기능    : 서버 스크립트 초기화 및 MQTT 연결 설정을 수행합니다.
// ********** INPUT   : 없음
// ********** OUTPUT  : 없음
// ********** 비고    : 태그 변경 리스너를 등록하고, MQTT 클라이언트를 초기화 및 연결합니다.
// **************************************************************************************************
func InitServerScript() {
	modbus.RegisterTagChangeListener("T000001", func(tagName string, oldValue, newValue interface{}) {
		fmt.Printf("[pkg/system/script/serverScript.go] [SetupTagChangeListeners()] 리스너가 트리거됨. 태그 명: %s 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue) // 리스너 호출 확인 로그
		systemLog.Debugf("[pkg/system/script/script.go] [SetupTagChangeListeners()] 태그 %s가 변경되었습니다.\n", tagName)
	})

	modbus.RegisterTagChangeListener("T000002", func(tagName string, oldValue, newValue interface{}) {
		fmt.Printf("[pkg/system/script/serverScript.go] [SetupTagChangeListeners()] 리스너가 트리거됨. 태그 명: %s 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue) // 리스너 호출 확인 로그
		systemLog.Debugf("[pkg/system/script/script.go] [SetupTagChangeListeners()] 태그 %s가 변경되었습니다.\n", tagName)
	})

	modbus.RegisterTagChangeListener("T000003", func(tagName string, oldValue, newValue interface{}) {
		fmt.Printf("[pkg/system/script/serverScript.go] [SetupTagChangeListeners()] 리스너가 트리거됨. 태그 명: %s 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue) // 리스너 호출 확인 로그
		systemLog.Debugf("[pkg/system/script/script.go] [SetupTagChangeListeners()] 태그 %s가 변경되었습니다.\n", tagName)
	})

	modbus.RegisterTagChangeListener("T000004", func(tagName string, oldValue, newValue interface{}) {
		fmt.Printf("[pkg/system/script/serverScript.go] [SetupTagChangeListeners()] 리스너가 트리거됨. 태그 명: %s 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue) // 리스너 호출 확인 로그
		systemLog.Debugf("[pkg/system/script/script.go] [SetupTagChangeListeners()] 태그 %s가 변경되었습니다.\n", tagName)
	})

	modbus.RegisterTagChangeListener("T000005", func(tagName string, oldValue, newValue interface{}) {
		fmt.Printf("[pkg/system/script/serverScript.go] [SetupTagChangeListeners()] 리스너가 트리거됨. 태그 명: %s 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue) // 리스너 호출 확인 로그
		systemLog.Debugf("[pkg/system/script/script.go] [SetupTagChangeListeners()] 태그 %s가 변경되었습니다.\n", tagName)
	})

	modbus.RegisterTagChangeListener("T000006", func(tagName string, oldValue, newValue interface{}) {
		fmt.Printf("[pkg/system/script/serverScript.go] [SetupTagChangeListeners()] 리스너가 트리거됨. 태그 명: %s 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue) // 리스너 호출 확인 로그
		systemLog.Debugf("[pkg/system/script/script.go] [SetupTagChangeListeners()] 태그 %s가 변경되었습니다.\n", tagName)
	})

	modbus.RegisterTagChangeListener("T000007", func(tagName string, oldValue, newValue interface{}) {
		fmt.Printf("[pkg/system/script/serverScript.go] [SetupTagChangeListeners()] 리스너가 트리거됨. 태그 명: %s 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue) // 리스너 호출 확인 로그
		systemLog.Debugf("[pkg/system/script/script.go] [SetupTagChangeListeners()] 태그 %s가 변경되었습니다.\n", tagName)
	})

	modbus.RegisterTagChangeListener("T000008", func(tagName string, oldValue, newValue interface{}) {
		fmt.Printf("[pkg/system/script/serverScript.go] [SetupTagChangeListeners()] 리스너가 트리거됨. 태그 명: %s 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue) // 리스너 호출 확인 로그
		systemLog.Debugf("[pkg/system/script/script.go] [SetupTagChangeListeners()] 태그 %s가 변경되었습니다.\n", tagName)
	})

	modbus.RegisterTagChangeListener("T000009", func(tagName string, oldValue, newValue interface{}) {
		fmt.Printf("[pkg/system/script/serverScript.go] [SetupTagChangeListeners()] 리스너가 트리거됨. 태그 명: %s 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue) // 리스너 호출 확인 로그
		systemLog.Debugf("[pkg/system/script/script.go] [SetupTagChangeListeners()] 태그 %s가 변경되었습니다.\n", tagName)
	})

	modbus.RegisterTagChangeListener("T000010", func(tagName string, oldValue, newValue interface{}) {
		fmt.Printf("[pkg/system/script/serverScript.go] [SetupTagChangeListeners()] 리스너가 트리거됨. 태그 명: %s 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue) // 리스너 호출 확인 로그
		systemLog.Debugf("[pkg/system/script/script.go] [SetupTagChangeListeners()] 태그 %s가 변경되었습니다.\n", tagName)
	})

	modbus.RegisterTagChangeListener("T000011", func(tagName string, oldValue, newValue interface{}) {
		fmt.Printf("[pkg/system/script/serverScript.go] [SetupTagChangeListeners()] 리스너가 트리거됨. 태그 명: %s 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue) // 리스너 호출 확인 로그
		systemLog.Debugf("[pkg/system/script/script.go] [SetupTagChangeListeners()] 태그 %s가 변경되었습니다.\n", tagName)
	})

	modbus.RegisterTagChangeListener("T000012", func(tagName string, oldValue, newValue interface{}) {
		fmt.Printf("[pkg/system/script/serverScript.go] [SetupTagChangeListeners()] 리스너가 트리거됨. 태그 명: %s 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue) // 리스너 호출 확인 로그
		systemLog.Debugf("[pkg/system/script/script.go] [SetupTagChangeListeners()] 태그 %s가 변경되었습니다.\n", tagName)
	})

	modbus.RegisterTagChangeListener("T000013", func(tagName string, oldValue, newValue interface{}) {
		fmt.Printf("[pkg/system/script/serverScript.go] [SetupTagChangeListeners()] 리스너가 트리거됨. 태그 명: %s 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue) // 리스너 호출 확인 로그
		systemLog.Debugf("[pkg/system/script/script.go] [SetupTagChangeListeners()] 태그 %s가 변경되었습니다.\n", tagName)
	})

	serverConfigurationInterface()

	// 아토텍
	productionProcessDataInterface()
}

// serverConfigurationInterface ********************************************************************
// ********** 기능    : MQTT 클라이언트 옵션을 설정하고, 클라이언트를 연결합니다.
// ********** INPUT   : 없음
// ********** OUTPUT  : 없음
// ********** 비고    : 클라이언트 ID를 설정하고, 지정된 MQTT 브로커에 연결 시도를 합니다. 연결 실패 시 로그를 남깁니다.
// **************************************************************************************************
func serverConfigurationInterface() {
	configMutex.RLock() // 읽기 잠금
	opts := mqtt.NewClientOptions().AddBroker(config.GlobalConfig.Site.MqttUrl)
	opts.SetClientID(config.GlobalConfig.Site.Name)
	configMutex.RUnlock() // 함수 종료 시 읽기 잠금 해제

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		systemLog.Errorf("[pkg/system/script/serverScript.go] [serverInterface()] MQTT에 연결 실패: %v", token.Error())
	}

	go sendSiteConfigViaMqtt(client)
}

// sendSiteConfigViaMqtt **************************************************************************
// ********** 기능    : MQTT를 통해 사이트 설정 데이터를 전송합니다.
// ********** INPUT   : client mqtt.Client - MQTT 클라이언트 인스턴스
// ********** OUTPUT  : 없음
// ********** 비고    : 사이트 설정을 JSON으로 변환하여 MQTT 토픽에 발행합니다. 최초 실행 후 60초마다 반복됩니다.
// **************************************************************************************************
func sendSiteConfigViaMqtt(client mqtt.Client) {
	// 토픽 이름 조합
	topicName := fmt.Sprintf("%s", "site/configuration")

	// 사이트 설정을 JSON으로 변환 및 전송하는 로직을 함수로 분리
	sendConfig := func() {
		configMutex.RLock()         // 읽기 잠금
		defer configMutex.RUnlock() // 함수 종료 시 읽기 잠금 해제

		if config.GlobalConfig.Site.MqttUseYN {
			// SiteConfig 인스턴스를 JSON으로 변환
			siteJson, err := json.Marshal(config.GlobalConfig.Site)
			if err != nil {
				systemLog.Errorf("[pkg/system/script/serverScript.go] [sendSiteConfigViaMqtt()] Site Interface 데이터 JSON 변환 실패: %s", err)
				return
			}

			// JSON 문자열을 메시지 바디로 사용
			messageBody := string(siteJson)

			token := client.Publish(topicName, 0, false, messageBody)
			token.Wait()
			if token.Error() != nil {
				systemLog.Errorf("[pkg/system/script/serverScript.go] [sendSiteConfigViaMqtt()] MQTT로 메시지 전송 실패: %v", token.Error())
			} else {
				systemLog.Debugf("[pkg/system/script/serverScript.go] [sendSiteConfigViaMqtt()] MQTT로 메시지 전송 성공: %s", messageBody)
			}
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

// 아토텍 ******************************************************************************************************************
// ************************************************************************************************************************
// ************************************************************************************************************************
// ************************************************************************************************************************
// ************************************************************************************************************************
// ************************************************************************************************************************
// ************************************************************************************************************************
// ************************************************************************************************************************
// ************************************************************************************************************************
// ************************************************************************************************************************
// ************************************************************************************************************************
// ************************************************************************************************************************
// ************************************************************************************************************************
// ************************************************************************************************************************
// ************************************************************************************************************************
// ************************************************************************************************************************
// ************************************************************************************************************************
// ************************************************************************************************************************
func productionProcessDataInterface() {
	// 첫 실행을 위한 로직
	productionProcessDataMQTTSend()

	// 이후 60초마다 반복 실행
	go func() {
		ticker := time.NewTicker(1 * time.Second) // 60초마다 트리거되는 ticker 생성
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C: // ticker 채널에서 시간 이벤트 수신
				productionProcessDataMQTTSend()
			}
		}
	}()
}

func productionProcessDataMQTTSend() {
	fmt.Println("Sending production process data via MQTT")
}

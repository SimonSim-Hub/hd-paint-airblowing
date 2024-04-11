package script

import (
	"encoding/json"
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"iotedge-master/pkg/common/config"
	"iotedge-master/pkg/common/systemLog"
	"iotedge-master/pkg/common/util/convert"
	"iotedge-master/pkg/communication/modbus"
	commonMqtt "iotedge-master/pkg/communication/mqtt/common"
	"iotedge-master/pkg/workers/common"
	"sync"
	"time"
)

var (
	configMutex sync.RWMutex
)

// InitServerScript ********************************************************************************
// ********** 기능    : 서버 스크립트 초기화 및 mqtt 연결 설정을 수행합니다.
// ********** INPUT   : 없음
// ********** OUTPUT  : 없음
// ********** 비고    : 태그 변경 리스너를 등록하고, mqtt 클라이언트를 초기화 및 연결합니다.
// **************************************************************************************************
func InitServerScript() {
	modbus.RegisterTagChangeListener("T000011", func(tagName string, oldValue, newValue interface{}) {
		fmt.Printf("[pkg/system/script/serverScript.go] [SetupTagChangeListeners()] 리스너가 트리거됨. 태그 명: %s 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue) // 리스너 호출 확인 로그
		systemLog.Debugf("[pkg/system/script/script.go] [SetupTagChangeListeners()] 태그 %s가 변경되었습니다.\n", tagName)

		brokerURL := "tcp://192.168.10.44:1883"

		vesselName, exists := common.GetCurrentTagValueByCode("T000007")
		if !exists || vesselName == nil {
			systemLog.RateLimitedWarnf("[pkg/system/script/serverScript.go] [productionProcessDataInterface()] vesselName 태그 데이터 없음: %s", "")

			vesselName = "EQ-00"
		}

		clientID := fmt.Sprintf("%v", vesselName)

		client, err := commonMqtt.ConnectMQTT(brokerURL, clientID)
		if err != nil {
			systemLog.Errorf("[pkg/system/script/serverScript.go] [productionProcessDataInterface()] MQTT 연결에 실패했습니다: %v\n", err)
			return
		}

		messageType := "init"

		// 첫 실행을 위한 로직
		productionProcessDataMQTTSend(messageType, client)
	})

	serverConfigurationInterface()

	// 아토텍
	productionProcessDataInterface()
}

// serverConfigurationInterface ********************************************************************
// ********** 기능    : mqtt 클라이언트 옵션을 설정하고, 클라이언트를 연결합니다.
// ********** INPUT   : 없음
// ********** OUTPUT  : 없음
// ********** 비고    : 클라이언트 ID를 설정하고, 지정된 mqtt 브로커에 연결 시도를 합니다. 연결 실패 시 로그를 남깁니다.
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
// ********** INPUT   : client mqtt.Client - mqtt 클라이언트 인스턴스
// ********** OUTPUT  : 없음
// ********** 비고    : 사이트 설정을 JSON으로 변환하여 mqtt 토픽에 발행합니다. 최초 실행 후 60초마다 반복됩니다.
// **************************************************************************************************
func sendSiteConfigViaMqtt(client mqtt.Client) {
	// 토픽 이름 조합
	topicName := fmt.Sprintf("%s", "site/configuration")

	// 사이트 설정을 JSON으로 변환 및 전송하는 로직을 함수로 분리
	sendConfig := func() {
		configMutex.RLock()         // 읽기 잠금
		defer configMutex.RUnlock() // 함수 종료 시 읽기 잠금 해제

		if config.GlobalConfig.Site.MqttUseYN {
			configMutex.RLock() // 읽기 잠금
			// SiteConfig 인스턴스를 JSON으로 변환
			siteJson, err := json.Marshal(config.GlobalConfig.Site)
			configMutex.RUnlock() // 함수 종료 시 읽기 잠금 해제
			if err != nil {
				systemLog.RateLimitedErrorf("[pkg/system/script/serverScript.go] [sendSiteConfigViaMqtt()] Site Interface 데이터 JSON 변환 실패: %s", err.Error())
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

// ParameterMessage 아토텍 ******************************************************************************************************************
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
type ParameterMessage struct {
	Date        string `json:"Date"`
	Time        string `json:"Time"`
	Millisecond string `json:"Millisecond,omitempty"` // 옵션 필드
	VesselName  string `json:"VesselName"`
	Product     string `json:"Product"`
	BatchNo     string `json:"BatchNo"`
	MixingSpeed string `json:"MixingSpeed"`
	MixingTemp  string `json:"MixingTemp"`
	Worker      string `json:"Worker"`
}

type DIWATERMessage struct {
	Date         string `json:"Date"`
	Time         string `json:"Time"`
	Millisecond  string `json:"Millisecond,omitempty"` // 옵션 필드
	VesselName   string `json:"VesselName"`
	Product      string `json:"Product"`
	BatchNo      string `json:"BatchNo"`
	DIWaterQtyDI string `json:"DiWaterQtyDI"`
	DIWaterQty   string `json:"DIWaterQtyPV"`
	Worker       string `json:"Worker"`
}

func productionProcessDataInterface() {
	brokerURL := "tcp://192.168.10.44:1883"

	vesselName, exists := common.GetCurrentTagValueByCode("T000007")
	if !exists || vesselName == nil {
		systemLog.RateLimitedWarnf("[pkg/system/script/serverScript.go] [productionProcessDataInterface()] vesselName 태그 데이터 없음: %s", "")

		vesselName = "EQ-00"
	}

	clientID := fmt.Sprintf("%v", vesselName)

	client, err := commonMqtt.ConnectMQTT(brokerURL, clientID)
	if err != nil {
		systemLog.Errorf("[pkg/system/script/serverScript.go] [productionProcessDataInterface()] MQTT 연결에 실패했습니다: %v\n", err)
		return
	}

	messageType := "proc"

	// 첫 실행을 위한 로직
	productionProcessDataMQTTSend(messageType, client)

	// 이후 60초마다 반복 실행
	go func() {
		ticker := time.NewTicker(60 * time.Second) // 60초마다 트리거되는 ticker 생성
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C: // ticker 채널에서 시간 이벤트 수신
				productionProcessDataMQTTSend(messageType, client)
			}
		}
	}()
}

func productionProcessDataMQTTSend(messageType string, client mqtt.Client) {
	if messageType == "proc" {
		if client.IsConnectionOpen() {
			startBtn, exists := common.GetCurrentTagValueByCode("T000001")
			if !exists || startBtn == nil {
				systemLog.RateLimitedWarnf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] proc startBtn 태그 데이터 없음: %s", "")
				return
			}

			vesselName, exists := common.GetCurrentTagValueByCode("T000007")
			if !exists || vesselName == nil {
				systemLog.RateLimitedWarnf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] proc vesselName 태그 데이터 없음: %s", "")
			}

			product, exists := common.GetCurrentTagValueByCode("T000002")
			if !exists || product == nil {
				systemLog.RateLimitedWarnf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] proc product 태그 데이터 없음: %s", "")
				return
			}

			batchNo, exists := common.GetCurrentTagValueByCode("T000004")
			if !exists || batchNo == nil {
				systemLog.RateLimitedWarnf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] proc batchNo 태그 데이터 없음: %s", "")
				return
			}

			mixingSpeed, exists := common.GetCurrentTagValueByCode("T000009")
			if !exists || mixingSpeed == nil {
				systemLog.RateLimitedWarnf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] proc mixingSpeed 태그 데이터 없음: %s", "")
			}

			mixingTemp, exists := common.GetCurrentTagValueByCode("T000010")
			if !exists || mixingTemp == nil {
				systemLog.RateLimitedWarnf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] proc mixingTemp 태그 데이터 없음: %s", "")
			}

			worker, exists := common.GetCurrentTagValueByCode("T000008")
			if !exists || worker == nil {
				systemLog.RateLimitedWarnf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] proc worker 태그 데이터 없음: %s", "")
			}

			// 타입 단언을 사용하여 interface{}에서 bool로 변환
			startBtnValue, ok := startBtn.(bool)
			if startBtnValue && ok {
				// 날짜와 시간 설정
				currentTime := time.Now()
				date := currentTime.Format("1/2/2006") // MM/DD/YYYY 형식
				time := currentTime.Format("3:04:05 PM")
				millisecond := fmt.Sprintf("%d", currentTime.Nanosecond()/1000000) // 밀리초 변환

				// 예시: float64 타입을 문자열로 안전하게 변환
				// %v 포맷은 다양한 타입을 적절한 문자열로 변환
				vesselNameStr := fmt.Sprintf("%v", vesselName)
				productStr := fmt.Sprintf("%v", product)
				batchNoStr := fmt.Sprintf("%v", batchNo)
				mixingSpeedStr := fmt.Sprintf("%v", mixingSpeed)
				mixingTempStr := fmt.Sprintf("%v", mixingTemp)
				workerStr := fmt.Sprintf("%v", worker)

				// JSON 메시지 생성
				msg := ParameterMessage{
					Date:        date,
					Time:        time,
					Millisecond: millisecond,                        // 필요한 경우
					VesselName:  convert.CleanString(vesselNameStr), // 예시 값, 실제로는 태그 조회 결과를 사용
					Product:     convert.CleanString(productStr),
					BatchNo:     convert.CleanString(batchNoStr),
					MixingSpeed: convert.CleanString(mixingSpeedStr),
					MixingTemp:  convert.CleanString(mixingTempStr),
					Worker:      convert.CleanString(workerStr),
				}

				messageBytes, err := json.Marshal(msg)
				if err != nil {
					systemLog.RateLimitedErrorf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] proc JSON 마샬링 실패: %v", err.Error())
				}

				message := string(messageBytes)
				topic := fmt.Sprintf("JAHN/Mixer/%s/Parameter", msg.VesselName)
				// systemLog.Infof("%s ::: %s", topic, message)
				// MQTT 메시지 발행
				err = commonMqtt.PublishMessage(client, topic, message)
				if err != nil {
					systemLog.RateLimitedErrorf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] proc 메시지 발행 실패: %v", err.Error())
				} else {
					systemLog.RateLimitedInfof("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] proc 메시지 '%s' 발행 성공", message)

					fmt.Printf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] proc 메시지 '%s' 발행 성공\n", message)
				}
			} else {
				systemLog.RateLimitedWarnf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] proc T000001 태그 데이터가 bool이 아니거나 false입니다. %s", "")
				return
			}
		} else {
			systemLog.RateLimitedDebugf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] proc 클라이언트가 연결되어 있지 않습니다. 30초마다 재연결을 시도합니다. %s", "")

			// 연결이 끊어진 상태면 30초마다 재연결 시도
			go commonMqtt.CheckAndReconnectMQTTClient(client)
		}
	} else if messageType == "init" {
		if client.IsConnectionOpen() {
			vesselName, exists := common.GetCurrentTagValueByCode("T000007")
			if !exists || vesselName == nil {
				systemLog.RateLimitedWarnf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] init vesselName 태그 데이터 없음: %s", "")
			}

			product, exists := common.GetCurrentTagValueByCode("T000002")
			if !exists || product == nil {
				systemLog.RateLimitedWarnf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] init product 태그 데이터 없음: %s", "")
				return
			}

			batchNo, exists := common.GetCurrentTagValueByCode("T000004")
			if !exists || batchNo == nil {
				systemLog.RateLimitedWarnf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] init batchNo 태그 데이터 없음: %s", "")
				return
			}

			diWaterQtyDI, exists := common.GetCurrentTagValueByCode("T000011")
			if !exists || diWaterQtyDI == nil {
				systemLog.RateLimitedWarnf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] init diWaterQtyDI 태그 데이터 없음: %s", "")
			}

			diWaterQtyPV, exists := common.GetCurrentTagValueByCode("T000012")
			if !exists || diWaterQtyPV == nil {
				systemLog.RateLimitedWarnf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] init diWaterQtyPV 태그 데이터 없음: %s", "")
			}

			worker, exists := common.GetCurrentTagValueByCode("T000008")
			if !exists || worker == nil {
				systemLog.RateLimitedWarnf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] init worker 태그 데이터 없음: %s", "")
			}

			// 날짜와 시간 설정
			currentTime := time.Now()
			date := currentTime.Format("1/2/2006") // MM/DD/YYYY 형식
			time := currentTime.Format("3:04:05 PM")
			millisecond := fmt.Sprintf("%d", currentTime.Nanosecond()/1000000) // 밀리초 변환

			// 예시: float64 타입을 문자열로 안전하게 변환
			// %v 포맷은 다양한 타입을 적절한 문자열로 변환
			vesselNameStr := fmt.Sprintf("%v", vesselName)
			productStr := fmt.Sprintf("%v", product)
			batchNoStr := fmt.Sprintf("%v", batchNo)
			diWaterQtyDIStr := fmt.Sprintf("%v", diWaterQtyDI)
			diWaterQtyPVStr := fmt.Sprintf("%v", diWaterQtyPV)
			workerStr := fmt.Sprintf("%v", worker)

			// JSON 메시지 생성
			msg := DIWATERMessage{
				Date:         date,
				Time:         time,
				Millisecond:  millisecond,                        // 필요한 경우
				VesselName:   convert.CleanString(vesselNameStr), // 예시 값, 실제로는 태그 조회 결과를 사용
				Product:      convert.CleanString(productStr),
				BatchNo:      convert.CleanString(batchNoStr),
				DIWaterQty:   convert.CleanString(diWaterQtyPVStr),
				DIWaterQtyDI: convert.CleanString(diWaterQtyDIStr),
				Worker:       convert.CleanString(workerStr),
			}

			messageBytes, err := json.Marshal(msg)
			if err != nil {
				systemLog.RateLimitedErrorf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] init JSON 마샬링 실패: %v", err.Error())
			}

			message := string(messageBytes)
			topic := fmt.Sprintf("JAHN/Mixer/%s/DIWATER", msg.VesselName)
			// systemLog.Infof("%s ::: %s", topic, message)
			// MQTT 메시지 발행
			err = commonMqtt.PublishMessage(client, topic, message)
			if err != nil {
				systemLog.RateLimitedErrorf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] init 메시지 발행 실패: %v", err.Error())
			} else {
				systemLog.RateLimitedInfof("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] init 메시지 '%s' 발행 성공", message)

				fmt.Printf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] init 메시지 '%s' 발행 성공\n", message)
			}
		} else {
			systemLog.RateLimitedDebugf("[pkg/system/script/serverScript.go] [productionProcessDataMQTTSend()] init 클라이언트가 연결되어 있지 않습니다. 30초마다 재연결을 시도합니다. %s", "")

			// 연결이 끊어진 상태면 30초마다 재연결 시도
			go commonMqtt.CheckAndReconnectMQTTClient(client)
		}
	}
}

package workers

import (
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"iotedge-master/pkg/config"
	"log"
)

type TagDataSendMQTTRequest struct {
	Tag         config.Tag
	ScaledValue interface{}
	Otime       string
}

var (
	TagDataSendMQTTQueue = make(chan TagDataSendMQTTRequest, 10000) // MQTT로 전송할 태그 데이터를 위한 채널
)

// InitTagDataSendMQTTWorkers initializes the workers for sending tag data to MQTT broker.
func InitTagDataSendMQTTWorkers() {
	opts := mqtt.NewClientOptions().AddBroker("tcp://192.168.10.44:1883")
	opts.SetClientID("SIMON_SIM") // 클라이언트 ID 설정

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatalf("MQTT에 연결 실패: %v", token.Error())
	}

	for i := 0; i < 5; i++ {
		go TagDataSendMQTTWorker(client)
	}
}

// TagDataSendMQTTWorker processes data from its own queue and sends it to MQTT broker.
func TagDataSendMQTTWorker(client mqtt.Client) {
	for request := range TagDataSendMQTTQueue {
		messageBody := fmt.Sprintf("Tag: %s, Value: %v, Time: %s", request.Tag.Name, request.ScaledValue, request.Otime)
		token := client.Publish("TopicTestRECV", 0, false, messageBody)
		token.Wait()
		if token.Error() != nil {
			log.Printf("메시지 전송 실패: %v", token.Error())
		} else {
			log.Printf("MQTT로 메시지 전송됨: %s", messageBody)
		}
	}
}

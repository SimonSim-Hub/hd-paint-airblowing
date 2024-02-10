package workers

import (
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"iotedge-master/pkg/config"
	"iotedge-master/pkg/logger"
)

var log = logger.GetLogger()

type TagDataSendMQTTRequest struct {
	Tag         config.Tag
	ScaledValue interface{}
	Otime       string
}

var (
	TagDataSendMQTTQueue = make(chan TagDataSendMQTTRequest, 10000)
)

func InitTagDataSendMQTTWorkers() {
	opts := mqtt.NewClientOptions().AddBroker("tcp://192.168.10.44:1883")
	opts.SetClientID("SIMON_SIM")

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatalf("MQTT에 연결 실패: %v", token.Error())
	}

	for i := 0; i < 5; i++ {
		go TagDataSendMQTTWorker(client)
	}
}

func TagDataSendMQTTWorker(client mqtt.Client) {
	for request := range TagDataSendMQTTQueue {
		messageBody := fmt.Sprintf("Tag: %s, Value: %v, Time: %s", request.Tag.Name, request.ScaledValue, request.Otime)
		token := client.Publish("TopicTestRECV", 0, false, messageBody)
		token.Wait()
		if token.Error() != nil {
			logger.LogInfoWithThrottle("메시지 전송 실패: %v", token.Error())
		} else {
			log.Debugf("MQTT로 메시지 전송됨: %s", messageBody)
		}
	}
}

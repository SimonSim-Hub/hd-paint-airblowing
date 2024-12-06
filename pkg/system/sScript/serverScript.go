package sScript

import (
	"encoding/json"
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"iotedge-master/pkg/communication/sCommon"
	"iotedge-master/pkg/communication/sMqtt"
	"net/http"
	"strings"
	"time"
)

type SimpleTagData struct {
	Name  string      `json:"name"`
	Code  string      `json:"code"`
	Value interface{} `json:"value"`
}

var mqttClient mqtt.Client

func InitServerScript() {
	// MQTT 연결 설정 및 주기적 데이터 전송 설정
	initMQTT()

	// REST API 서버 시작
	http.HandleFunc("/tag/", tagHandler)
	http.ListenAndServe(":8030", nil)
}

func initMQTT() {
	var err error
	mqttClient, err = sMqtt.ConnectMQTT("tcp://localhost:1883", "your-client-ideeeeeeeeeee", false, "", "")
	if err != nil {
		fmt.Println("MQTT 연결 실패:", err)
		return
	}

	ticker := time.NewTicker(1 * time.Second)
	go func() {
		for range ticker.C {
			sendTagDataViaMQTT()
		}
	}()
}

func tagHandler(w http.ResponseWriter, r *http.Request) {
	// 태그 코드 추출
	tagCode := strings.TrimPrefix(r.URL.Path, "/tag/")
	if tagCode == "" {
		http.Error(w, "Tag code is required", http.StatusBadRequest)
		return
	}

	// 태그 데이터 조회
	value, ok := sCommon.CurrentTagDataMap.Load(tagCode)
	if !ok {
		http.NotFound(w, r)
		return
	}

	tagData := value.(sCommon.TagData)
	simpleData := SimpleTagData{
		Name:  tagData.TagInfo.Name,
		Code:  tagData.TagInfo.Code,
		Value: tagData.Value,
	}

	// JSON 응답 생성
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(simpleData)
}

func sendTagDataViaMQTT() {
	var allTags []SimpleTagData
	sCommon.CurrentTagDataMap.Range(func(key, value interface{}) bool {
		tagData := value.(sCommon.TagData) // 타입 어설션 사용
		simpleData := SimpleTagData{
			Name:  tagData.TagInfo.Name,
			Code:  tagData.TagInfo.Code,
			Value: tagData.Value,
		}
		allTags = append(allTags, simpleData)
		return true
	})

	jsonData, err := json.Marshal(allTags)
	if err != nil {
		fmt.Println("JSON 직렬화 실패:", err)
		return
	}

	topic := "tags/data"
	err = sMqtt.PublishMessage(mqttClient, topic, 0, string(jsonData))
	if err != nil {
		fmt.Println("MQTT 전송 실패:", err)
	}
}

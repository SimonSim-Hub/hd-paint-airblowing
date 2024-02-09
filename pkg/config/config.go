package config

import (
	"encoding/json"
	"io/ioutil"
	"log"
)

// Device 구조체 정의
type Device struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

// Network 구조체 정의
// ModbusTCPNetwork 구조체는 ModbusTCP 네트워크 설정을 정의합니다.
type ModbusTCPNetwork struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	IP       string `json:"ip"`
	Port     int    `json:"port"`
	SlaveID  int    `json:"slaveId"`
	Device   string `json:"device"`
	Interval int    `json:"interval"`
	Timeout  int    `json:"timeOut"`
}

// OPCUANetwork 구조체는 OPC UA 네트워크 설정을 정의합니다.
type OPCUANetwork struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	IP       string `json:"ip"`
	Port     int    `json:"port"`
	Device   string `json:"device"`
	Interval int    `json:"interval"`
	Timeout  int    `json:"timeOut"`
}

// Tag 구조체는 tags.json 파일의 각 항목에 대응합니다.
type Tag struct {
	Name    string  `json:"name"`
	Code    string  `json:"code"`
	Device  string  `json:"device"`
	Address string  `json:"address"`
	Type    string  `json:"type"`
	Scaling bool    `json:"scaling"`
	Scale   float32 `json:"scale"`
	Offset  float32 `json:"offset"`
}

// Network 인터페이스는 ModbusTCPNetwork와 OPCUANetwork의 공통적인 메서드를 위한 인터페이스입니다.
// 이 예시에서는 구현된 메서드가 없지만, 필요에 따라 추가할 수 있습니다.
type Network interface{}

func ReadDevicesConfig(filename string) ([]Device, error) {
	var devices []Device
	bytes, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(bytes, &devices)
	if err != nil {
		return nil, err
	}
	return devices, nil
}

// ReadNetworksConfig 함수 수정
func ReadNetworksConfig(filename string) ([]Network, error) {
	bytes, err := ioutil.ReadFile(filename)
	if err != nil {
		log.Printf("Error reading %s file: %v", filename, err)
		return nil, err
	}

	var rawNetworks []map[string]interface{}
	if err := json.Unmarshal(bytes, &rawNetworks); err != nil {
		log.Printf("Error unmarshalling %s file: %v", filename, err)
		return nil, err
	}

	var networks []Network
	for _, rawNetwork := range rawNetworks {
		networkType, ok := rawNetwork["type"].(string)
		if !ok {
			log.Printf("Unable to assert network type for network: %+v", rawNetwork)
			continue
		}

		var network Network
		switch networkType {
		case "ModbusTCP":
			network = &ModbusTCPNetwork{}
		case "OPCUA":
			network = &OPCUANetwork{}
		default:
			log.Printf("Unsupported network type: %s", networkType)
			continue
		}

		if err := json.Unmarshal(toJSON(rawNetwork), &network); err != nil {
			log.Printf("Error unmarshalling network: %v", err)
			continue
		}

		networks = append(networks, network)
	}

	return networks, nil
}

// ReadTagsConfig 함수는 tags.json 파일을 읽어 Tag 슬라이스로 변환합니다.
func ReadTagsConfig(filePath string) ([]Tag, error) {
	bytes, err := ioutil.ReadFile(filePath)
	if err != nil {
		log.Printf("Error reading %s file: %v", filePath, err)
		return nil, err
	}

	var tags []Tag
	err = json.Unmarshal(bytes, &tags)
	if err != nil {
		log.Printf("Error unmarshalling %s file: %v", filePath, err)
		return nil, err
	}

	return tags, nil
}

// toJSON 함수는 map[string]interface{}를 JSON 바이트 슬라이스로 변환합니다.
func toJSON(v interface{}) []byte {
	bytes, err := json.Marshal(v)
	if err != nil {
		log.Printf("Error marshalling to JSON: %v", err)
		return nil
	}
	return bytes
}

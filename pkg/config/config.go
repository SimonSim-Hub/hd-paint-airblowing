package config

import (
	"encoding/json"
	"io/ioutil"
	"iotedge-master/pkg/logger"
)

var log = logger.GetLogger()

type Device struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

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

type OPCUANetwork struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	IP       string `json:"ip"`
	Port     int    `json:"port"`
	Device   string `json:"device"`
	Interval int    `json:"interval"`
	Timeout  int    `json:"timeOut"`
}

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

type Network interface{}

type ConfigData struct {
	Devices  []Device
	Networks []Network
	Tags     []Tag
}

func InitConfig(devicesFile, networksFile, tagsFile string) (*ConfigData, error) {
	devices, err := ReadDevicesConfig(devicesFile)
	if err != nil {
		log.Errorf("[pkg/config/config.go] [InitConfig()] 디바이스 설정 파일 읽기 오류 : %v", err)
		return nil, err
	}

	networks, err := ReadNetworksConfig(networksFile)
	if err != nil {
		log.Errorf("[pkg/config/config.go] [InitConfig()] 네트워크 설정 파일 읽기 오류 : %v", err)
		return nil, err
	}

	tags, err := ReadTagsConfig(tagsFile)
	if err != nil {
		log.Errorf("[pkg/config/config.go] [InitConfig()] 태그 설정 파일 읽기 오류 : %v", err)
		return nil, err
	}

	return &ConfigData{
		Devices:  devices,
		Networks: networks,
		Tags:     tags,
	}, nil
}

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
		log.Errorf("[pkg/config/config.go] [ReadNetworksConfig()] 네트워크 설정 파일 읽기 오류 %s file: %v", filename, err)
		return nil, err
	}

	var rawNetworks []map[string]interface{}
	if err := json.Unmarshal(bytes, &rawNetworks); err != nil {
		log.Errorf("[pkg/config/config.go] [ReadNetworksConfig()] JSON 언마샬링 오류: %s 파일: %v", filename, err)
		return nil, err
	}

	var networks []Network
	for _, rawNetwork := range rawNetworks {
		networkType, ok := rawNetwork["type"].(string)
		if !ok {
			log.Errorf("[pkg/config/config.go] [ReadNetworksConfig()] 네트워크 언마샬링 오류: %v", err)
			continue
		}

		var network Network
		switch networkType {
		case "ModbusTCP":
			network = &ModbusTCPNetwork{}
		case "OPCUA":
			network = &OPCUANetwork{}
		default:
			log.Errorf("[pkg/config/config.go] [ReadNetworksConfig()] 지원하지 않는 네트워크 타입: %s", networkType)
			continue
		}

		if err := json.Unmarshal(toJSON(rawNetwork), &network); err != nil {
			log.Errorf("[pkg/config/config.go] [ReadNetworksConfig()] 네트워크 언마샬링 오류: %v", err)
			continue
		}

		networks = append(networks, network)
	}

	return networks, nil
}

func ReadTagsConfig(filePath string) ([]Tag, error) {
	bytes, err := ioutil.ReadFile(filePath)
	if err != nil {
		log.Errorf("[pkg/config/config.go] [ReadTagsConfig()] 태그 설정 파일 읽기 오류: %s 파일: %v", filePath, err)
		return nil, err
	}

	var tags []Tag
	err = json.Unmarshal(bytes, &tags)
	if err != nil {
		log.Errorf("[pkg/config/config.go] [ReadTagsConfig()] 태그 JSON 언마샬링 오류: %s 파일: %v", filePath, err)
		return nil, err
	}

	return tags, nil
}

func toJSON(v interface{}) []byte {
	bytes, err := json.Marshal(v)
	if err != nil {
		log.Errorf("[pkg/config/config.go] [toJSON()] JSON 마샬링 오류: %v", err)
		return nil
	}
	return bytes
}

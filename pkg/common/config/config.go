package config

import (
	"encoding/json"
	"io/ioutil"
	"iotedge-master/pkg/logger"
	"net"
)

var log = logger.GetLogger()

type Device struct {
	Name    string `json:"name"`
	Code    string `json:"code"`
	Enabled bool   `json:"enabled"`
}

type ModbusTCPNetwork struct {
	Name       string `json:"name"`
	Code       string `json:"code"`
	ParentCode string `json:"parentCode"`
	Type       string `json:"type"`
	IP         string `json:"ip"`
	Port       int    `json:"port"`
	SlaveID    int    `json:"slaveId"`
	Interval   int    `json:"interval"`
	Timeout    int    `json:"timeOut"`
}

type OPCUANetwork struct {
	Name       string `json:"name"`
	Code       string `json:"code"`
	ParentCode string `json:"parentCode"`
	Type       string `json:"type"`
	IP         string `json:"ip"`
	Port       int    `json:"port"`
	Interval   int    `json:"interval"`
	Timeout    int    `json:"timeOut"`
}

type Tag struct {
	Name       string  `json:"name"`
	Code       string  `json:"code"`
	ParentCode string  `json:"parentCode"`
	Address    string  `json:"address"`
	Type       string  `json:"type"`
	Scaling    bool    `json:"scaling"`
	Scale      float32 `json:"scale"`
	Offset     float32 `json:"offset"`
}

type Network interface{}

type configData struct {
	Devices  []Device
	Networks []Network
	Tags     []Tag
}

var MACAddress string
var GlobalConfig configData

// InitGlobalConfig *********************************************************************************
// ********** 기능		: 초기 설정 데이터 로드
// ********** INPUT		: devicesFile, networksFile, tagsFile - 각각 디바이스, 네트워크, 태그 설정 파일의 경로
// ********** OUTPUT	: *ConfigData, error - 설정 데이터 및 발생할 수 있는 오류
// ********** 비고		: 설정 파일들을 읽어서 ConfigData 구조체를 생성하고 반환
// ********************************************************************************************
// InitGlobalConfig 함수는 주어진 설정 파일들을 읽어와서 전역 설정 변수에 저장합니다.
func InitGlobalConfig(devicesFile, networksFile, tagsFile string) {
	log.Debug("[pkg/common/config/config.go] [InitGlobalConfig()] MAC Address 조회 시작")
	MACAddress = getMACAddress()

	// Devices 설정 파일 로드
	devices, err := ReadDevicesConfig(devicesFile)
	if err != nil {
		log.Errorf("[pkg/common/config/config.go] [InitGlobalConfig()] 디바이스 설정 파일 읽기 오류: %v", err)
		GlobalConfig.Devices = []Device{}
	} else {
		GlobalConfig.Devices = devices
		log.Info("[pkg/common/config/config.go] [InitGlobalConfig()] 디바이스 설정 파일 로드 성공")
	}

	// Networks 설정 파일 로드
	networks, err := ReadNetworksConfig(networksFile)
	if err != nil {
		log.Errorf("[pkg/common/config/config.go] [InitGlobalConfig()] 네트워크 설정 파일 읽기 오류: %v", err)
		GlobalConfig.Networks = []Network{}
	} else {
		GlobalConfig.Networks = networks
		log.Info("[pkg/common/config/config.go] [InitGlobalConfig()] 네트워크 설정 파일 로드 성공")
	}

	// Tags 설정 파일 로드
	tags, err := ReadTagsConfig(tagsFile)
	if err != nil {
		log.Errorf("[pkg/common/config/config.go] [InitGlobalConfig()] 태그 설정 파일 읽기 오류: %v", err)
		GlobalConfig.Tags = []Tag{}
	} else {
		GlobalConfig.Tags = tags
		log.Info("[pkg/common/config/config.go] [InitGlobalConfig()] 태그 설정 파일 로드 성공")
	}

}

// GetMACAddress ******************************************************************************
// ********** 기능		: 시스템에서 활성 네트워크 인터페이스의 MAC 주소 검색
// ********** INPUT		: 없음
// ********** OUTPUT	: string
// ********** 비고		: 활성 상태의 네트워크 인터페이스가 없거나 MAC 주소를 찾을 수 없는 경우 오류 로깅
// ********************************************************************************************
func getMACAddress() string {
	interfaces, err := net.Interfaces()
	if err != nil {
		log.Errorf("[pkg/common/config/config.go] [getMACAddress()] MAC 주소 조회 중 에러 발생: %v", err)
		return "FF:FF:FF:FF:FF:FF" // 또는 적절한 대체 값
	}

	for _, interf := range interfaces {
		if interf.Flags&net.FlagUp != 0 && len(interf.HardwareAddr) != 0 {
			// MAC 주소를 문자열 형태로 반환
			return interf.HardwareAddr.String()
		}
	}

	log.Debugf("[pkg/common/config/config.go] [getMACAddress()] MAC 주소를 찾을 수 없음")
	return "FF:FF:FF:FF:FF:FF" // 또는 적절한 대체 값
}

// ReadDevicesConfig **************************************************************************
// ********** 기능		: 디바이스 설정 파일 읽기
// ********** INPUT		: filename - 디바이스 설정 파일의 경로
// ********** OUTPUT	: []Device, error - 디바이스 설정 목록 및 발생할 수 있는 오류
// ********** 비고		: 지정된 파일에서 디바이스 설정을 읽어서 []Device로 반환
// ********************************************************************************************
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

// ReadNetworksConfig *************************************************************************
// ********** 기능		: 네트워크 설정 파일 읽기
// ********** INPUT		: filename - 네트워크 설정 파일의 경로
// ********** OUTPUT	: []Network, error - 네트워크 설정 목록 및 발생할 수 있는 오류
// ********** 비고		: 지정된 파일에서 네트워크 설정을 읽어서 다형성을 지원하는 []Network로 반환
// ********************************************************************************************
func ReadNetworksConfig(filename string) ([]Network, error) {
	bytes, err := ioutil.ReadFile(filename)
	if err != nil {
		log.Errorf("[pkg/common/config/config.go] [ReadNetworksConfig()] 네트워크 설정 파일 읽기 오류 %s file: %v", filename, err)
		return nil, err
	}

	var rawNetworks []map[string]interface{}
	if err := json.Unmarshal(bytes, &rawNetworks); err != nil {
		log.Errorf("[pkg/common/config/config.go] [ReadNetworksConfig()] JSON 언마샬링 오류: %s 파일: %v", filename, err)
		return nil, err
	}

	var networks []Network
	for _, rawNetwork := range rawNetworks {
		networkType, ok := rawNetwork["type"].(string)
		if !ok {
			log.Errorf("[pkg/common/config/config.go] [ReadNetworksConfig()] 네트워크 언마샬링 오류: %v", err)
			continue
		}

		var network Network
		switch networkType {
		case "ModbusTCP":
			network = &ModbusTCPNetwork{}
		case "OPCUA":
			network = &OPCUANetwork{}
		default:
			log.Errorf("[pkg/common/config/config.go] [ReadNetworksConfig()] 지원하지 않는 네트워크 타입: %s", networkType)
			continue
		}

		if err := json.Unmarshal(toJSON(rawNetwork), &network); err != nil {
			log.Errorf("[pkg/common/config/config.go] [ReadNetworksConfig()] 네트워크 언마샬링 오류: %v", err)
			continue
		}

		networks = append(networks, network)
	}

	return networks, nil
}

// ReadTagsConfig *****************************************************************************
// ********** 기능		: 태그 설정 파일 읽기
// ********** INPUT		: filePath - 태그 설정 파일의 경로
// ********** OUTPUT	: []Tag, error - 태그 설정 목록 및 발생할 수 있는 오류
// ********** 비고		: 지정된 파일에서 태그 설정을 읽어서 []Tag로 반환
// ********************************************************************************************
func ReadTagsConfig(filePath string) ([]Tag, error) {
	bytes, err := ioutil.ReadFile(filePath)
	if err != nil {
		log.Errorf("[pkg/common/config/config.go] [ReadTagsConfig()] 태그 설정 파일 읽기 오류: %s 파일: %v", filePath, err)
		return nil, err
	}

	var tags []Tag
	err = json.Unmarshal(bytes, &tags)
	if err != nil {
		log.Errorf("[pkg/common/config/config.go] [ReadTagsConfig()] 태그 JSON 언마샬링 오류: %s 파일: %v", filePath, err)
		return nil, err
	}

	return tags, nil
}

// toJSON *************************************************************************************
// ********** 기능		: 인터페이스를 JSON 바이트 슬라이스로 변환
// ********** INPUT		: v - 마샬링할 인터페이스
// ********** OUTPUT	: []byte - 인터페이스의 JSON 표현
// ********** 비고		: 지정된 인터페이스를 JSON으로 마샬링. 오류 발생 시 로깅 후 nil 반환
// ********************************************************************************************
func toJSON(v interface{}) []byte {
	bytes, err := json.Marshal(v)
	if err != nil {
		log.Errorf("[pkg/common/config/config.go] [toJSON()] JSON 마샬링 오류: %v", err)
		return nil
	}
	return bytes
}

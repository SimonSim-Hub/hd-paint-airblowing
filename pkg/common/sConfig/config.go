package sConfig

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"iotedge-master/pkg/common/sSystemLog"
	"net"
	"sync"
)

var (
	ConfigPaths = map[string]string{
		"site":       "config/common/site.json",
		"devices":    "config/communication/common/devices.json",
		"networks":   "config/communication/common/networks.json",
		"tags":       "config/communication/common/tags.json",
		"sSystemLog": "config/systemLog.json",
	}
)

type SiteConfig struct {
	Name         string `json:"name"`
	Code         string `json:"code"`
	ServiceName  string `json:"serviceName"`
	RestApiURL   string `json:"restApiURL"`
	RestApiUseYN bool   `json:"restApiUseYN"`
	MqttUrl      string `json:"mqttUrl"`
	MqttInterval int    `json:"mqttInterval"`
	MqttUseYN    bool   `json:"mqttUseYN"`
	Mac          string `json:"mac"`
}

type Device struct {
	Name    string `json:"name"`
	Code    string `json:"code"`
	Enabled bool   `json:"enabled"`
}

type Network interface{}

type ModbusTCPNetwork struct {
	Name         string `json:"name"`
	Code         string `json:"code"`
	ParentCode   string `json:"parentCode"`
	Type         string `json:"type"`
	IP           string `json:"ip"`
	Port         int    `json:"port"`
	MqttUrl      string `json:"mqttUrl"`
	MqttInterval int    `json:"mqttInterval"`
	MqttUseYN    bool   `json:"mqttUseYN"`
	RestApiURL   string `json:"restApiURL"`
	RestApiUseYN bool   `json:"restApiUseYN"`
	SlaveID      int    `json:"slaveId"`
	Interval     int    `json:"interval"`
	Timeout      int    `json:"timeOut"`
}

type OPCUANetwork struct {
	Name         string `json:"name"`
	Code         string `json:"code"`
	ParentCode   string `json:"parentCode"`
	Type         string `json:"type"`
	IP           string `json:"ip"`
	Port         int    `json:"port"`
	MqttUrl      string `json:"mqttUrl"`
	MqttInterval int    `json:"mqttInterval"`
	MqttUseYN    bool   `json:"mqttUseYN"`
	RestApiURL   string `json:"restApiURL"`
	RestApiUseYN bool   `json:"restApiUseYN"`
	Interval     int    `json:"interval"`
	Timeout      int    `json:"timeOut"`
}

type Tag struct {
	Name       string  `json:"name"`
	Code       string  `json:"code"`
	ParentCode string  `json:"parentCode"`
	Address    string  `json:"address"`
	Type       string  `json:"type"`
	Length     int16   `json:"length"`
	Scaling    bool    `json:"scaling"`
	Scale      float64 `json:"scale"`
	Offset     float64 `json:"offset"`
	ByteSwap   bool    `json:"byteSwap"`
}

// 사이트 설정 파일을 읽고 로드합니다.
func ReadSiteConfig() (*SiteConfig, error) {
	filePath := ConfigPaths["site"]
	fileData, err := ioutil.ReadFile(filePath)
	if err != nil {
		sSystemLog.Errorf("사이트 설정 파일 읽기 실패: %v", err)
		return nil, err
	}
	var siteConfig SiteConfig
	err = json.Unmarshal(fileData, &siteConfig)
	if err != nil {
		sSystemLog.Errorf("사이트 설정 JSON 언마샬링 실패: %v", err)
		return nil, err
	}
	return &siteConfig, nil
}

// 장치 설정 파일을 읽고 디바이스 목록을 반환합니다.
func ReadDevicesConfig(filename string) ([]Device, error) {
	var devices []Device
	bytes, err := ioutil.ReadFile(filename)
	if err != nil {
		sSystemLog.Errorf("장치 설정 파일 읽기 실패: %v", err)
		return nil, err
	}
	err = json.Unmarshal(bytes, &devices)
	if err != nil {
		sSystemLog.Errorf("장치 설정 JSON 언마샬링 실패: %v", err)
		return nil, err
	}
	return devices, nil
}

// 네트워크 설정 파일을 읽고 네트워크 목록을 반환합니다.
func ReadNetworksConfig(filename string) ([]Network, error) {
	bytes, err := ioutil.ReadFile(filename)
	if err != nil {
		sSystemLog.Errorf("네트워크 설정 파일 읽기 실패: %v", err)
		return nil, err
	}

	var rawNetworks []map[string]interface{}
	if err := json.Unmarshal(bytes, &rawNetworks); err != nil {
		sSystemLog.Errorf("네트워크 설정 JSON 언마샬링 실패: %v", err)
		return nil, err
	}

	var networks []Network
	for _, rawNetwork := range rawNetworks {
		networkType, ok := rawNetwork["type"].(string)
		if !ok {
			sSystemLog.Errorf("네트워크 유형 언마샬링 오류: %v", err)
			continue
		}

		var network Network
		switch networkType {
		case "ModbusTCP":
			network = &ModbusTCPNetwork{}
		case "OPCUA":
			network = &OPCUANetwork{}
		default:
			sSystemLog.Warnf("지원하지 않는 네트워크 유형: %s", networkType)
			continue
		}

		if err := json.Unmarshal(toJSON(rawNetwork), &network); err != nil {
			sSystemLog.Errorf("특정 네트워크 설정 언마샬링 실패: %v", err)
			continue
		}

		networks = append(networks, network)
	}

	return networks, nil
}

func ReadTagsConfig(filePath string) ([]Tag, error) {
	bytes, err := ioutil.ReadFile(filePath)
	if err != nil {
		// log.Errorf("[pkg/common/sConfig/config.go] [ReadTagsConfig()] 태그 설정 파일 읽기 오류: %s 파일: %v", filePath, err)
		return nil, err
	}

	var tags []Tag
	err = json.Unmarshal(bytes, &tags)
	if err != nil {
		// log.Errorf("[pkg/common/sConfig/config.go] [ReadTagsConfig()] 태그 JSON 언마샬링 오류: %s 파일: %v", filePath, err)
		return nil, err
	}

	return tags, nil
}

func ReadFile(filePath string) ([]byte, error) {
	return ioutil.ReadFile(filePath)
}

func WriteFile(filePath string, data []byte) error {
	return ioutil.WriteFile(filePath, data, 0644)
}

// ######################################################################################################################################################################
// ######################################################################################################################################################################
// ######################################################################################################################################################################
// ######################################################################################################################################################################
// ######################################################################################################################################################################
// ######################################################################################################################################################################
// ######################################################################################################################################################################

type LoggerMaster struct {
	Name     string `json:"name"`
	Code     string `json:"code"`
	Mode     string `json:"mode"`
	Interval int64  `json:"interval"`
	Type     string `json:"type"`
	Table    string `json:"table"`
	Server   string `json:"server"`
	Port     string `json:"port"`
	Database string `json:"database"`
	SSLMode  string `json:"sslMode"`
	ID       string `json:"id"`
	Password string `json:"password"`
	Enabled  bool   `json:"enabled"`
}

type LoggerList struct {
	Code       string `json:"code"`
	ParentCode string `json:"parentCode"`
	TagCode    string `json:"tagCode"`
}

type UsbSerialConfig struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Port     string `json:"port"`
	BaudRate int    `json:"baudRate"`
	Parity   int    `json:"parity"`
	DataBits int    `json:"dataBits"`
	StopBits int    `json:"stopBits"`
	UseYN    bool   `json:"useYn"`
}

type configData struct {
	Site             *SiteConfig
	Devices          []Device
	Networks         []Network
	Tags             []Tag
	LoggerMaster     []LoggerMaster
	LoggerList       []LoggerList
	UsbSerialConfigs []UsbSerialConfig
}

var configMutex sync.RWMutex

var MACAddress string
var GlobalConfig configData

/*// InitGlobalConfig ***************************************************************************
// ********** 기능		: 초기 설정 데이터 로드
// ********** INPUT		: devicesFile, networksFile, tagsFile - 각각 디바이스, 네트워크, 태그 설정 파일의 경로
// ********** OUTPUT	: *ConfigData, error - 설정 데이터 및 발생할 수 있는 오류
// ********** 비고		: 설정 파일들을 읽어서 ConfigData 구조체를 생성하고 반환
// ********************************************************************************************
func InitGlobalConfig(siteFile, devicesFile, networksFile, tagsFile, loggerMasterFile, loggerListFile, usbSerialFile string) {
	configMutex.Lock()
	defer configMutex.Unlock()

	sSystemLog.Fmt("MAC Address 조회 시작")
	MACAddress = GetMACAddress()

	// Site 설정 파일 로드
	siteConfig, err := ReadSiteConfig(siteFile)
	if err != nil {
		sSystemLog.Fmt("사이트 설정 파일 읽기 오류: %v", err)
		GlobalConfig.Site = nil
	} else {
		GlobalConfig.Site = siteConfig
		sSystemLog.Fmt("사이트 설정 파일 로드 성공")
	}

	// Devices 설정 파일 로드
	devices, err := ReadDevicesConfig(devicesFile)
	if err != nil {
		sSystemLog.Fmt("디바이스 설정 파일 읽기 오류: %v", err)
		GlobalConfig.Devices = []Device{}
	} else {
		GlobalConfig.Devices = devices
		sSystemLog.Fmt("디바이스 설정 파일 로드 성공")
	}

	// Networks 설정 파일 로드
	networks, err := ReadNetworksConfig(networksFile)
	if err != nil {
		sSystemLog.Fmt("네트워크 설정 파일 읽기 오류: %v", err)
		GlobalConfig.Networks = []Network{}
	} else {
		GlobalConfig.Networks = networks
		sSystemLog.Fmt("네트워크 설정 파일 로드 성공")
	}

	// Tags 설정 파일 로드
	tags, err := ReadTagsConfig(tagsFile)
	if err != nil {
		sSystemLog.Fmt("태그 설정 파일 읽기 오류: %v", err)
		GlobalConfig.Tags = []Tag{}
	} else {
		GlobalConfig.Tags = tags
		sSystemLog.Fmt("태그 설정 파일 로드 성공")
	}

	// LoggerMaster 설정 파일 로드
	loggerMaster, err := ReadLoggerMasterConfig(loggerMasterFile)
	if err != nil {
		sSystemLog.Fmt("로거 마스터 설정 파일 읽기 오류: %v", err)
		GlobalConfig.LoggerMaster = []LoggerMaster{}
	} else {
		GlobalConfig.LoggerMaster = loggerMaster
		sSystemLog.Fmt("로거 마스터 설정 파일 로드 성공")
	}

	// LoggerList 설정 파일 로드
	loggerList, err := ReadLoggerListConfig(loggerListFile)
	if err != nil {
		sSystemLog.Fmt("로거 리스트 설정 파일 읽기 오류: %v \n", err)
		GlobalConfig.LoggerList = []LoggerList{}
	} else {
		GlobalConfig.LoggerList = loggerList
		sSystemLog.Fmt("로거 리스트 설정 파일 로드 성공")
	}

	// USB 시리얼 설정 파일 로드
	usbSerialConfigs, err := ReadUsbSerialConfig(usbSerialFile)
	if err != nil {
		sSystemLog.Fmt("USB 시리얼 설정 파일 읽기 오류:", err)
	} else {
		GlobalConfig.UsbSerialConfigs = usbSerialConfigs
		sSystemLog.Fmt("USB 시리얼 설정 파일 로드 성공")
	}
}*/

// GetMACAddress ******************************************************************************
// ********** 기능		: 시스템에서 활성 네트워크 인터페이스의 MAC 주소 검색
// ********** INPUT		: 없음
// ********** OUTPUT	: string
// ********** 비고		: 활성 상태의 네트워크 인터페이스가 없거나 MAC 주소를 찾을 수 없는 경우 오류 로깅
// ********************************************************************************************
func GetMACAddress() string {
	interfaces, err := net.Interfaces()
	if err != nil {
		// log.Errorf("[pkg/common/sConfig/config.go] [getMACAddress()] MAC 주소 조회 중 에러 발생: %v", err)
		return "FF:FF:FF:FF:FF:FF" // 또는 적절한 대체 값
	}

	for _, interf := range interfaces {
		if interf.Flags&net.FlagUp != 0 && len(interf.HardwareAddr) != 0 {
			// MAC 주소를 문자열 형태로 반환
			return interf.HardwareAddr.String()
		}
	}

	sSystemLog.Fmt("MAC 주소를 찾을 수 없음")
	return "FF:FF:FF:FF:FF:FF" // 또는 적절한 대체 값
}

// GetSiteStruct ****************************************************************************
// 기능: 사이트 설정 정보를 반환합니다.
// 입력: 없음
// 출력: SiteConfig - 현재 설정된 사이트 정보
// 비고:
//   - GlobalConfig.Site가 nil이 아니면 해당 값을 반환합니다.
//   - GlobalConfig.Site가 nil인 경우, 기본값으로 설정된 SiteConfig 구조체를 반환합니다.
//     기본값은 Name: "DefaultSiteName", MqttUrl: "tcp://localhost:1883",
//     RestApi: "http://localhost:8080", Mac: "00:00:00:00:00:00" 입니다.
//
// ******************************************************************************************
func GetSiteStruct() SiteConfig {
	configMutex.RLock()
	defer configMutex.RUnlock()

	if GlobalConfig.Site != nil {
		return *GlobalConfig.Site
	} else {
		return SiteConfig{
			Name:       "DefaultSiteName",
			MqttUrl:    "tcp://localhost:1883",
			RestApiURL: "localhost:8087",
			Mac:        "00:00:00:00:00:00",
		}
	}
}

// ReadTagsConfig *****************************************************************************
// ********** 기능		: 태그 설정 파일 읽기
// ********** INPUT		: filePath - 태그 설정 파일의 경로
// ********** OUTPUT	: []Tag, error - 태그 설정 목록 및 발생할 수 있는 오류
// ********** 비고		: 지정된 파일에서 태그 설정을 읽어서 []Tag로 반환
// ********************************************************************************************

// GetDeviceStruct ***********************************************************************
// ********** 기능        : 코드를 사용하여 디바이스 구조체 데이터 조회
// ********** INPUT       : deviceCode - 조회할 디바이스의 코드
// ********** OUTPUT      : Device, error - 디바이스 구조체 및 오류
// ********** 비고        : 전역 설정에서 해당 코드와 일치하는 디바이스 구조체 반환
// ***************************************************************************************
func GetDeviceStruct(deviceCode string) (Device, error) {
	configMutex.RLock()
	defer configMutex.RUnlock()

	for _, device := range GlobalConfig.Devices {
		if device.Code == deviceCode {
			return device, nil
		}
	}
	return Device{}, fmt.Errorf("디바이스 코드에 해당하는 디바이스 구조체를 찾을 수 없음: %s", deviceCode)
}

// GetNetworkStruct **********************************************************************
// ********** 기능        : 코드를 사용하여 네트워크 구조체 데이터 조회
// ********** INPUT       : networkCode - 조회할 네트워크의 코드
// ********** OUTPUT      : Network, error - 네트워크 구조체 및 오류
// ********** 비고        : 전역 설정에서 해당 코드와 일치하는 네트워크 구조체 반환
// ***************************************************************************************
func GetNetworkStruct(networkCode string) (interface{}, error) {
	configMutex.RLock()
	defer configMutex.RUnlock()

	for _, network := range GlobalConfig.Networks {
		// 네트워크 타입에 따라 적절한 구조체 반환
		switch n := network.(type) {
		case *ModbusTCPNetwork:
			if n.Code == networkCode {
				return n, nil // ModbusTCPNetwork 반환
			}
		case *OPCUANetwork:
			if n.Code == networkCode {
				return n, nil // OPCUANetwork 반환
			}
		}
	}
	return nil, fmt.Errorf("네트워크 코드에 해당하는 네트워크 구조체를 찾을 수 없음: %s", networkCode)
}

// GetTagStruct **************************************************************************
// ********** 기능        : 코드를 사용하여 태그 구조체 데이터 조회
// ********** INPUT       : tagCode - 조회할 태그의 코드
// ********** OUTPUT      : Tag, error - 태그 구조체 및 오류
// ********** 비고        : 전역 설정에서 해당 코드와 일치하는 태그 구조체 반환
// ***************************************************************************************
func GetTagStruct(tagCode string) (Tag, error) {
	configMutex.RLock()
	defer configMutex.RUnlock()

	for _, tag := range GlobalConfig.Tags {
		if tag.Code == tagCode {
			return tag, nil
		}
	}
	return Tag{}, fmt.Errorf("태그 코드에 해당하는 태그 구조체를 찾을 수 없음: %s", tagCode)
}

// ReadLoggerMasterConfig **********************************************************************
// ********** 기능    : 로거 마스터 설정 파일을 읽어들입니다.
// ********** INPUT   : filename - 로거 마스터 설정 파일의 경로
// ********** OUTPUT  : []LoggerMaster, error - 로거 마스터 설정 목록 및 발생할 수 있는 오류
// ********** 비고    : 지정된 파일에서 로거 마스터 설정을 읽어서 []LoggerMaster로 반환합니다.
//   - 파일 읽기 실패 또는 JSON 언마샬링 오류 시 오류 반환
//
// *********************************************************************************************
func ReadLoggerMasterConfig(filename string) ([]LoggerMaster, error) {
	var loggerMaster []LoggerMaster
	bytes, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(bytes, &loggerMaster)
	if err != nil {
		return nil, err
	}
	return loggerMaster, nil
}

// ReadLoggerListConfig ***********************************************************************
// ********** 기능    : 로거 리스트 설정 파일을 읽어들입니다.
// ********** INPUT   : filename - 로거 리스트 설정 파일의 경로
// ********** OUTPUT  : []LoggerList, error - 로거 리스트 설정 목록 및 발생할 수 있는 오류
// ********** 비고    : 지정된 파일에서 로거 리스트 설정을 읽어서 []LoggerList로 반환합니다.
//   - 파일 읽기 실패 또는 JSON 언마샬링 오류 시 오류 반환
//
// ********************************************************************************************
func ReadLoggerListConfig(filename string) ([]LoggerList, error) {
	var loggerList []LoggerList
	bytes, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(bytes, &loggerList)
	if err != nil {
		return nil, err
	}
	return loggerList, nil
}

// ReadUsbSerialConfig 함수는 USB 시리얼 설정 파일을 읽어 UsbSerialConfig 구조체 슬라이스로 반환합니다.
func ReadUsbSerialConfig(filename string) ([]UsbSerialConfig, error) {
	var configs []UsbSerialConfig
	bytes, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(bytes, &configs)
	if err != nil {
		return nil, err
	}
	return configs, nil
}

// GetTagByCode ****************************************************************************
// 기능: 주어진 태그 코드에 해당하는 태그 정보를 조회합니다.
// 입력: tagCode - 조회할 태그의 고유 코드
// 출력: Tag - 조회된 태그 정보, bool - 태그가 존재하는지 여부
// 비고:
//   - GlobalConfig.Tags 배열을 순회하면서 주어진 tagCode와 일치하는 태그 정보를 찾습니다.
//   - 일치하는 태그 정보가 있으면 해당 태그 구조체와 true를 반환합니다.
//   - 일치하는 태그 정보가 없으면 빈 태그 구조체와 false를 반환합니다.
//     이는 태그 코드에 해당하는 태그가 존재하지 않음을 나타냅니다.
//
// *****************************************************************************************
func GetTagByCode(tagCode string) (Tag, bool) {
	configMutex.Lock()
	defer configMutex.Unlock() // 이 방식으로 함수 종료 시 뮤텍스를 항상 해제
	for _, tag := range GlobalConfig.Tags {
		if tag.Code == tagCode {
			return tag, true
		}
	}
	return Tag{}, false // 태그를 찾지 못한 경우 여기서 함수가 종료되고, defer에 의해 뮤텍스 해제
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
		// log.Errorf("[pkg/common/sConfig/config.go] [toJSON()] JSON 마샬링 오류: %v", err)
		return nil
	}
	return bytes
}

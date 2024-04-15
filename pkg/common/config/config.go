package config

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"sync"

	// "iotedge-master/pkg/common/systemLog"
	"net"
)

type SystemLogConfig struct {
	Level            string `json:"level"`
	Path             string `json:"path"`
	MaxSize          int    `json:"maxSize"` // in megabytes
	MaxBackups       int    `json:"maxBackups"`
	MaxAge           int    `json:"maxAge"` // in days
	Compress         bool   `json:"compress"`
	ThrottleDuration int64  `json:"throttleDuration"` // in milliseconds
}

type SiteConfig struct {
	Name         string `json:"name"`
	Code         string `json:"code"`
	MqttUrl      string `json:"mqttUrl"`
	MqttInterval int64  `json:"mqttInterval"`
	MqttUseYN    bool   `json:"mqttUseYN"`
	RestApi      string `json:"restApi"`
	RestApiUseYN bool   `json:"restApiUseYN"`
	Mac          string `json:"mac"`
}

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
	Length     int16   `json:"length"`
	Scaling    bool    `json:"scaling"`
	Scale      float64 `json:"scale"`
	Offset     float64 `json:"offset"`
	ByteSwap   bool    `json:"byteSwap"`
}

type Network interface{}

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
	SystemLog        *SystemLogConfig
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

// InitGlobalConfig ***************************************************************************
// ********** 기능		: 초기 설정 데이터 로드
// ********** INPUT		: devicesFile, networksFile, tagsFile - 각각 디바이스, 네트워크, 태그 설정 파일의 경로
// ********** OUTPUT	: *ConfigData, error - 설정 데이터 및 발생할 수 있는 오류
// ********** 비고		: 설정 파일들을 읽어서 ConfigData 구조체를 생성하고 반환
// ********************************************************************************************
func InitGlobalConfig(systemLogFile, siteFile, devicesFile, networksFile, tagsFile, loggerMasterFile, loggerListFile, usbSerialFile string) {
	configMutex.Lock()
	defer configMutex.Unlock()

	fmt.Println("[pkg/common/config/config.go] [InitGlobalConfig()] MAC Address 조회 시작")
	MACAddress = GetMACAddress()

	// systemLogFile 로부터 로거 설정을 읽어와서 systemLog 패키지의 설정을 업데이트하는 부분을 추가합니다.
	systemLogConfig, err := ReadSystemLogConfig(systemLogFile)
	if err != nil {
		fmt.Printf("[pkg/common/config/config.go] [InitGlobalConfig()] 로거 설정 파일 읽기 오류: %v \n", err)
	} else {
		GlobalConfig.SystemLog = systemLogConfig
		fmt.Println("[pkg/common/config/config.go] [InitGlobalConfig()] 로거 설정 파일 로드 성공")
	}

	// Site 설정 파일 로드
	siteConfig, err := ReadSiteConfig(siteFile)
	if err != nil {
		fmt.Println("[pkg/common/config/config.go] [InitGlobalConfig()] 사이트 설정 파일 읽기 오류: %v", err)
		GlobalConfig.Site = nil
	} else {
		GlobalConfig.Site = siteConfig
		fmt.Println("[pkg/common/config/config.go] [InitGlobalConfig()] 사이트 설정 파일 로드 성공")
	}

	// Devices 설정 파일 로드
	devices, err := ReadDevicesConfig(devicesFile)
	if err != nil {
		fmt.Println("[pkg/common/config/config.go] [InitGlobalConfig()] 디바이스 설정 파일 읽기 오류: %v", err)
		GlobalConfig.Devices = []Device{}
	} else {
		GlobalConfig.Devices = devices
		fmt.Println("[pkg/common/config/config.go] [InitGlobalConfig()] 디바이스 설정 파일 로드 성공")
	}

	// Networks 설정 파일 로드
	networks, err := ReadNetworksConfig(networksFile)
	if err != nil {
		fmt.Println("[pkg/common/config/config.go] [InitGlobalConfig()] 네트워크 설정 파일 읽기 오류: %v", err)
		GlobalConfig.Networks = []Network{}
	} else {
		GlobalConfig.Networks = networks
		fmt.Println("[pkg/common/config/config.go] [InitGlobalConfig()] 네트워크 설정 파일 로드 성공")
	}

	// Tags 설정 파일 로드
	tags, err := ReadTagsConfig(tagsFile)
	if err != nil {
		fmt.Println("[pkg/common/config/config.go] [InitGlobalConfig()] 태그 설정 파일 읽기 오류: %v", err)
		GlobalConfig.Tags = []Tag{}
	} else {
		GlobalConfig.Tags = tags
		fmt.Println("[pkg/common/config/config.go] [InitGlobalConfig()] 태그 설정 파일 로드 성공")
	}

	// LoggerMaster 설정 파일 로드
	loggerMaster, err := ReadLoggerMasterConfig(loggerMasterFile)
	if err != nil {
		fmt.Println("[pkg/common/config/config.go] [InitGlobalConfig()] 로거 마스터 설정 파일 읽기 오류: %v", err)
		GlobalConfig.LoggerMaster = []LoggerMaster{}
	} else {
		GlobalConfig.LoggerMaster = loggerMaster
		fmt.Println("[pkg/common/config/config.go] [InitGlobalConfig()] 로거 마스터 설정 파일 로드 성공")
	}

	// LoggerList 설정 파일 로드
	loggerList, err := ReadLoggerListConfig(loggerListFile)
	if err != nil {
		fmt.Printf("[pkg/common/config/config.go] [InitGlobalConfig()] 로거 리스트 설정 파일 읽기 오류: %v \n", err)
		GlobalConfig.LoggerList = []LoggerList{}
	} else {
		GlobalConfig.LoggerList = loggerList
		fmt.Println("[pkg/common/config/config.go] [InitGlobalConfig()] 로거 리스트 설정 파일 로드 성공")
	}

	// USB 시리얼 설정 파일 로드
	usbSerialConfigs, err := ReadUsbSerialConfig(usbSerialFile)
	if err != nil {
		fmt.Println("[pkg/common/config/config.go] [InitGlobalConfig()] USB 시리얼 설정 파일 읽기 오류:", err)
	} else {
		GlobalConfig.UsbSerialConfigs = usbSerialConfigs
		fmt.Println("[pkg/common/config/config.go] [InitGlobalConfig()] USB 시리얼 설정 파일 로드 성공")
	}
}

// GetMACAddress ******************************************************************************
// ********** 기능		: 시스템에서 활성 네트워크 인터페이스의 MAC 주소 검색
// ********** INPUT		: 없음
// ********** OUTPUT	: string
// ********** 비고		: 활성 상태의 네트워크 인터페이스가 없거나 MAC 주소를 찾을 수 없는 경우 오류 로깅
// ********************************************************************************************
func GetMACAddress() string {
	interfaces, err := net.Interfaces()
	if err != nil {
		// log.Errorf("[pkg/common/config/config.go] [getMACAddress()] MAC 주소 조회 중 에러 발생: %v", err)
		return "FF:FF:FF:FF:FF:FF" // 또는 적절한 대체 값
	}

	for _, interf := range interfaces {
		if interf.Flags&net.FlagUp != 0 && len(interf.HardwareAddr) != 0 {
			// MAC 주소를 문자열 형태로 반환
			return interf.HardwareAddr.String()
		}
	}

	fmt.Println("[pkg/common/config/config.go] [getMACAddress()] MAC 주소를 찾을 수 없음")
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
			Name:    "DefaultSiteName",
			MqttUrl: "tcp://localhost:1883",
			RestApi: "http://localhost:8080",
			Mac:     "00:00:00:00:00:00",
		}
	}
}

// ReadSystemLogConfig *******************************************************************
// ********** 기능     : 로그 설정 파일 읽기
// ********** INPUT    : filename - 로그 설정 파일의 경로
// ********** OUTPUT   : *LogConfig, error - 로드된 로그 설정 및 발생할 수 있는 오류
// ********** 비고     : 지정된 파일에서 로그 설정을 읽어서 *LogConfig로 반환
// ***************************************************************************************
func ReadSystemLogConfig(filename string) (*SystemLogConfig, error) {
	var logConfig SystemLogConfig
	bytes, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(bytes, &logConfig)
	if err != nil {
		return nil, err
	}
	return &logConfig, nil
}

// ReadSiteConfig **********************************************************************
// 기능     : 사이트 설정 파일 읽기
// 입력     : filename - 사이트 설정 파일의 경로
// 출력     : *SiteConfig, error - 로드된 사이트 설정 및 발생할 수 있는 오류
// 비고     :
//  1. 지정된 파일 경로에서 사이트 설정 파일을 읽습니다.
//  2. 읽은 내용을 JSON 형태로 파싱하여 SiteConfig 구조체에 매핑합니다.
//  3. SiteConfig의 Mac 값이 비어있는 경우, 시스템에서 MAC 주소를 조회하여 할당합니다.
//  4. 변경된 SiteConfig가 있다면, 이를 다시 파일에 저장합니다.
//     파일 저장 과정에서 오류가 발생할 경우, 오류 메시지를 출력하되 함수 실행은 계속됩니다.
//
// ***************************************************************************************
func ReadSiteConfig(filename string) (*SiteConfig, error) {
	var siteConfig SiteConfig
	bytes, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(bytes, &siteConfig)
	if err != nil {
		return nil, err
	}

	// SiteConfig의 Mac 값이 비어있는 경우, 시스템의 MAC 주소로 설정
	if siteConfig.Mac == "" {
		fmt.Println("[pkg/common/config/config.go] [ReadSiteConfig()] MAC 주소가 비어 있으므로 시스템에서 조회")
		siteConfig.Mac = GetMACAddress()

		// 변경된 SiteConfig를 다시 파일에 저장
		updatedBytes, err := json.Marshal(siteConfig)
		if err != nil {
			fmt.Println("[pkg/common/config/config.go] [ReadSiteConfig()] 사이트 설정 업데이트 중 JSON 마샬링 오류:", err)
			// 여기서는 오류가 발생해도 반환하지 않고 로깅만 합니다.
		} else {
			if err := ioutil.WriteFile(filename, updatedBytes, 0644); err != nil {
				fmt.Println("[pkg/common/config/config.go] [ReadSiteConfig()] 사이트 설정 파일 업데이트 오류:", err)
				// 여기서는 오류가 발생해도 반환하지 않고 로깅만 합니다.
			} else {
				fmt.Println("[pkg/common/config/config.go] [ReadSiteConfig()] 사이트 설정 파일이 업데이트되었습니다.")
			}
		}
	}

	return &siteConfig, nil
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
		// log.Errorf("[pkg/common/config/config.go] [ReadNetworksConfig()] 네트워크 설정 파일 읽기 오류 %s file: %v", filename, err)
		return nil, err
	}

	var rawNetworks []map[string]interface{}
	if err := json.Unmarshal(bytes, &rawNetworks); err != nil {
		// log.Errorf("[pkg/common/config/config.go] [ReadNetworksConfig()] JSON 언마샬링 오류: %s 파일: %v", filename, err)
		return nil, err
	}

	var networks []Network
	for _, rawNetwork := range rawNetworks {
		networkType, ok := rawNetwork["type"].(string)
		if !ok {
			fmt.Println("[pkg/common/config/config.go] [ReadNetworksConfig()] 네트워크 언마샬링 오류: %v", err)
			continue
		}

		var network Network
		switch networkType {
		case "ModbusTCP":
			network = &ModbusTCPNetwork{}
		case "OPCUA":
			network = &OPCUANetwork{}
		default:
			// log.Errorf("[pkg/common/config/config.go] [ReadNetworksConfig()] 지원하지 않는 네트워크 타입: %s", networkType)
			continue
		}

		if err := json.Unmarshal(toJSON(rawNetwork), &network); err != nil {
			// log.Errorf("[pkg/common/config/config.go] [ReadNetworksConfig()] 네트워크 언마샬링 오류: %v", err)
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
		// log.Errorf("[pkg/common/config/config.go] [ReadTagsConfig()] 태그 설정 파일 읽기 오류: %s 파일: %v", filePath, err)
		return nil, err
	}

	var tags []Tag
	err = json.Unmarshal(bytes, &tags)
	if err != nil {
		// log.Errorf("[pkg/common/config/config.go] [ReadTagsConfig()] 태그 JSON 언마샬링 오류: %s 파일: %v", filePath, err)
		return nil, err
	}

	return tags, nil
}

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
	return Device{}, fmt.Errorf("[pkg/common/config/config.go] [GetDeviceStruct()] 디바이스 코드에 해당하는 디바이스 구조체를 찾을 수 없음: %s", deviceCode)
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
	return nil, fmt.Errorf("[pkg/common/config/config.go] [GetNetworkStruct()] 네트워크 코드에 해당하는 네트워크 구조체를 찾을 수 없음: %s", networkCode)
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
	return Tag{}, fmt.Errorf("[pkg/common/config/config.go] [GetTagStruct()] 태그 코드에 해당하는 태그 구조체를 찾을 수 없음: %s", tagCode)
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
		// log.Errorf("[pkg/common/config/config.go] [toJSON()] JSON 마샬링 오류: %v", err)
		return nil
	}
	return bytes
}

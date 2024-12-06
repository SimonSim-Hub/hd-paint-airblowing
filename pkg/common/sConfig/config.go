package sConfig

import (
	"encoding/json"
	"io/ioutil"
	"iotedge-master/pkg/common/sSystemLog"
	"net"
)

var (
	ConfigPaths = map[string]string{
		"site":         "config/common/site.json",
		"devices":      "config/communication/common/devices.json",
		"networks":     "config/communication/common/networks.json",
		"tags":         "config/communication/common/tags.json",
		"alarm":        "config/system/alarm/alarm.json",
		"loggerMaster": "config/system/dataLogger/loggerMaster.json",
		"loggerList":   "config/system/dataLogger/loggerList.json",
		"sSystemLog":   "config/systemLog.json",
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

type MCProtocolNetwork struct {
	Name              string `json:"name"`
	Code              string `json:"code"`
	ParentCode        string `json:"parentCode"`
	Type              string `json:"type"`
	IP                string `json:"ip"`
	Port              int    `json:"port"`
	NetworkNumber     string `json:"networkNumber"`     // 네트워크 번호 추가
	PCNumber          string `json:"pcNumber"`          // PC 번호 추가
	UnitIONumber      string `json:"unitIONumber"`      // 유닛 IO 번호 추가
	UnitStationNumber string `json:"unitStationNumber"` // 유닛 스테이션 번호 추가
	MqttUrl           string `json:"mqttUrl"`
	MqttInterval      int    `json:"mqttInterval"`
	MqttUseYN         bool   `json:"mqttUseYN"`
	RestApiURL        string `json:"restApiURL"`
	RestApiUseYN      bool   `json:"restApiUseYN"`
	Interval          int    `json:"interval"`
	Timeout           int    `json:"timeOut"`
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

// Alarm 구조체 정의
type Alarm struct {
	ParentCode string  `json:"parentCode"`
	Type       string  `json:"type"`
	Value      float64 `json:"value"`
}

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
	AlarmUseYN bool   `json:"alarmUseYN"`
	AlarmType  string `json:"alarmType"`
}

// ReadSiteConfig 사이트 설정 파일을 읽고 로드합니다.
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

// ReadDevicesConfig 장치 설정 파일을 읽고 디바이스 목록을 반환합니다.
func ReadDevicesConfig(filePath string) ([]Device, error) {
	var devices []Device
	bytes, err := ioutil.ReadFile(filePath)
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

// ReadNetworksConfig 네트워크 설정 파일을 읽고 네트워크 목록을 반환합니다.
func ReadNetworksConfig(filePath string) ([]Network, error) {
	bytes, err := ioutil.ReadFile(filePath)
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
		case "MCProtocol": // MCProtocol 지원 추가
			network = &MCProtocolNetwork{}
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

func ReadTagsConfig() ([]Tag, error) {
	filePath := ConfigPaths["tags"]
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

// GetTagStructByCode 주어진 태그 코드에 해당하는 태그 정보를 조회합니다.
func GetTagStructByCode(filePath, tagCode string) (Tag, bool) {
	// 태그 설정 파일 읽기
	tags, err := ReadTagsConfig()
	if err != nil {
		sSystemLog.Errorf("태그 설정 파일 읽기 오류: %s 파일: %v", filePath, err)
		return Tag{}, false
	}

	// 태그 코드로 태그 정보 검색
	for _, tag := range tags {
		if tag.Code == tagCode {
			return tag, true
		}
	}
	return Tag{}, false // 태그를 찾지 못한 경우
}

// ReadAlarmConfig 알람 설정 파일을 읽어들입니다.
func ReadAlarmConfig() ([]Alarm, error) {
	filePath := ConfigPaths["alarm"]
	bytes, err := ioutil.ReadFile(filePath)
	if err != nil {
		sSystemLog.Errorf("알람 설정 파일 읽기 실패: %v", err)
		return nil, err
	}

	var alarms []Alarm
	err = json.Unmarshal(bytes, &alarms)
	if err != nil {
		sSystemLog.Errorf("알람 설정 JSON 언마샬링 실패: %v", err)
		return nil, err
	}

	return alarms, nil
}

// WriteAlarmConfig 알람 설정을 파일에 씁니다.
func WriteAlarmConfig(alarms []Alarm) error {
	filePath := ConfigPaths["alarm"]
	data, err := json.MarshalIndent(alarms, "", "  ")
	if err != nil {
		sSystemLog.Errorf("알람 설정 JSON 마샬링 실패: %v", err)
		return err
	}
	err = ioutil.WriteFile(filePath, data, 0644)
	if err != nil {
		sSystemLog.Errorf("알람 설정 파일 쓰기 실패: %v", err)
		return err
	}
	return nil
}

// GetAlarmsByParentCode 주어진 parentCode에 해당하는 알람 정보를 조회합니다.
func GetAlarmsByParentCode(parentCode string) ([]Alarm, bool) {
	// 알람 설정 파일 읽기
	alarms, err := ReadAlarmConfig()
	if err != nil {
		sSystemLog.Errorf("알람 설정 파일 읽기 오류: %v", err)
		return nil, false
	}

	// parentCode로 알람 정보 검색
	var filteredAlarms []Alarm
	for _, alarm := range alarms {
		if alarm.ParentCode == parentCode {
			filteredAlarms = append(filteredAlarms, alarm)
		}
	}

	if len(filteredAlarms) == 0 {
		return nil, false // 알람을 찾지 못한 경우
	}

	return filteredAlarms, true
}

// ReadLoggerMasterConfig 로거 마스터 설정 파일을 읽어들입니다.
func ReadLoggerMasterConfig() ([]LoggerMaster, error) {
	filePath := ConfigPaths["loggerMaster"]
	var loggerMaster []LoggerMaster
	bytes, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(bytes, &loggerMaster)
	if err != nil {
		return nil, err
	}
	return loggerMaster, nil
}

// ReadLoggerListConfig 로거 리스트 설정 파일을 읽어들입니다.
func ReadLoggerListConfig() ([]LoggerList, error) {
	filePath := ConfigPaths["loggerList"]
	var loggerList []LoggerList
	bytes, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(bytes, &loggerList)
	if err != nil {
		return nil, err
	}
	return loggerList, nil
}

func ReadLoggerListByParentCode(parentCode string) ([]LoggerList, error) {
	// Read the logger list configuration
	loggerList, err := ReadLoggerListConfig()
	if err != nil {
		return nil, err
	}

	// Filter the logger list by parent code
	var filteredList []LoggerList
	for _, logger := range loggerList {
		if logger.ParentCode == parentCode {
			filteredList = append(filteredList, logger)
		}
	}

	return filteredList, nil
}

// GetMacAddress 시스템에서 활성 네트워크 인터페이스의 MAC 주소 검색
func GetMacAddress() (string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		// log.Errorf("[pkg/common/sConfig/config.go] [getMACAddress()] MAC 주소 조회 중 에러 발생: %v", err)
		return "FF:FF:FF:FF:FF:FF", err // 또는 적절한 대체 값
	}

	for _, interf := range interfaces {
		if interf.Flags&net.FlagUp != 0 && len(interf.HardwareAddr) != 0 {
			// MAC 주소를 문자열 형태로 반환
			return interf.HardwareAddr.String(), nil
		}
	}

	sSystemLog.Fmt("MAC 주소를 찾을 수 없음")
	return "FF:FF:FF:FF:FF:FF", err // 또는 적절한 대체 값
}

// toJSON 인터페이스를 JSON 바이트 슬라이스로 변환
func toJSON(v interface{}) []byte {
	bytes, err := json.Marshal(v)
	if err != nil {
		// log.Errorf("[pkg/common/sConfig/config.go] [toJSON()] JSON 마샬링 오류: %v", err)
		return nil
	}
	return bytes
}

func ReadFile(filePath string) ([]byte, error) {
	return ioutil.ReadFile(filePath)
}

func WriteFile(filePath string, data []byte) error {
	return ioutil.WriteFile(filePath, data, 0644)
}

package sServerInterface

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"iotedge-master/pkg/common/sSystemLog"
	"os/exec"
	"strings"
	"sync"
)

var (
	configMutex sync.RWMutex
	configPaths = map[string]string{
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

func ReadFile(filePath string) ([]byte, error) {
	return ioutil.ReadFile(filePath)
}

func WriteFile(filePath string, data []byte) error {
	return ioutil.WriteFile(filePath, data, 0644)
}

func readSiteConfig() (*SiteConfig, error) {
	filePath := configPaths["site"]
	fileData, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	var siteConfig SiteConfig
	err = json.Unmarshal(fileData, &siteConfig)
	if err != nil {
		return nil, err
	}
	return &siteConfig, nil
}

// RestartService 서비스 이름을 받아 OS에 맞게 서비스를 재시작합니다.
func RestartService(serviceName string) {
	var cmd *exec.Cmd

	if strings.Contains(strings.ToLower(serviceName), ".exe") {
		// 윈도우 시스템 예상
		cmd = exec.Command("cmd", "/C", "net", "stop", serviceName, "&", "net", "start", serviceName)
	} else {
		// 리눅스 시스템 예상
		cmd = exec.Command("bash", "-c", fmt.Sprintf("sudo systemctl restart %s", serviceName))
	}

	if output, err := cmd.CombinedOutput(); err != nil {
		sSystemLog.Errorf("서비스 %s 재시작 중 오류 발생: %v, 출력: %s", serviceName, err, string(output))
	} else {
		sSystemLog.Infof("서비스 %s를 성공적으로 재시작하였습니다.", serviceName)
	}
}

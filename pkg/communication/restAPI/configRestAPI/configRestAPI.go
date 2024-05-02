package configRestAPI

import (
	"encoding/json"
	"io/ioutil"
	"iotedge-master/pkg/common/systemLog"
	"net/http"
	"os"
	"strings"
)

var configPaths = map[string]string{
	"devices":   "config/communication/common/devices.json",
	"networks":  "config/communication/common/networks.json",
	"tags":      "config/communication/common/tags.json",
	"systemLog": "config/systemLog.json",
}

type SiteConfig struct {
	RestApiURL   string `json:"restApiURL"`
	RestApiUseYN bool   `json:"restApiUseYN"`
}

func InitConfigRestAPI() {
	siteConfig, err := loadSiteConfig("config/common/site.json")
	if err != nil {
		systemLog.Errorf("사이트 설정을 로드하지 못했습니다.: %v", err)
		return
	}

	if !siteConfig.RestApiUseYN {
		systemLog.Infof("사이트 설정 REST API 사용 안 함")
		return
	}

	systemLog.Infof("REST API 초기화 시작")

	http.HandleFunc("/api/config/get/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		configType := strings.TrimPrefix(r.URL.Path, "/api/config/get/")
		GetConfig(w, r, configType)
	})

	http.HandleFunc("/api/config/set/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		configType := strings.TrimPrefix(r.URL.Path, "/api/config/set/")
		PostConfig(w, r, configType)
	})

	err = http.ListenAndServe(siteConfig.RestApiURL, nil)
	if err != nil {
		panic(err)
	}

	systemLog.Infof("REST API 초기화 성공")
}

func loadSiteConfig(path string) (*SiteConfig, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var config SiteConfig
	err = json.NewDecoder(file).Decode(&config)
	if err != nil {
		return nil, err
	}
	return &config, nil
}

func GetConfig(w http.ResponseWriter, r *http.Request, configType string) {
	configPath, ok := configPaths[configType]
	if !ok {
		http.Error(w, "잘못된 설정 유형이 요청됨", http.StatusBadRequest)
		systemLog.Errorf("잘못된 설정 유형이 요청됨: %v", http.StatusBadRequest)
		systemLog.Fmt("잘못된 설정 유형이 요청됨: %v", http.StatusBadRequest)
		return
	}

	file, err := os.Open(configPath)
	if err != nil {
		http.Error(w, "설정 파일을 열지 못했습니다: "+err.Error(), http.StatusInternalServerError)
		systemLog.Errorf("설정 파일을 열지 못했습니다: %v", http.StatusInternalServerError)
		systemLog.Fmt("설정 파일을 열지 못했습니다: %v", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := ioutil.ReadAll(file)
	if err != nil {
		http.Error(w, "설정 파일을 읽지 못했습니다: "+err.Error(), http.StatusInternalServerError)
		systemLog.Errorf("설정 파일을 읽지 못했습니다: %v", http.StatusInternalServerError)
		systemLog.Fmt("설정 파일을 읽지 못했습니다: %v", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func PostConfig(w http.ResponseWriter, r *http.Request, configType string) {
	configPath, ok := configPaths[configType]
	if !ok {
		http.Error(w, "잘못된 설정 유형이 요청됨", http.StatusBadRequest)
		systemLog.Errorf("잘못된 설정 유형이 요청됨: %v", http.StatusBadRequest)
		systemLog.Fmt("잘못된 설정 유형이 요청됨: %v", http.StatusBadRequest)
		return
	}

	var configData json.RawMessage
	err := json.NewDecoder(r.Body).Decode(&configData)
	if err != nil {
		http.Error(w, "잘못된 JSON 데이터: "+err.Error(), http.StatusBadRequest)
		systemLog.Errorf("잘못된 JSON 데이터: %v", http.StatusBadRequest)
		systemLog.Fmt("잘못된 JSON 데이터: %v", http.StatusBadRequest)
		return
	}

	err = ioutil.WriteFile(configPath, configData, 0644)
	if err != nil {
		http.Error(w, "구성 파일을 쓰지 못했습니다: "+err.Error(), http.StatusInternalServerError)
		systemLog.Errorf("구성 파일을 쓰지 못했습니다: %v", http.StatusInternalServerError)
		systemLog.Fmt("구성 파일을 쓰지 못했습니다: %v", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

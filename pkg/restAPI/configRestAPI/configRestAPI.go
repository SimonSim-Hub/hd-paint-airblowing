package configRestAPI

import (
	"encoding/json"
	"io/ioutil"
	"net/http"
	"os"
	"strings"
)

type Config struct {
	// 설정 구조에 맞게 필드를 정의하세요.
	Setting1 string `json:"setting1"`
	Setting2 int    `json:"setting2"`
}

// 설정 파일 경로 구성
var configPaths = map[string]string{
	"devices":  "config/devices.json",
	"networks": "config/networks.json",
	"tags":     "config/tags.json",
	"workers":  "config/workers.json",
}

func Init() {
	// 설정 파일을 읽는 라우트
	http.HandleFunc("/api/config/get/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		// "/api/config/get/" 이후의 경로를 추출하여 설정 유형으로 사용
		configType := strings.TrimPrefix(r.URL.Path, "/api/config/get/")
		GetConfig(w, r, configType)
	})

	// 설정 파일을 수정하는 라우트
	http.HandleFunc("/api/config/set/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		// "/api/config/set/" 이후의 경로를 추출하여 설정 유형으로 사용
		configType := strings.TrimPrefix(r.URL.Path, "/api/config/set/")
		PostConfig(w, r, configType)
	})

	err := http.ListenAndServe(":1274", nil)
	if err != nil {
		panic(err)
	}
}

// GetConfig 함수: 요청된 설정 종류에 따라 해당 설정 파일의 데이터를 읽어 반환합니다.
func GetConfig(w http.ResponseWriter, r *http.Request, configType string) {
	configPath, ok := configPaths[configType]
	if !ok {
		http.Error(w, "Invalid config type requested", http.StatusBadRequest)
		return
	}

	file, err := os.Open(configPath)
	if err != nil {
		http.Error(w, "Failed to open config file: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := ioutil.ReadAll(file)
	if err != nil {
		http.Error(w, "Failed to read config file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

// PostConfig 함수: 요청된 설정 종류에 따라 해당 설정 파일에 데이터를 저장합니다.
func PostConfig(w http.ResponseWriter, r *http.Request, configType string) {
	configPath, ok := configPaths[configType]
	if !ok {
		http.Error(w, "Invalid config type requested", http.StatusBadRequest)
		return
	}

	var configData json.RawMessage
	err := json.NewDecoder(r.Body).Decode(&configData)
	if err != nil {
		http.Error(w, "Invalid JSON data: "+err.Error(), http.StatusBadRequest)
		return
	}

	// 설정 파일에 데이터 저장
	err = ioutil.WriteFile(configPath, configData, 0644)
	if err != nil {
		http.Error(w, "Failed to write config file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

package sServerInterface

import (
	"encoding/json"
	"iotedge-master/pkg/common/sSystemLog"
	"net/http"
	"strings"
)

func InitRESTAPI() {
	sSystemLog.Infof("REST API 서버 초기화 시작")

	siteConfig, err := readSiteConfig()
	if err != nil {
		sSystemLog.Errorf("사이트 설정을 로드하지 못했습니다: %v", err)
		return
	}

	if !siteConfig.RestApiUseYN {
		sSystemLog.Infof("사이트 설정에서 REST API 사용이 비활성화됨")
		return
	}

	http.HandleFunc("/api/config/get/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			http.Error(w, "허용되지 않는 메소드", http.StatusMethodNotAllowed)
			sSystemLog.Fmt("허용되지 않는 메소드 %v", http.StatusMethodNotAllowed)
			return
		}
		configType := strings.TrimPrefix(r.URL.Path, "/api/sConfig/get/")
		GetConfig(w, r, configType)
	})

	http.HandleFunc("/api/config/set/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "허용되지 않는 메소드", http.StatusMethodNotAllowed)
			sSystemLog.Fmt("허용되지 않는 메소드 %v", http.StatusMethodNotAllowed)
			return
		}
		configType := strings.TrimPrefix(r.URL.Path, "/api/sConfig/set/")
		PostConfig(w, r, configType)
	})

	http.HandleFunc("/api/system/restart", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			http.Error(w, "허용되지 않는 메소드", http.StatusMethodNotAllowed)
			sSystemLog.Fmt("허용되지 않는 메소드 %v", http.StatusMethodNotAllowed)
			return
		}
		RestartService(siteConfig.ServiceName)
		sSystemLog.Infof("서비스 %s 재시작 요청이 성공적으로 처리되었습니다.", siteConfig.ServiceName)
		sSystemLog.Fmt("서비스 %s 재시작 요청이 성공적으로 처리되었습니다.", siteConfig.ServiceName)
	})

	err = http.ListenAndServe(siteConfig.RestApiURL, nil)
	if err != nil {
		sSystemLog.Errorf("REST API 서버 실행 실패: %v", err)
		sSystemLog.Fmt("REST API 서버 실행 실패: %v", err)
		panic(err) // 또는 적절한 오류 처리
	}

	sSystemLog.Infof("REST API 초기화 성공")
}

func GetConfig(w http.ResponseWriter, r *http.Request, configType string) {
	configPath, ok := configPaths[configType]
	if !ok {
		http.Error(w, "잘못된 설정 유형이 요청됨", http.StatusBadRequest)
		sSystemLog.Errorf("잘못된 설정 유형이 요청됨: %v", http.StatusBadRequest)
		sSystemLog.Fmt("잘못된 설정 유형이 요청됨: %v", http.StatusBadRequest)
		return
	}
	data, err := ReadFile(configPath)
	if err != nil {
		http.Error(w, "설정 파일을 읽지 못했습니다: "+err.Error(), http.StatusInternalServerError)
		sSystemLog.Errorf("설정 파일을 읽지 못했습니다: %v", http.StatusInternalServerError)
		sSystemLog.Fmt("설정 파일을 읽지 못했습니다: %v", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func PostConfig(w http.ResponseWriter, r *http.Request, configType string) {
	configPath, ok := configPaths[configType]
	if !ok {
		http.Error(w, "잘못된 설정 유형이 요청됨", http.StatusBadRequest)
		sSystemLog.Errorf("잘못된 설정 유형이 요청됨: %v", http.StatusBadRequest)
		sSystemLog.Fmt("잘못된 설정 유형이 요청됨: %v", http.StatusBadRequest)
		return
	}
	var configData json.RawMessage
	err := json.NewDecoder(r.Body).Decode(&configData)
	if err != nil {
		http.Error(w, "잘못된 JSON 데이터: "+err.Error(), http.StatusBadRequest)
		sSystemLog.Errorf("잘못된 JSON 데이터: %v", http.StatusBadRequest)
		sSystemLog.Fmt("잘못된 JSON 데이터: %v", http.StatusBadRequest)
		return
	}
	if err := WriteFile(configPath, configData); err != nil {
		http.Error(w, "구성 파일을 쓰지 못했습니다: "+err.Error(), http.StatusInternalServerError)
		sSystemLog.Errorf("구성 파일을 쓰지 못했습니다: %v", http.StatusInternalServerError)
		sSystemLog.Fmt("구성 파일을 쓰지 못했습니다: %v", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

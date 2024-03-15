package common

import (
	"encoding/json"
	"io/ioutil"
	"iotedge-master/pkg/common/systemLog"
)

var log = systemLog.GetLogger()

type WorkerConfigEntry struct {
	Name    string `json:"name"`
	Code    string `json:"code"`
	Size    int    `json:"size"`
	Enabled bool   `json:"enabled"`
}

func LoadWorkerConfig(filePath string) []WorkerConfigEntry {
	log.Debug("[pkg/monitoring/monitoring.go] [LoadWorkerConfig] 시작")
	var config []WorkerConfigEntry
	bytes, err := ioutil.ReadFile(filePath)
	if err != nil {
		log.Errorf("[pkg/monitoring/monitoring.go] [LoadWorkerConfig] 워커 설정파일 읽기 오류: %v", err)
		return nil
	}
	err = json.Unmarshal(bytes, &config)
	if err != nil {
		log.Errorf("[pkg/monitoring/monitoring.go] [LoadWorkerConfig] 워커 설정파일 Unmarshal 오류: %v", err)
		return nil
	}
	log.Info("[pkg/monitoring/monitoring.go] [LoadWorkerConfig] 워커 설정 파일 로드 성공")
	return config
}

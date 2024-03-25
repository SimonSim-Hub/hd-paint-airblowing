package common

import (
	"encoding/json"
	"io/ioutil"
	"iotedge-master/pkg/common/systemLog"
	tagDataMemory "iotedge-master/pkg/workers/monitoring"
)

type WorkerConfigEntry struct {
	Name    string `json:"name"`
	Code    string `json:"code"`
	Size    int    `json:"size"`
	Enabled bool   `json:"enabled"`
}

func LoadWorkerConfig(filePath string) []WorkerConfigEntry {
	systemLog.Infof("[pkg/workers/common/common.go] [LoadWorkerConfig()] Worker 설정 시작")
	var config []WorkerConfigEntry
	bytes, err := ioutil.ReadFile(filePath)
	if err != nil {
		systemLog.Errorf("[pkg/workers/common/common.go] [LoadWorkerConfig()] 워커 설정파일 읽기 오류: %v", err)
		return nil
	}
	err = json.Unmarshal(bytes, &config)
	if err != nil {
		systemLog.Errorf("[pkg/workers/common/common.go] [LoadWorkerConfig()] 워커 설정파일 Unmarshal 오류: %v", err)
		return nil
	}
	systemLog.Infof("[pkg/workers/common/common.go] [LoadWorkerConfig()] 워커 설정 파일 로드 성공")
	return config
}

func GetCurrentTagValueByCode(tagCode string) (interface{}, bool) {
	if value, ok := tagDataMemory.CurrentTags.Load(tagCode); ok {
		tagState, ok := value.(tagDataMemory.TagState)
		if !ok {
			return nil, false
		}
		return tagState.Value, true
	}
	return nil, false
}

func GetOldTagValueByCode(tagCode string) (interface{}, bool) {
	if value, ok := tagDataMemory.OldTags.Load(tagCode); ok {
		tagState, ok := value.(tagDataMemory.TagState)
		if !ok {
			return nil, false
		}
		return tagState.Value, true
	}
	return nil, false
}

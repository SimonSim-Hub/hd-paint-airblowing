package monitoring

import (
	"fmt"
	"iotedge-master/pkg/common/config"
	"iotedge-master/pkg/logger"
	"sync"
)

type TagDataMemoryUpdateRequest struct {
	Tag         config.Tag
	ScaledValue interface{}
	Otime       string
}

var (
	TagDataMemoryUpdateQueue = make(chan TagDataMemoryUpdateRequest, 10000)
	CurrentTags              = make(map[string]TagState)
	OldTags                  = make(map[string]TagState)
	mu                       sync.Mutex
)

type TagState struct {
	config.Tag
	Value interface{}
}

// InitTagDataMemoryUpdateWorkers *****************************************************************
// ********** 기능    : 메모리 업데이트 워커를 초기화하고 실행합니다.
// ********** INPUT   : 없음
// ********** OUTPUT  : 없음
// ********** 비고    : 고루틴을 사용하여 병렬로 태그 데이터 메모리 업데이트 작업을 처리합니다.
// ************************************************************************************************
func InitTagDataMemoryUpdateWorkers(size int) {
	for i := 0; i < size; i++ {
		go TagDataMemoryUpdateWorkers()
	}
}

// TagDataMemoryUpdateWorkers *********************************************************************
// ********** 기능    : 메모리 내의 태그 데이터를 업데이트하는 작업을 수행합니다.
// ********** INPUT   : 없음
// ********** OUTPUT  : 없음
// ********** 비고    : TagDataMemoryUpdateQueue 채널에서 요청을 받아 처리합니다.
// ************************************************************************************************
func TagDataMemoryUpdateWorkers() {
	for request := range TagDataMemoryUpdateQueue {
		UpdateTagDataInMemory(request.Tag, request.ScaledValue)
	}
}

// UpdateTagDataInMemory **************************************************************************
// ********** 기능    : 단일 태그 데이터를 메모리에 업데이트합니다.
// ********** INPUT   : tag - 업데이트할 태그의 정보, newValue - 태그의 새로운 값
// ********** OUTPUT  : 없음
// ********** 비고    : 존재하는 태그의 경우, 현재 상태를 OldTags에 저장하고 새로운 값을 CurrentTags에 업데이트합니다.
// ************************************************************************************************
func UpdateTagDataInMemory(tag config.Tag, newValue interface{}) {
	mu.Lock()
	defer mu.Unlock()

	tagName := tag.Name
	log.Debugf("[pkg/workers/tagDataMemoryUpdateWorker.go] [UpdateTagDataInMemory] 메모리 업데이트 중: %s", tagName)

	// 현재 태그 상태 확인 및 업데이트
	if current, exists := CurrentTags[tagName]; exists {
		OldTags[tagName] = current
		logger.LogInfoWithThrottle(fmt.Sprintf("[pkg/workers/tagDataMemoryUpdateWorker.go] [UpdateTagDataInMemory] 이전 태그 상태 업데이트: %s", tagName)) // 반복 메시지 억제
	}
	CurrentTags[tagName] = TagState{Tag: tag, Value: newValue}
	log.Debugf("[pkg/workers/tagDataMemoryUpdateWorker.go] [UpdateTagDataInMemory] [%s] 태그 상태 메모리에 새롭게 업데이트 완료", tagName)
}

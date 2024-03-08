package monitoring

import (
	"iotedge-master/pkg/common/config"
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

type TagChangeListener func(tagName string, oldValue, newValue interface{})

var tagChangeListeners = make(map[string][]TagChangeListener)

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
// ********** 비고    :
//   - 태그의 값이 변경될 경우, 현재 상태를 OldTags에 저장하고 새로운 값을 CurrentTags에 업데이트합니다.
//   - 태그 값이 변경되었을 때만 OldTags가 업데이트되며, 모든 변경 사항은 CurrentTags에 반영됩니다.
//   - 태그 값의 변경 사항을 등록된 리스너들에게 알리기 위해 notifyTagChangeListeners 함수를 호출합니다.
//   - 태그가 CurrentTags에 존재하지 않는 경우, 새로운 태그로 추가됩니다.
//   - 함수는 태그의 고유 코드(tag.Code)를 사용하여 변경 사항을 리스너에게 알립니다.
//
// ***************************************************************************************************
func UpdateTagDataInMemory(tag config.Tag, newValue interface{}) {
	mu.Lock()
	defer mu.Unlock()

	tagName := tag.Name
	tagCode := tag.Code
	log.Debugf("[pkg/workers/tagDataMemoryUpdateWorker.go] [UpdateTagDataInMemory] 메모리 업데이트 중: %s", tagName)

	// 현재 태그 상태 확인 및 업데이트
	if current, exists := CurrentTags[tagName]; exists {
		// 새로운 값과 현재 값이 다를 경우에만 OldTags 업데이트
		if current.Value != newValue {

			// 이전 상태를 OldTags에 저장
			OldTags[tagName] = current
			log.Debugf("[pkg/workers/tagDataMemoryUpdateWorker.go] [UpdateTagDataInMemory] 이전 태그 상태 업데이트: %s, 이전 값: %v", tagName, current.Value)

			// 새로운 값으로 CurrentTags 업데이트
			CurrentTags[tagName] = TagState{Tag: tag, Value: newValue}
			log.Debugf("[pkg/workers/tagDataMemoryUpdateWorker.go] [UpdateTagDataInMemory] [%s] 태그 상태 메모리에 새롭게 업데이트 완료, 새 값: %v", tagName, newValue)

			// 여기서 변경 사항을 리스너에게 알립니다.
			notifyTagChangeListeners(tagCode, current.Value, newValue)
		}
	} else {
		// 태그가 CurrentTags에 존재하지 않는 경우, 새로운 태그로 추가
		CurrentTags[tagName] = TagState{Tag: tag, Value: newValue}
		log.Debugf("[pkg/workers/tagDataMemoryUpdateWorker.go] [UpdateTagDataInMemory] 새 태그 추가: %s, 값: %v", tagName, newValue)
	}
}

// RegisterTagChangeListener ***********************************************************************
// ********** 기능    : 특정 태그 코드에 대한 변경 리스너를 등록합니다.
// ********** INPUT   : tagCode - 리스너를 등록할 태그의 고유 코드, listener - 태그 값이 변경될 때 호출될 콜백 함수
// ********** OUTPUT  : 없음
// ********** 비고    : 등록된 리스너는 태그의 값이 변경될 때마다 호출되어, 태그 값 변경에 대한 사용자 정의 작업을 수행할 수 있습니다.
// ***************************************************************************************************
func RegisterTagChangeListener(tagCode string, listener TagChangeListener) {
	mu.Lock()
	defer mu.Unlock()
	tagChangeListeners[tagCode] = append(tagChangeListeners[tagCode], listener)
}

// notifyTagChangeListeners ************************************************************************
// ********** 기능    : 특정 태그 코드의 모든 리스너에게 태그 값 변경을 알립니다.
// ********** INPUT   : tagCode - 변경 알림을 보낼 태그의 고유 코드, oldValue - 변경 전 태그의 값, newValue - 변경 후 태그의 새로운 값
// ********** OUTPUT  : 없음
// ********** 비고    : 이 함수는 태그의 값이 실제로 변경될 때 내부적으로 호출되어, 해당 태그 코드에 등록된 모든 리스너에게 변경 사항을 전달합니다.
// ***************************************************************************************************
func notifyTagChangeListeners(tagCode string, oldValue, newValue interface{}) {
	if listeners, exists := tagChangeListeners[tagCode]; exists {
		for _, listener := range listeners {
			listener(tagCode, oldValue, newValue)
		}
	}
}

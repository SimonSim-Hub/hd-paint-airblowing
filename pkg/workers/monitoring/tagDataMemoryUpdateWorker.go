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
	CurrentTags              sync.Map // 변경됨
	OldTags                  sync.Map // 변경됨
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
	tagCode := tag.Code

	// CurrentTags에서 기존 태그 상태를 로드합니다.
	value, ok := CurrentTags.Load(tagCode)
	var oldValue interface{} // 이전 값을 저장할 변수

	needToUpdate := !ok // 존재하지 않으면 업데이트 필요

	// 존재하는 경우, 값 비교를 통해 업데이트 여부 결정
	if ok {
		current := value.(TagState) // Type assertion 필요
		oldValue = current.Value    // oldValue에 이전 값을 저장합니다.
		if current.Value != newValue {
			needToUpdate = true
		}
	}

	if needToUpdate {
		if ok {
			// 이전 값을 OldTags에 저장합니다.
			// oldValue가 아닌 value를 저장하는 것은 value가 TagState 전체를 포함하고 있기 때문입니다.
			OldTags.Store(tagCode, value)
		}
		// 새로운 값을 CurrentTags에 저장합니다.
		CurrentTags.Store(tagCode, TagState{Tag: tag, Value: newValue})

		// 변경 사항이 있을 경우 리스너에게 알림
		if ok {
			// oldValue는 태그가 존재할 때만 의미가 있으므로, ok가 true인 경우에만 notifyTagChangeListeners를 호출합니다.
			notifyTagChangeListeners(tagCode, oldValue, newValue)
		}
	}
}

// RegisterTagChangeListener ***********************************************************************
// ********** 기능    : 특정 태그 코드에 대한 변경 리스너를 등록합니다.
// ********** INPUT   : tagCode - 리스너를 등록할 태그의 고유 코드, listener - 태그 값이 변경될 때 호출될 콜백 함수
// ********** OUTPUT  : 없음
// ********** 비고    : 등록된 리스너는 태그의 값이 변경될 때마다 호출되어, 태그 값 변경에 대한 사용자 정의 작업을 수행할 수 있습니다.
// ***************************************************************************************************
func RegisterTagChangeListener(tagCode string, listener TagChangeListener) {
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

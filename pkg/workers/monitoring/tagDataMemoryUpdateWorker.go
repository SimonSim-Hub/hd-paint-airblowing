package monitoring

import (
	"iotedge-master/pkg/common/config"
	"iotedge-master/pkg/common/systemLog"
	"iotedge-master/pkg/communication/modbus"
)

type TagDataMemoryUpdateRequest struct {
	Tag         config.Tag
	ScaledValue interface{}
	Otime       string
}

var (
	TagDataMemoryUpdateQueue = make(chan TagDataMemoryUpdateRequest, 10000)
	// CurrentTags              sync.Map // 변경됨
	// OldTags                  sync.Map // 변경됨
)

// InitTagDataMemoryUpdateWorkers *****************************************************************
// ********** 기능    : 메모리 업데이트 워커를 초기화하고 실행합니다.
// ********** INPUT   : 없음
// ********** OUTPUT  : 없음
// ********** 비고    : 고루틴을 사용하여 병렬로 태그 데이터 메모리 업데이트 작업을 처리합니다.
// ************************************************************************************************
func InitTagDataMemoryUpdateWorkers(size int) {
	systemLog.Infof("[pkg/system/script/serverScript.go] [InitTagDataMemoryUpdateWorkers()] 메모리 업데이트 워커 초기화 시작, 워커 수: %d", size)
	for i := 0; i < size; i++ {
		go TagDataMemoryUpdateWorkers()
	}
	systemLog.Debugf("[pkg/system/script/serverScript.go] [InitTagDataMemoryUpdateWorkers()] 메모리 업데이트 워커 %d개가 성공적으로 시작되었습니다.", size)
}

// TagDataMemoryUpdateWorkers *********************************************************************
// ********** 기능    : 메모리 내의 태그 데이터를 업데이트하는 작업을 수행합니다.
// ********** INPUT   : 없음
// ********** OUTPUT  : 없음
// ********** 비고    : TagDataMemoryUpdateQueue 채널에서 요청을 받아 처리합니다.
// ************************************************************************************************
func TagDataMemoryUpdateWorkers() {
	systemLog.Debugf("[pkg/system/script/serverScript.go] [TagDataMemoryUpdateWorkers()] TagDataMemoryUpdateWorkers 워커 시작됨")
	for request := range TagDataMemoryUpdateQueue {
		systemLog.Debugf("[pkg/system/script/serverScript.go] [TagDataMemoryUpdateWorkers()] 태그 업데이트 요청 처리: %s", request.Tag.Code)
		updateTagDataInMemory(request.Tag, request.ScaledValue)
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
func updateTagDataInMemory(tag config.Tag, newValue interface{}) {
	modbus.UpdateTagDataInMemory(tag, newValue)
}

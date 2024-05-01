package script

import (
	"fmt"
	"iotedge-master/pkg/common/systemLog"
	"iotedge-master/pkg/communication/modbus"
)

// InitServerScript ********************************************************************************
// ********** 기능    : 서버 스크립트 초기화 및 simon_mqtt 연결 설정을 수행합니다.
// ********** INPUT   : 없음
// ********** OUTPUT  : 없음
// ********** 비고    : 태그 변경 리스너를 등록하고, simon_mqtt 클라이언트를 초기화 및 연결합니다.
// **************************************************************************************************
func InitServerScript() {
	modbus.RegisterTagChangeListener("T000011", func(tagName string, oldValue, newValue interface{}) {
		fmt.Printf("[pkg/system/script/serverScript.go] [SetupTagChangeListeners()] 리스너가 트리거됨. 태그 명: %s 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue) // 리스너 호출 확인 로그
		systemLog.Debugf("[pkg/system/script/script.go] [SetupTagChangeListeners()] 태그 %s가 변경되었습니다.\n", tagName)
	})
}

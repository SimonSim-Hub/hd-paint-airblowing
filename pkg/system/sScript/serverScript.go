package sScript

import (
	"fmt"
	"iotedge-master/pkg/common/sSystemLog"
	"iotedge-master/pkg/communication/sModbus"
)

// InitServerScript ********************************************************************************
// ********** 기능    : 서버 스크립트 초기화 및 sMqtt 연결 설정을 수행합니다.
// ********** INPUT   : 없음
// ********** OUTPUT  : 없음
// ********** 비고    : 태그 변경 리스너를 등록하고, sMqtt 클라이언트를 초기화 및 연결합니다.
// **************************************************************************************************
func InitServerScript() {
	sModbus.RegisterTagChangeListener("T000011", func(tagName string, oldValue, newValue interface{}) {
		fmt.Printf("[pkg/system/sScript/serverScript.go] [SetupTagChangeListeners()] 리스너가 트리거됨. 태그 명: %s 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue) // 리스너 호출 확인 로그
		sSystemLog.Debugf("[pkg/system/sScript/sScript.go] [SetupTagChangeListeners()] 태그 %s가 변경되었습니다.\n", tagName)
	})
}

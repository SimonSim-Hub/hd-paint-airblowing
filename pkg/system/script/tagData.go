package script

import (
	"iotedge-master/pkg/common/systemLog"
	"iotedge-master/pkg/workers/monitoring"
)

func SetupTagChangeListeners() {
	monitoring.RegisterTagChangeListener("T000066", func(tagName string, oldValue, newValue interface{}) {
		// fmt.Printf("[pkg/system/script/tagData.go] [SetupTagChangeListeners()] 리스너가 트리거됨. 태그 명: %s 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue) // 리스너 호출 확인 로그
		systemLog.Debugf("[pkg/system/script/script.go] [SetupTagChangeListeners()] 태그 %s가 변경되었습니다. 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue)
	})

	monitoring.RegisterTagChangeListener("T000002", func(tagName string, oldValue, newValue interface{}) {
		// fmt.Printf("[pkg/system/script/tagData.go] [SetupTagChangeListeners()] 리스너가 트리거됨. 태그 명: %s 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue) // 리스너 호출 확인 로그
		systemLog.Debugf("[pkg/system/script/script.go] [SetupTagChangeListeners()] 태그 %s가 변경되었습니다. 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue)
	})
}

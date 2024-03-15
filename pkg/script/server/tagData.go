package server

import (
	"fmt"
	"iotedge-master/pkg/common/systemLog"
	"iotedge-master/pkg/workers/monitoring"
)

func SetupTagChangeListeners() {
	monitoring.RegisterTagChangeListener("T000001", func(tagName string, oldValue, newValue interface{}) {
		fmt.Println("Listener triggered") // 리스너 호출 확인 로그
		systemLog.LogInfoWithThrottle("태그 %s가 변경되었습니다. 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue)
	})

	monitoring.RegisterTagChangeListener("T000002", func(tagName string, oldValue, newValue interface{}) {
		fmt.Println("Listener triggered") // 리스너 호출 확인 로그
		systemLog.LogInfoWithThrottle("태그 %s가 변경되었습니다. 이전 값: %v, 새로운 값: %v\n", tagName, oldValue, newValue)
	})
}

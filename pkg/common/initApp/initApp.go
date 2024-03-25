package initApp

import (
	"fmt"
	"iotedge-master/pkg/common/config"
	"iotedge-master/pkg/common/systemLog"
	"iotedge-master/pkg/communication/restAPI/configRestAPI"
	"iotedge-master/pkg/monitoring"
	"iotedge-master/pkg/system/dataLogger"
)

// Init ***************************************************************************************
// ********** 기능		: iotedge-master 프로그램 초기화
// ********** INPUT		: 없음
// ********** OUTPUT	: 없음
// ********** 비고		: 로깅, MAC 주소 조회, REST API 초기화, 설정 파일 로드 및 장치 모니터링
// ********************************************************************************************
func Init() {
	fmt.Println("[pkg/common/initApp/initApp.go] [Init()] iotedge-master 프로그램 초기화 시작")

	// 설정 파일 로드
	fmt.Println("[pkg/common/initApp/initApp.go] [Init()] 설정 파일 로드 시작")
	config.InitGlobalConfig("config/common/systemLog.json", "config/common/site.json", "config/monitoring/devices.json", "config/monitoring/networks.json", "config/monitoring/tags.json", "config/system/dataLogger/loggerMaster.json", "config/system/dataLogger/loggerList.json")
	fmt.Println("[pkg/common/initApp/initApp.go] [Init()] 설정 파일 로드 성공")

	// System Log 활성화 및 주기 검사 루틴 실행
	systemLog.InitSystemLog()

	// REST API 초기화 시작
	fmt.Println("[pkg/common/initApp/initApp.go] [Init()] REST API 초기화 시작")
	go configRestAPI.InitConfigRestAPI()

	// 데이터 로깅 초기화
	dataLogger.InitializeDataLogging()

	// 모니터링 초기화
	fmt.Println("[pkg/common/initApp/initApp.go] [Init()] 모니터링 초기화 시작")
	monitoring.InitMonitoring()
	fmt.Println("[pkg/common/initApp/initApp.go] [Init()] 모니터링 초기화 성공")

	select {}
}

package initApp

import (
	"iotedge-master/pkg/common/config"
	"iotedge-master/pkg/communication/restAPI/configRestAPI"
	"iotedge-master/pkg/logger"
	"iotedge-master/pkg/monitoring"
)

var log = logger.GetLogger()

// Init ***************************************************************************************
// ********** 기능		: iotedge-master 프로그램 초기화
// ********** INPUT		: 없음
// ********** OUTPUT	: 없음
// ********** 비고		: 로깅, MAC 주소 조회, REST API 초기화, 설정 파일 로드 및 장치 모니터링
// ********************************************************************************************
func Init() {
	log.Debug("[pkg/common/initApp/initApp.go] [Init()] iotedge-master 프로그램 초기화 시작")

	// REST API 초기화 시작
	log.Debug("[pkg/common/initApp/initApp.go] [Init()] REST API 초기화 시작")
	go configRestAPI.InitConfigRestAPI()

	// 설정 파일 로드
	log.Debug("[pkg/common/initApp/init.go] [Init()] 설정 파일 로드 시작")
	config.InitGlobalConfig("config/devices.json", "config/networks.json", "config/tags.json")
	log.Debug("[pkg/common/initApp/init.go] [Init()] 설정 파일 로드 성공")

	// 모니터링 초기화
	log.Debug("[pkg/common/initApp/initApp.go] [Init()] 모니터링 초기화 시작")
	monitoring.InitMonitoring()
	log.Debug("[pkg/common/initApp/initApp.go] [Init()] 모니터링 초기화 성공")

	select {}
}

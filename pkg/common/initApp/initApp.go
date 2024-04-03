package initApp

import (
	"fmt"
	"iotedge-master/pkg/common/config"
	"iotedge-master/pkg/common/systemLog"
	"iotedge-master/pkg/communication/restAPI/configRestAPI"
	"iotedge-master/pkg/communication/usbSerial"
	"iotedge-master/pkg/monitoring"
	"iotedge-master/pkg/system/dataLogger"
	"iotedge-master/pkg/system/script"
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
	config.InitGlobalConfig("config/common/systemLog.json", "config/common/site.json", "config/monitoring/devices.json", "config/monitoring/networks.json", "config/monitoring/tags.json", "config/system/dataLogger/loggerMaster.json", "config/system/dataLogger/loggerList.json", "config/communication/usbSerial/usbSerial.json")
	fmt.Println("[pkg/common/initApp/initApp.go] [Init()] 설정 파일 로드 성공")

	// System Log 활성화 및 주기 검사 루틴 실행
	fmt.Println("[pkg/common/initApp/initApp.go] [Init()] System Log 활성화 및 주기 검사 루틴 시작")
	systemLog.InitSystemLog()
	fmt.Println("[pkg/common/initApp/initApp.go] [Init()] System Log 활성화 및 주기 검사 루틴 성공")

	// REST API 초기화 시작
	fmt.Println("[pkg/common/initApp/initApp.go] [Init()] REST API 초기화 시작")
	go configRestAPI.InitConfigRestAPI()
	fmt.Println("[pkg/common/initApp/initApp.go] [Init()] REST API 초기화 성공")

	// 모니터링 초기화
	fmt.Println("[pkg/common/initApp/initApp.go] [Init()] 모니터링 초기화 시작")
	monitoring.InitMonitoring()
	fmt.Println("[pkg/common/initApp/initApp.go] [Init()] 모니터링 초기화 성공")

	// 데이터 로깅 초기화
	fmt.Println("[pkg/common/initApp/initApp.go] [Init()] 데이터 로깅 초기화 시작")
	dataLogger.InitializeDataLogging()
	fmt.Println("[pkg/common/initApp/initApp.go] [Init()] 데이터 로깅 초기화 시작")

	fmt.Println("[pkg/common/initApp/initApp.go] [Init()] 서버 스크립트 초기화 시작")
	script.InitServerScript()
	fmt.Println("[pkg/common/initApp/initApp.go] [Init()] 서버 스크립트 초기화 성공")

	fmt.Println("[pkg/common/initApp/initApp.go] [Init()] Usb Serial 초기화 시작")
	usbSerial.UsbSerialInit()
	fmt.Println("[pkg/common/initApp/initApp.go] [Init()] Usb Serial 초기화 성공")

	select {}
}

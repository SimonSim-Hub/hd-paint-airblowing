package initApp

import (
	"fmt"
	"iotedge-master/pkg/common/config"
	"iotedge-master/pkg/common/serverInterface"
	"iotedge-master/pkg/common/systemLog"
	"iotedge-master/pkg/communication/restAPI/configRestAPI"
	"iotedge-master/pkg/communication/usbSerial"
	"iotedge-master/pkg/monitoring"
	"iotedge-master/pkg/system/dataLogger"
	"iotedge-master/pkg/system/script"
	"sync"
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

	var wg sync.WaitGroup

	// 나머지 초기화 작업을 비동기적으로 시작하기 전에 WaitGroup에 1을 추가합니다.
	wg.Add(1)

	go func() {
		defer wg.Done() // 함수가 반환되기 직전에 WaitGroup에서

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

		fmt.Println("[pkg/common/initApp/initApp.go] [Init()] 사이트 정보 인터페이스 초기화 시작")
		serverInterface.ServerConfigurationInterface()
		fmt.Println("[pkg/common/initApp/initApp.go] [Init()] 사이트 정보 인터페이스 초기화 종료")

		fmt.Println("[pkg/common/initApp/initApp.go] [Init()] 서버 스크립트 초기화 시작")
		script.InitServerScript()
		fmt.Println("[pkg/common/initApp/initApp.go] [Init()] 서버 스크립트 초기화 성공")

		fmt.Println("[pkg/common/initApp/initApp.go] [Init()] Usb Serial 초기화 시작")
		usbSerial.UsbSerialInit()
		fmt.Println("[pkg/common/initApp/initApp.go] [Init()] Usb Serial 초기화 성공")

	}()

	// WaitGroup의 카운터가 0이 될 때까지 기다립니다. 즉, 위의 모든 초기화 작업이 완료될 때까지 대기합니다.
	wg.Wait()

	select {}
}

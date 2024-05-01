package initApp

import (
	"iotedge-master/pkg/common/serverInterface"
	"iotedge-master/pkg/common/systemLog"
	"iotedge-master/pkg/communication/restAPI/configRestAPI"
)

// Init ***************************************************************************************
// ********** 기능		: iotedge-master 프로그램 초기화
// ********** INPUT		: 없음
// ********** OUTPUT	: 없음
// ********** 비고		: 로깅, MAC 주소 조회, REST API 초기화, 설정 파일 로드 및 장치 모니터링
// ********************************************************************************************
func Init() {
	// 서버 설정 MQTT 전송
	go serverInterface.ServerConfigurationInterface()

	// REST API 초기화 시작
	systemLog.Infof("REST API 초기화 시작")
	go configRestAPI.InitConfigRestAPI()
	systemLog.Infof("REST API 초기화 성공")
	/*
		// 모니터링 초기화
		systemLog.Infof("모니터링 초기화 시작")
		monitoring.InitMonitoring()
		systemLog.Infof("모니터링 초기화 성공")

		// 데이터 로깅 초기화
		systemLog.Infof("데이터 로깅 초기화 시작")
		dataLogger.InitializeDataLogging()
		systemLog.Infof("데이터 로깅 초기화 시작")

		systemLog.Infof("서버 스크립트 초기화 시작")
		script.InitServerScript()
		systemLog.Infof("서버 스크립트 초기화 성공")

		systemLog.Infof("Usb Serial 초기화 시작")
		usbSerial.UsbSerialInit()
		systemLog.Infof("Usb Serial 초기화 성공")
	*/
	select {}
}

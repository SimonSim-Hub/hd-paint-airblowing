package sInitApp

import (
	"iotedge-master/pkg/common/sServerInterface"
	"iotedge-master/pkg/data/sReadTagData"
)

// Init iotedge-master 프로그램 초기화
func Init() {
	// MQTT 서버 설정 시작
	go sServerInterface.InitMQTT()

	// REST API 서버 설정 시작
	go sServerInterface.InitRESTAPI()

	// 모니터링 초기화
	go sReadTagData.InitReadTagData()

	/*

		// 데이터 로깅 초기화
		sSystemLog.Infof("데이터 로깅 초기화 시작")
		sDataLogger.InitializeDataLogging()
		sSystemLog.Infof("데이터 로깅 초기화 시작")

		sSystemLog.Infof("서버 스크립트 초기화 시작")
		sScript.InitServerScript()
		sSystemLog.Infof("서버 스크립트 초기화 성공")

		sSystemLog.Infof("Usb Serial 초기화 시작")
		sUsbSerial.UsbSerialInit()
		sSystemLog.Infof("Usb Serial 초기화 성공")
	*/
	select {}
}

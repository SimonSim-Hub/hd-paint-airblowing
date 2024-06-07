package sInitApp

import (
	"iotedge-master/pkg/common/sServerInterface"
	"iotedge-master/pkg/data/sReadTagData"
	"iotedge-master/pkg/system/sDataLogger"
	"iotedge-master/pkg/system/sScript"
)

// Init iotedge-master 프로그램 초기화
func Init() {
	// MQTT 서비스 설정 설정 초기화
	go sServerInterface.InitMQTT()

	// REST API 서비스 설정 초기화
	go sServerInterface.InitRESTAPI()

	// 태그 데이터 읽기 초기화
	go sReadTagData.InitReadTagData()

	// 서버 스크립트 초기화
	go sScript.InitServerScript()

	// 데이터 로깅 초기화
	go sDataLogger.InitDataLogging()

	/*
		sSystemLog.Infof("Usb Serial 초기화 시작")
		sUsbSerial.UsbSerialInit()
		sSystemLog.Infof("Usb Serial 초기화 성공")
	*/
	select {}
}

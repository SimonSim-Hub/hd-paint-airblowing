package main

import (
	"iotedge-master/pkg/common/config"
	"iotedge-master/pkg/common/initApp"
	"iotedge-master/pkg/common/systemLog"
)

func main() {
	systemLog.InitSystemLog()
	systemLog.Infof("iotedge-master 프로그램 초기화 시작")

	// 설정 파일 로드
	systemLog.Infof("설정 파일 로드 시작")
	config.InitGlobalConfig("config/common/site.json", "config/monitoring/devices.json", "config/monitoring/networks.json", "config/monitoring/tags.json", "config/system/dataLogger/loggerMaster.json", "config/system/dataLogger/loggerList.json", "config/communication/usbSerial/usbSerial.json")
	systemLog.Infof("설정 파일 로드 성공")

	initApp.Init()
}

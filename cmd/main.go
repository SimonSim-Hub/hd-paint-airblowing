package main

import (
	"iotedge-master/pkg/common/sConfig"
	"iotedge-master/pkg/common/sInitApp"
	"iotedge-master/pkg/common/sSystemLog"
)

func main() {
	sSystemLog.InitSystemLog()
	sSystemLog.Infof("iotedge-master 프로그램 초기화 시작")

	// 설정 파일 로드
	sSystemLog.Infof("설정 파일 로드 시작")
	sConfig.InitGlobalConfig("config/common/site.json", "config/communication/common/devices.json", "config/communication/common/networks.json", "config/communication/common/tags.json", "config/system/dataLogger/loggerMaster.json", "config/system/dataLogger/loggerList.json", "config/communication/usbSerial/usbSerial.json")
	sSystemLog.Infof("설정 파일 로드 성공")

	sInitApp.Init()
}

package sUsbSerial

import (
	"bufio"
	"fmt"
	"iotedge-master/pkg/common/sSystemLog"
	"iotedge-master/pkg/communication/sModbus"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"github.com/karalabe/hid" // 수정된 임포트
	"go.bug.st/serial"
	"iotedge-master/pkg/common/sConfig"
)

var configMutex sync.RWMutex

// BarcodeData 바코드 데이터를 저장하는 구조체입니다.
type BarcodeData struct {
	T000002 string
	T000003 string
	T000004 string
	T000005 string
	T000006 string
	T000013 string
}

// UsbSerialInit initializes connections based on the configuration.
func UsbSerialInit() {
	configMutex.RLock()
	defer configMutex.RUnlock()

	for _, cfg := range sConfig.GlobalConfig.UsbSerialConfigs {
		if cfg.UseYN {
			switch cfg.Type {
			case "COM":
				initCOMPort(cfg)
			case "HID":
				vendorID, productID := parseIDsFromPort(cfg.Port)
				sSystemLog.Infof("[pkg/communication/sUsbSerial/sUsbSerial.go] [UsbSerialInit()] HID ID 가져오기 성공 %s: %s", vendorID, productID)
				initHIDDevice(cfg, vendorID, productID)
			default:
				sSystemLog.Errorf("[pkg/communication/sUsbSerial/sUsbSerial.go] [UsbSerialInit()] 알 수 없는 인터페이스 유형 %s: %s", cfg.Name, cfg.Type)
			}
		}
	}
}

func initCOMPort(cfg sConfig.UsbSerialConfig) {
	mode := &serial.Mode{
		/*BaudRate: cfg.BaudRate,
		  Parity:   serial.Parity(cfg.Parity),
		  DataBits: cfg.DataBits,
		  StopBits: serial.StopBits(cfg.StopBits),*/
		BaudRate: 9600,
		Parity:   serial.NoParity,
		DataBits: 8,
		StopBits: serial.OneStopBit,
	}

	port, err := serial.Open(cfg.Port, mode)
	if err != nil {
		sSystemLog.Errorf("[pkg/communication/sUsbSerial/sUsbSerial.go] [initCOMPort()] 포트를 여는 동안 오류가 발생했습니다. %s: %v", cfg.Port, err)
		return
	}

	sSystemLog.Infof("[pkg/communication/sUsbSerial/sUsbSerial.go] [initCOMPort()] 성공적으로 연결되었습니다. %s (%s) via COM", cfg.Name, cfg.Port)

	go func() {
		defer port.Close() // 고루틴 내에서 포트 닫기 처리

		reader := bufio.NewReader(port)
		for {
			line, err := reader.ReadString('\n') // 줄 단위로 데이터 읽기
			if err != nil {
				sSystemLog.Errorf("[pkg/communication/sUsbSerial/sUsbSerial.go] [initCOMPort()] 포트에서 데이터를 읽지 못했습니다.: %v", err)
				break // 오류 발생 시 루프 종료
			}

			// 읽은 데이터를 출력
			sSystemLog.Infof("[pkg/communication/sUsbSerial/sUsbSerial.go] [initCOMPort()] 데이터 읽기 완료: %s", line)

			// 바코드 데이터 파싱
			line = strings.TrimSpace(line) // 앞뒤 공백 및 제어 문자를 제거합니다.
			parts := strings.Split(line, "#")
			if len(parts) >= 6 {
				// Product는 0번째 위치에 있으며 데이터에서 마지막 문자열인 \r\n을 제거합니다.
				product := strings.TrimSuffix(parts[0], "\r\n")
				barcodeData := BarcodeData{
					T000002: product,  // Product
					T000003: parts[1], // Order
					T000004: parts[2], // BatchNo
					T000005: parts[3], // Quantity
					T000006: parts[4], // Vessel
					T000013: parts[5], // Master
				}
				fmt.Println(barcodeData)

				val := reflect.ValueOf(barcodeData)
				typeOfS := val.Type()

				for i := 0; i < val.NumField(); i++ {
					field := val.Field(i)
					fieldValueStr := fmt.Sprintf("%v", field.Interface())

					err := sModbus.WriteModbusStringValue(typeOfS.Field(i).Name, fieldValueStr)
					if err != nil {
						sSystemLog.Errorf("[pkg/communication/sUsbSerial/sUsbSerial.go] [initCOMPort()] Modbus 값을 쓰는 중 오류가 발생했습니다.: %v", err)
					} else {
						sSystemLog.Infof("[pkg/communication/sUsbSerial/sUsbSerial.go] [initCOMPort()] 쓰기 작업이 성공했습니다.")
					}

					sSystemLog.Infof("[pkg/communication/sUsbSerial/sUsbSerial.go] [initCOMPort()] 바코드 데이터: %s: %v", typeOfS.Field(i).Name, fieldValueStr)
				}
			} else {
				sSystemLog.Errorf("[pkg/communication/sUsbSerial/sUsbSerial.go] [initCOMPort()] 올바르지 않은 데이터 형식입니다.: %s", line)
			}
		}
	}()
}

func initHIDDevice(cfg sConfig.UsbSerialConfig, vendorID uint16, productID uint16) {
	devices := hid.Enumerate(vendorID, productID)
	if len(devices) == 0 {
		sSystemLog.Errorf("[pkg/communication/sUsbSerial/sUsbSerial.go] [initHIDDevice()] No HID devices found with VendorID: %v, ProductID: %v\n", vendorID, productID)
		return
	}

	for _, deviceInfo := range devices {
		device, err := deviceInfo.Open()
		if err != nil {
			sSystemLog.Errorf("[pkg/communication/sUsbSerial/sUsbSerial.go] [initHIDDevice()] Failed to open device: %v", err)
			continue
		}
		defer device.Close()

		sSystemLog.Infof("[pkg/communication/sUsbSerial/sUsbSerial.go] [initHIDDevice()] Successfully connected to HID device: %s", cfg.Name)

		// 데이터 읽기 루프 시작
		go func() {
			for {
				data := make([]byte, 100) // 데이터 패킷 크기에 맞게 조절 필요
				n, err := device.Read(data)
				if err != nil {
					sSystemLog.Errorf("[pkg/communication/sUsbSerial/sUsbSerial.go] [initHIDDevice()] 데이터 읽기 실패: %v", err)
					return // 오류 발생 시 루프 종료
				}
				// 읽은 데이터를 출력
				sSystemLog.Infof("[pkg/communication/sUsbSerial/sUsbSerial.go] [initHIDDevice()] 데이터 읽기 성공: %x", data[:n])

				/*// 예제 실행
				err := WriteModbusValue("T000002", "ExampleValue")
				if err != nil {
					log.Fatalf("Error writing sModbus value: %v", err)
				}*/
			}
		}()
	}
}

// parseIDsFromPort extracts VendorId and ProductId from the port string.
func parseIDsFromPort(port string) (uint16, uint16) {
	parts := strings.Split(port, "&")
	vendorPart := strings.TrimPrefix(parts[0], "USB\\VID_")
	productPart := strings.TrimPrefix(parts[1], "PID_")

	vendorID, _ := strconv.ParseUint(vendorPart, 16, 16)
	productID, _ := strconv.ParseUint(productPart, 16, 16)

	return uint16(vendorID), uint16(productID)
}

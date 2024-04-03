package usbSerial

import (
	"bufio"
	"iotedge-master/pkg/common/systemLog"
	"strconv"
	"strings"
	"sync"

	"github.com/karalabe/hid" // 수정된 임포트
	"go.bug.st/serial"
	"iotedge-master/pkg/common/config"
)

var configMutex sync.RWMutex

// BarcodeData 바코드 데이터를 저장하는 구조체입니다.
type BarcodeData struct {
	Product  string
	Order    string
	Bath     string
	Quantity string
	Vessel   string
	Master   string
}

// UsbSerialInit initializes connections based on the configuration.
func UsbSerialInit() {
	configMutex.RLock()
	defer configMutex.RUnlock()

	for _, cfg := range config.GlobalConfig.UsbSerialConfigs {
		if cfg.UseYN {
			switch cfg.Type {
			case "COM":
				initCOMPort(cfg)
			case "HID":
				vendorID, productID := parseIDsFromPort(cfg.Port)
				systemLog.Infof("[pkg/communication/usbSerial/usbSerial.go] [UsbSerialInit()] HID ID 가져오기 성공 %s: %s\n", vendorID, productID)
				initHIDDevice(cfg, vendorID, productID)
			default:
				systemLog.Errorf("[pkg/communication/usbSerial/usbSerial.go] [UsbSerialInit()] 알 수 없는 인터페이스 유형 %s: %s\n", cfg.Name, cfg.Type)
			}
		}
	}
}

func initCOMPort(cfg config.UsbSerialConfig) {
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
		systemLog.Errorf("[pkg/communication/usbSerial/usbSerial.go] [initCOMPort()] 포트를 여는 동안 오류가 발생했습니다. %s: %v\n", cfg.Port, err)
		return
	}

	systemLog.Infof("[pkg/communication/usbSerial/usbSerial.go] [initCOMPort()] 성공적으로 연결되었습니다. %s (%s) via COM\n", cfg.Name, cfg.Port)

	go func() {
		defer port.Close() // 고루틴 내에서 포트 닫기 처리

		reader := bufio.NewReader(port)
		for {
			line, err := reader.ReadString('\n') // 줄 단위로 데이터 읽기
			if err != nil {
				systemLog.Errorf("[pkg/communication/usbSerial/usbSerial.go] [initCOMPort()] 포트에서 데이터를 읽지 못했습니다.: %v\n", err)
				break // 오류 발생 시 루프 종료
			}

			// 읽은 데이터를 출력
			systemLog.Infof("[pkg/communication/usbSerial/usbSerial.go] [initCOMPort()] 데이터 읽기 완료: %s", line)

			// 바코드 데이터 파싱
			line = strings.TrimSpace(line) // 앞뒤 공백 및 제어 문자를 제거합니다.
			parts := strings.Split(line, "#")
			if len(parts) >= 6 {
				// Product는 0번째 위치에 있으며 데이터에서 마지막 문자열인 \r\n을 제거합니다.
				product := strings.TrimSuffix(parts[0], "\r\n")
				barcodeData := BarcodeData{
					Product:  product,
					Order:    parts[1],
					Bath:     parts[2],
					Quantity: parts[3],
					Vessel:   parts[4],
					Master:   parts[5], // 마지막 두 필드를 결합하여 Vessel로 저장
				}
				// 출력
				systemLog.Infof("[pkg/communication/usbSerial/usbSerial.go] [initCOMPort()] 바코드 데이터: %+v", barcodeData)
			} else {
				systemLog.Errorf("[pkg/communication/usbSerial/usbSerial.go] [initCOMPort()] 올바르지 않은 데이터 형식입니다.: %s\n", line)
			}

			// 필요한 경우 여기서 추가적인 데이터 처리 로직을 구현할 수 있습니다.
		}
	}()
}

func initHIDDevice(cfg config.UsbSerialConfig, vendorID uint16, productID uint16) {
	devices := hid.Enumerate(vendorID, productID)
	if len(devices) == 0 {
		systemLog.Errorf("[pkg/communication/usbSerial/usbSerial.go] [initHIDDevice()] No HID devices found with VendorID: %v, ProductID: %v\n", vendorID, productID)
		return
	}

	for _, deviceInfo := range devices {
		device, err := deviceInfo.Open()
		if err != nil {
			systemLog.Errorf("[pkg/communication/usbSerial/usbSerial.go] [initHIDDevice()] Failed to open device: %v\n", err)
			continue
		}
		defer device.Close()

		systemLog.Infof("[pkg/communication/usbSerial/usbSerial.go] [initHIDDevice()] Successfully connected to HID device: %s\n", cfg.Name)

		// 데이터 읽기 루프 시작
		go func() {
			for {
				data := make([]byte, 100) // 데이터 패킷 크기에 맞게 조절 필요
				n, err := device.Read(data)
				if err != nil {
					systemLog.Errorf("[pkg/communication/usbSerial/usbSerial.go] [initHIDDevice()] 데이터 읽기 실패: %v\n", err)
					return // 오류 발생 시 루프 종료
				}
				// 읽은 데이터를 출력
				systemLog.Infof("[pkg/communication/usbSerial/usbSerial.go] [initHIDDevice()] 데이터 읽기 성공: %x\n", data[:n])

				// 바코드 데이터 처리 로직 추가 위치
				// 예: 바코드를 식별하고, 해석하는 추가 코드가 여기에 포함될 수 있습니다.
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

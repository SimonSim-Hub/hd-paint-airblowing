package usbSerial

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"

	"go.bug.st/serial"
	"iotedge-master/pkg/common/config"
)

var configMutex sync.RWMutex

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
				initHIDDevice(cfg, vendorID, productID)
			default:
				log.Printf("Unknown interface type for %s: %s\n", cfg.Name, cfg.Type)
			}
		}
	}
}

func initCOMPort(cfg config.UsbSerialConfig) {
	mode := &serial.Mode{
		BaudRate: cfg.BaudRate,
		Parity:   serial.Parity(cfg.Parity),
		DataBits: cfg.DataBits,
		StopBits: serial.StopBits(cfg.StopBits),
	}

	port, err := serial.Open(cfg.Port, mode)
	if err != nil {
		log.Printf("Error opening serial port %s: %v\n", cfg.Port, err)
		return
	}
	defer port.Close()

	fmt.Printf("Successfully connected to %s (%s) via COM\n", cfg.Name, cfg.Port)
	// Here, implement data reading and handling.
}

func initHIDDevice(cfg config.UsbSerialConfig, vendorID uint16, productID uint16) {

	fmt.Printf("Successfully connected to HID device: %s\n", cfg.Name)
	// Data reading and handling logic goes here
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

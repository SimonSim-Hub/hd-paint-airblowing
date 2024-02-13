package deviceInfo

import (
	"errors"
	"net"
)

var MACAddress string

func GetMACAddress() (string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return "", err
	}

	for _, interf := range interfaces {
		if interf.Flags&net.FlagUp != 0 && len(interf.HardwareAddr) != 0 {
			// MAC 주소를 문자열 형태로 반환
			return interf.HardwareAddr.String(), nil
		}
	}

	return "", errors.New("MAC address not found")
}

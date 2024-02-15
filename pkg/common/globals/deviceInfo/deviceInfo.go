package deviceInfo

import (
	"errors"
	"net"
)

var MACAddress string

// GetMACAddress ******************************************************************************
// ********** 기능		: 시스템에서 활성 네트워크 인터페이스의 MAC 주소 검색
// ********** INPUT		: 없음
// ********** OUTPUT	: string, error - 첫 번째로 발견된 활성 네트워크 인터페이스의 MAC 주소와 오류
// ********** 비고		: 활성 상태의 네트워크 인터페이스가 없거나 MAC 주소를 찾을 수 없는 경우 오류 반환
// ********************************************************************************************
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

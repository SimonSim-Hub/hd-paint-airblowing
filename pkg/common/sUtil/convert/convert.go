package convert

import (
	"fmt"
	"strconv"
	"strings"
)

// IntToByte 정수 값을 바이트로 변환
func IntToByte(value int) byte {
	return byte(value)
}

// InterfaceToFloat interface 값을 float64로 변환하는 함수
func InterfaceToFloat(val interface{}) float64 {
	switch v := val.(type) {
	case string:
		result, _ := strconv.ParseFloat(v, 64)
		return result
	case float64:
		return v
	case int:
		return float64(v)
	default:
		return 0
	}
}

// StringToFloat 문자열 값을 float64로 변환하는 함수
func StringToFloat(val string) float64 {
	result, _ := strconv.ParseFloat(val, 64)
	return result
}

// StringToAsciiWord *******************************************************************************
// ********** 기능		: 스트링 값을 워드단위 바이트로 변환
// ********** INPUT		: value string - 변환할 정수 값
// ********** OUTPUT	: byte - 변환된 바이트 값
// ********** 비고		:
// ********************************************************************************************
func StringToAsciiWord(value string, length int16) ([]byte, error) {
	// 입력된 문자열을 바이트 슬라이스로 변환
	byteValue := []byte(value)

	// 문자열 길이가 홀수인 경우, 널 문자('\0')를 추가
	if len(byteValue)%2 != 0 {
		byteValue = append(byteValue, 0x00)
	}

	// 필요한 경우 공백 문자(' ')로 채워서 length에 맞춤
	for len(byteValue) < int(length) {
		byteValue = append(byteValue, ' ')
	}

	// 결과 바이트 슬라이스가 지정된 length보다 크면 에러 반환
	if len(byteValue) > int(length) {
		return nil, fmt.Errorf("변환된 바이트 길이가 지정된 길이를 초과합니다: %d > %d", len(byteValue), length)
	}

	return byteValue, nil

}

// CleanString ********************************************************************************
// ********** 기능     : 입력된 문자열에서 공백, 널 문자, START OF TEXT 문자, 백슬래시를 제거합니다.
// ********** INPUT   : input string - 처리할 원본 문자열
// ********** OUTPUT  : string - 처리된 문자열
// ********** 비고     : 이 함수는 특정 문자를 제거하여 클린한 문자열을 반환합니다. 실제 사용 시
//   - 이스케이프 문자 처리에 유의해야 합니다. 문자열 처리 요구에 따라
//   - 제거 대상 문자를 추가하거나 제외할 수 있습니다.
//
// ********************************************************************************************
func CleanString(input string) string {
	// 공백 제거
	cleaned := strings.TrimSpace(input)
	// 널 문자 제거
	cleaned = strings.ReplaceAll(cleaned, "\u0000", "")
	// START OF TEXT 문자 제거
	cleaned = strings.ReplaceAll(cleaned, "\u0002", "")
	// 백슬래시 제거 (실제 사용 시 이스케이프 문자 처리에 유의)
	cleaned = strings.ReplaceAll(cleaned, "\\", "")
	return cleaned
}

func CleanInterface(input interface{}) string {
	// 입력값을 string으로 강제 변환
	str := fmt.Sprintf("%v", input)

	// 문자열 정제 로직
	cleaned := strings.TrimSpace(str)
	cleaned = strings.ReplaceAll(cleaned, "\u0000", "")
	cleaned = strings.ReplaceAll(cleaned, "\u0002", "")
	cleaned = strings.ReplaceAll(cleaned, "\\", "")
	return cleaned
}

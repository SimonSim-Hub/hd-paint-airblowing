package convert

import "fmt"

// IntToByte **********************************************************************************
// ********** 기능		: 정수 값을 바이트로 변환
// ********** INPUT		: value int - 변환할 정수 값
// ********** OUTPUT	: byte - 변환된 바이트 값
// ********** 비고		: 정수 값을 바이트로 캐스팅하여 반환. 데이터 손실의 위험이 있음에 유의
// ********************************************************************************************
func IntToByte(value int) byte {
	return byte(value)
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

	return byteValue, nil
}

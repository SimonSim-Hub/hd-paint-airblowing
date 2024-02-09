package convert

// IntToByte 함수는 int 값을 byte로 변환합니다.
// 이 함수는 int 값을 byte 범위(0-255) 내로 제한하는 데 사용됩니다.
// int 값이 byte 범위를 초과하는 경우, 변환 과정에서 데이터 손실이 발생할 수 있습니다.
func IntToByte(value int) byte {
	return byte(value)
}

package common

import (
	"encoding/binary"
	"fmt"
	"math"
)

// ConvertBytesToTagType *********************************************************************
// ********** 기능    : 바이트 배열을 특정 데이터 타입으로 변환합니다.
// ********** INPUT   : bytes - 변환할 바이트 배열, dataType - 변환할 데이터 타입
// ********** OUTPUT  : interface{} - 변환된 값, error - 변환 중 발생한 오류
// ********** 비고    : 지원하는 데이터 타입 - bool, int8, uint8, int16, uint16, int32, uint32, float, double
// ***************************************************************************************
func ConvertBytesToTagType(bytes []byte, dataType string) (interface{}, error) {
	switch dataType {
	case "bool":
		if len(bytes) < 1 {
			return false, fmt.Errorf("[pkg/communication/common/common.go] [ConvertBytesToBool()] 잘못된 바이트 길이")
		}

		value := int16(binary.BigEndian.Uint16(bytes))

		byteValue := false

		if value == 1 {
			byteValue = true
		}
		return byteValue, nil
	case "int8":
		return int8(bytes[0]), nil
	case "uint8":
		return bytes[0], nil
	case "int16":
		if len(bytes) < 2 {
			return 0, fmt.Errorf("[pkg/communication/common/common.go] [ConvertBytesToTagType()] 잘못된 바이트 길이 %s", dataType)
		}
		val := int16(binary.BigEndian.Uint16(bytes))
		return val, nil
	case "uint16":
		if len(bytes) < 2 {
			return 0, fmt.Errorf("[pkg/communication/common/common.go] [ConvertBytesToTagType()] 잘못된 바이트 길이 %s", dataType)
		}
		val := binary.BigEndian.Uint16(bytes)
		return val, nil
	case "int32":
		if len(bytes) < 4 {
			return 0, fmt.Errorf("[pkg/communication/common/common.go] [ConvertBytesToTagType()] 잘못된 바이트 길이 %s", dataType)
		}
		val := int32(binary.BigEndian.Uint32(bytes))
		return val, nil
	case "uint32":
		if len(bytes) < 4 {
			return 0, fmt.Errorf("[pkg/communication/common/common.go] [ConvertBytesToTagType()] 잘못된 바이트 길이 %s", dataType)
		}
		val := binary.BigEndian.Uint32(bytes)
		return val, nil
	case "float":
		if len(bytes) < 4 {
			return 0, fmt.Errorf("[pkg/communication/common/common.go] [ConvertBytesToTagType()] 잘못된 바이트 길이 %s", dataType)
		}
		val := math.Float32frombits(binary.BigEndian.Uint32(bytes))
		return val, nil
	case "double":
		if len(bytes) < 8 {
			return 0, fmt.Errorf("[pkg/communication/common/common.go] [ConvertBytesToTagType()] 잘못된 바이트 길이 %s", dataType)
		}
		val := math.Float64frombits(binary.BigEndian.Uint64(bytes))
		return val, nil
	default:
		return 0, fmt.Errorf("[pkg/communication/common/common.go] [ConvertBytesToTagType()] 지원되지 않는 데이터 유형: %s", dataType)
	}
}

// GetRegisterLength *********************************************************************
// ********** 기능    : 주어진 태그 타입에 따른 레지스터 길이를 반환합니다.
// ********** INPUT   : tagType - 태그의 데이터 타입
// ********** OUTPUT  : int - 필요한 레지스터의 개수
// ********** 비고    : 타입에 따라 1개 또는 2개의 레지스터가 필요할 수 있습니다.
// ***************************************************************************************
func GetRegisterLength(tagType string) int {
	readLength := 0

	switch tagType {
	case "INT8", "UINT8", "INT16", "UINT16", "BOOL", "int8", "uint8", "int16", "uint16", "bool":
		readLength = 1
	case "INT32", "UINT32", "FLOAT", "DOUBLE", "int32", "uint32", "float", "double":
		readLength = 2
	}

	return readLength
}

// ApplyScaling *********************************************************************
// ********** 기능    : 주어진 값에 스케일링과 오프셋을 적용합니다.
// ********** INPUT   : value - 원본 값, scale - 스케일링 값, offset - 오프셋 값
// ********** OUTPUT  : float64 - 스케일링과 오프셋이 적용된 값
// ********** 비고    : 입력된 데이터 타입에 따라 적절한 변환을 수행합니다.
// ***************************************************************************************
func ApplyScaling(value interface{}, scale float64, offset float64) float64 {
	switch v := value.(type) {
	case float32:
		return float64((v * float32(scale)) + float32(offset))
	case float64:
		return (v * scale) + offset
	case int8:
		return float64(v)*scale + offset
	case uint8:
		return float64(v)*scale + offset
	case int16:
		return float64(v)*scale + offset
	case uint16:
		return float64(v)*scale + offset
	case int32:
		return float64(v)*scale + offset
	case uint32:
		return float64(v)*scale + offset
	default:
		return 0
	}
}

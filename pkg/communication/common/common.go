package common

import (
	"encoding/binary"
	"fmt"
	"math"
)

// ConvertBytesToTagType 함수는 바이트 배열과 태그 타입을 입력받아 적절한 타입으로 변환 후 interface{}로 리턴합니다.
func ConvertBytesToTagType(bytes []byte, dataType string) (interface{}, error) {
	switch dataType {
	case "bool":
		return bytes[0] != 0, nil
	case "int8":
		return int8(bytes[0]), nil
	case "uint8":
		return bytes[0], nil
	case "int16":
		if len(bytes) < 2 {
			return 0, fmt.Errorf("invalid bytes length for %s", dataType)
		}
		val := int16(binary.BigEndian.Uint16(bytes))
		return val, nil
	case "uint16":
		if len(bytes) < 2 {
			return 0, fmt.Errorf("invalid bytes length for %s", dataType)
		}
		val := binary.BigEndian.Uint16(bytes)
		return val, nil
	case "int32":
		if len(bytes) < 4 {
			return 0, fmt.Errorf("invalid bytes length for %s", dataType)
		}
		val := int32(binary.BigEndian.Uint32(bytes))
		return val, nil
	case "uint32":
		if len(bytes) < 4 {
			return 0, fmt.Errorf("invalid bytes length for %s", dataType)
		}
		val := binary.BigEndian.Uint32(bytes)
		return val, nil
	case "float":
		if len(bytes) < 4 {
			return 0, fmt.Errorf("invalid bytes length for %s", dataType)
		}
		val := math.Float32frombits(binary.BigEndian.Uint32(bytes))
		return val, nil
	case "double":
		if len(bytes) < 8 {
			return 0, fmt.Errorf("invalid bytes length for %s", dataType)
		}
		val := math.Float64frombits(binary.BigEndian.Uint64(bytes))
		return val, nil
	default:
		return 0, fmt.Errorf("unsupported data type: %s", dataType)
	}
}

func GetRegisterLength(tagType string) int {
	readLength := 0

	switch tagType {
	case "INT8", "UINT8", "INT16", "UINT16", "int8", "uint8", "int16", "uint16":
		readLength = 1
	case "INT32", "UINT32", "FLOAT", "DOUBLE", "int32", "uint32", "float", "double":
		readLength = 2
	}

	return readLength
}

// ApplyScaling 함수는 주어진 값에 스케일과 오프셋을 적용합니다.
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

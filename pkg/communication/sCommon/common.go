package sCommon

import (
	"encoding/binary"
	"fmt"
	"iotedge-master/pkg/common/sConfig"
	"math"
	"strings"
	"sync"
)

var CurrentTagDataMap sync.Map

type TagData struct {
	TagInfo sConfig.Tag
	Value   interface{}
}

// GetRegisterLength 주어진 태그 타입에 따른 레지스터 길이를 반환합니다.
func GetRegisterLength(tag sConfig.Tag) int {
	tagType := strings.ToLower(tag.Type) // 입력 데이터 타입을 소문자로 변환
	readLength := 0

	switch tagType {
	case "bool", "int8", "uint8":
		readLength = 1 // 이러한 유형들은 보통 1바이트(8비트)를 사용합니다.
	case "int16", "uint16":
		readLength = 2 // 16비트 유형들은 2바이트를 사용합니다.
	case "int32", "uint32", "float":
		readLength = 4 // 32비트 유형들은 4바이트를 사용합니다.
	case "double":
		readLength = 8 // double 유형은 8바이트를 사용합니다.
	case "string":
		readLength = int(tag.Length) / 2 // 스트링의 경우, 태그에서 정의된 길이를 그대로 사용합니다.
	}

	return readLength
}

// GetMCProtocolRegisterLength 주어진 태그 타입에 따른 MC Protocol에서의 레지스터 길이를 반환합니다.
func GetMCProtocolRegisterLength(tag sConfig.Tag) int {
	tagType := strings.ToLower(tag.Type) // 입력 데이터 타입을 소문자로 변환
	readLength := 0

	switch tagType {
	case "bool", "int8", "uint8":
		readLength = 1 // bool, int8, uint8은 1워드(1을 사용)
	case "int16", "uint16":
		readLength = 1 // int16, uint16은 MCProtocol에서 1워드(2바이트)를 사용
	case "int32", "uint32", "float":
		readLength = 2 // 32비트 유형은 2워드(4바이트)를 사용
	case "double":
		readLength = 4 // double 유형은 4워드(8바이트)를 사용
	case "string":
		// MCProtocol에서 문자열의 경우, 워드 단위로 처리 (길이를 /2로 변환)
		readLength = int(tag.Length) / 2
	}

	return readLength
}

func SwapBytes(data []byte) ([]byte, error) {
	// 데이터 길이 검증
	if len(data) < 2 {
		return nil, fmt.Errorf("데이터 길이가 너무 짧습니다. 최소 2바이트 이상 필요합니다.")
	}

	// 바이트 스왑을 위한 복사본 생성
	swappedData := make([]byte, len(data))
	copy(swappedData, data)

	// 길이가 홀수인 경우 마지막 바이트를 제외하고 스왑
	swapLength := len(swappedData) - len(swappedData)%2

	for i := 0; i < swapLength; i += 2 {
		swappedData[i], swappedData[i+1] = swappedData[i+1], swappedData[i]
	}

	return swappedData, nil
}

// ConvertBytesToTagType  바이트 배열을 특정 데이터 타입으로 변환합니다.
func ConvertBytesToTagType(bytes []byte, dataType string) (interface{}, error) {
	dataType = strings.ToLower(dataType) // 입력 데이터 타입을 소문자로 변환

	switch dataType {
	case "bool":
		if len(bytes) < 1 {
			return false, fmt.Errorf("잘못된 바이트 길이")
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
			return 0, fmt.Errorf("잘못된 바이트 길이 %s", dataType)
		}
		val := int16(binary.BigEndian.Uint16(bytes))
		return val, nil
	case "uint16":
		if len(bytes) < 2 {
			return 0, fmt.Errorf("잘못된 바이트 길이 %s", dataType)
		}
		val := binary.BigEndian.Uint16(bytes)
		return val, nil
	case "int32":
		if len(bytes) < 4 {
			return 0, fmt.Errorf("잘못된 바이트 길이 %s", dataType)
		}
		val := int32(binary.BigEndian.Uint32(bytes))
		return val, nil
	case "uint32":
		if len(bytes) < 4 {
			return 0, fmt.Errorf("잘못된 바이트 길이 %s", dataType)
		}
		val := binary.BigEndian.Uint32(bytes)
		return val, nil
	case "float":
		if len(bytes) < 4 {
			return 0, fmt.Errorf("잘못된 바이트 길이 %s", dataType)
		}
		val := math.Float32frombits(binary.BigEndian.Uint32(bytes))
		return val, nil
	case "double":
		if len(bytes) < 8 {
			return 0, fmt.Errorf("잘못된 바이트 길이 %s", dataType)
		}
		val := math.Float64frombits(binary.BigEndian.Uint64(bytes))
		return val, nil
	case "string":
		return string(bytes), nil
	default:
		return 0, fmt.Errorf("지원되지 않는 데이터 유형: %s", dataType)
	}
}

// ApplyScaling 주어진 값에 스케일링과 오프셋을 적용합니다.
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

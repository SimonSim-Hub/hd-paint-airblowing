package common

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"iotedge-master/pkg/common/config"
	"math"
	"strconv"
	"unicode/utf16"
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
			return false, fmt.Errorf("[pkg/communication/common/simon_mqtt.go] [ConvertBytesToBool()] 잘못된 바이트 길이")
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
			return 0, fmt.Errorf("[pkg/communication/common/simon_mqtt.go] [ConvertBytesToTagType()] 잘못된 바이트 길이 %s", dataType)
		}
		val := int16(binary.BigEndian.Uint16(bytes))
		return val, nil
	case "uint16":
		if len(bytes) < 2 {
			return 0, fmt.Errorf("[pkg/communication/common/simon_mqtt.go] [ConvertBytesToTagType()] 잘못된 바이트 길이 %s", dataType)
		}
		val := binary.BigEndian.Uint16(bytes)
		return val, nil
	case "int32":
		if len(bytes) < 4 {
			return 0, fmt.Errorf("[pkg/communication/common/simon_mqtt.go] [ConvertBytesToTagType()] 잘못된 바이트 길이 %s", dataType)
		}
		val := int32(binary.BigEndian.Uint32(bytes))
		return val, nil
	case "uint32":
		if len(bytes) < 4 {
			return 0, fmt.Errorf("[pkg/communication/common/simon_mqtt.go] [ConvertBytesToTagType()] 잘못된 바이트 길이 %s", dataType)
		}
		val := binary.BigEndian.Uint32(bytes)
		return val, nil
	case "float":
		if len(bytes) < 4 {
			return 0, fmt.Errorf("[pkg/communication/common/simon_mqtt.go] [ConvertBytesToTagType()] 잘못된 바이트 길이 %s", dataType)
		}
		val := math.Float32frombits(binary.BigEndian.Uint32(bytes))
		return val, nil
	case "double":
		if len(bytes) < 8 {
			return 0, fmt.Errorf("[pkg/communication/common/simon_mqtt.go] [ConvertBytesToTagType()] 잘못된 바이트 길이 %s", dataType)
		}
		val := math.Float64frombits(binary.BigEndian.Uint64(bytes))
		return val, nil
	default:
		return 0, fmt.Errorf("[pkg/communication/common/simon_mqtt.go] [ConvertBytesToTagType()] 지원되지 않는 데이터 유형: %s", dataType)
	}
}

// ConvertTagValueToBytes *********************************************************************
//
// ********** 기능:
//   - 이 함수는 문자열 형식으로 제공된 값을, 지정된 태그의 데이터 타입에 맞는 바이트 배열로 변환합니다.
//   - 변환된 바이트 배열은 Modbus 통신 등에서 사용될 수 있습니다. 현재 "string", "uint16", "bool" 타입을 지원합니다.
//
// ********** INPUT:
//   - value: 변환할 값의 문자열 표현. 예를 들어, "true" 또는 "123".
//   - tag: 변환 대상 태그의 정보를 담고 있는 config.Tag 구조체 인스턴스.
//     이 구조체는 태그의 데이터 타입을 포함합니다.
//
// ********** OUTPUT:
//   - []byte: 태그 타입에 맞게 변환된 바이트 배열.
//   - error: 변환 과정에서 발생한 오류. 지원되지 않는 태그 타입이거나 값의 변환에 실패한 경우 반환됩니다.
//
// ********** 주의사항:
//   - "string" 타입의 값은 직접 바이트 배열로 변환되며, 추가 변환 작업 없이 반환됩니다.
//   - "uint16" 타입은 문자열을 숫자로 파싱한 후, 빅 엔디언 형식으로 바이트 배열에 저장됩니다.
//     시스템에 따라 엔디언 변환 방식을 조정할 필요가 있을 수 있습니다.
//   - "bool" 타입은 "true" 또는 "false" 문자열을 참/거짓 값으로 파싱하고,
//     이를 1 또는 0의 바이트 값으로 변환합니다.
//   - 현재 이 함수는 "string", "uint16", "bool" 타입의 변환만을 지원합니다.
//     필요에 따라 추가 타입의 지원을 위해 함수를 확장할 수 있습니다.
//
// ***************************************************************************************
func ConvertTagValueToBytes(value string, tag config.Tag) ([]byte, error) {
	buf := new(bytes.Buffer)

	switch tag.Type {
	case "string":
		// 문자열을 UTF-16 인코딩으로 변환
		runes := utf16.Encode([]rune(value))
		for _, r := range runes {
			if tag.ByteSwap {
				// 바이트 스왑이 필요한 경우
				binary.Write(buf, binary.LittleEndian, r)
			} else {
				// 기본적으로 빅 엔디언 사용
				binary.Write(buf, binary.BigEndian, r)
			}
		}

	case "uint8":
		val, err := strconv.ParseUint(value, 10, 8)
		if err != nil {
			return nil, fmt.Errorf("uint8 conversion error: %v", err)
		}
		err = buf.WriteByte(byte(val))
		if err != nil {
			return nil, err
		}

	case "int16":
		val, err := strconv.ParseInt(value, 10, 16)
		if err != nil {
			return nil, fmt.Errorf("int16 conversion error: %v", err)
		}
		if tag.ByteSwap {
			binary.Write(buf, binary.LittleEndian, int16(val))
		} else {
			binary.Write(buf, binary.BigEndian, int16(val))
		}

	case "uint16":
		val, err := strconv.ParseUint(value, 10, 16)
		if err != nil {
			return nil, fmt.Errorf("uint16 conversion error: %v", err)
		}
		if tag.ByteSwap {
			binary.Write(buf, binary.LittleEndian, uint16(val))
		} else {
			binary.Write(buf, binary.BigEndian, uint16(val))
		}

	case "int32":
		val, err := strconv.ParseInt(value, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("int32 conversion error: %v", err)
		}
		if tag.ByteSwap {
			binary.Write(buf, binary.LittleEndian, int32(val))
		} else {
			binary.Write(buf, binary.BigEndian, int32(val))
		}

	case "uint32":
		val, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("uint32 conversion error: %v", err)
		}
		if tag.ByteSwap {
			binary.Write(buf, binary.LittleEndian, uint32(val))
		} else {
			binary.Write(buf, binary.BigEndian, uint32(val))
		}

	case "float":
		val, err := strconv.ParseFloat(value, 32)
		if err != nil {
			return nil, fmt.Errorf("float conversion error: %v", err)
		}
		if tag.ByteSwap {
			binary.Write(buf, binary.LittleEndian, float32(val))
		} else {
			binary.Write(buf, binary.BigEndian, float32(val))
		}

	case "double":
		val, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return nil, fmt.Errorf("double conversion error: %v", err)
		}
		if tag.ByteSwap {
			binary.Write(buf, binary.LittleEndian, val)
		} else {
			binary.Write(buf, binary.BigEndian, val)
		}

	default:
		return nil, fmt.Errorf("unsupported tag type: %s", tag.Type)
	}

	return buf.Bytes(), nil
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

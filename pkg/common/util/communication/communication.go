package communication

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// GetRegisterLength ********************************************************************************************
// ********** 기능		: 지정된 데이터 타입에 따른 레지스터 길이 계산
// ********** INPUT		: dataType string - 데이터 타입
// ********** OUTPUT	: uint16, error - 필요한 레지스터의 수와 오류
// ********** 비고		: 지원되지 않는 데이터 타입일 경우 오류 반환
// ********************************************************************************************
func GetRegisterLength(dataType string) (uint16, error) {
	switch dataType {
	case "int8", "uint8":
		return 1, nil
	case "int16", "uint16":
		return 1, nil
	case "int32", "uint32", "float":
		return 2, nil
	case "double":
		return 4, nil
	default:
		return 0, fmt.Errorf("unsupported data type: %s", dataType)
	}
}

// ConvertToType ******************************************************************************
// ********** 기능		: 바이트 슬라이스를 지정된 데이터 타입으로 변환
// ********** INPUT		: results []byte - 원시 데이터, dataType string - 타겟 데이터 타입
// ********** OUTPUT	: interface{}, error - 변환된 값과 오류
// ********** 비고		: 지원되지 않는 데이터 타입일 경우 오류 반환
// ********************************************************************************************
func ConvertToType(results []byte, dataType string) (interface{}, error) {
	buf := bytes.NewBuffer(results)

	switch dataType {
	case "int8":
		var value int8
		err := binary.Read(buf, binary.BigEndian, &value)
		return value, err
	case "uint8":
		var value uint8
		err := binary.Read(buf, binary.BigEndian, &value)
		return value, err
	case "int16":
		var value int16
		err := binary.Read(buf, binary.BigEndian, &value)
		return value, err
	case "uint16":
		var value uint16
		err := binary.Read(buf, binary.BigEndian, &value)
		return value, err
	case "int32":
		var value int32
		err := binary.Read(buf, binary.BigEndian, &value)
		return value, err
	case "uint32":
		var value uint32
		err := binary.Read(buf, binary.BigEndian, &value)
		return value, err
	case "float32":
		var value float32
		err := binary.Read(buf, binary.BigEndian, &value)
		return value, err
	case "float64":
		var value float64
		err := binary.Read(buf, binary.BigEndian, &value)
		return value, err
	default:
		return nil, fmt.Errorf("unsupported data type: %s", dataType)
	}
}

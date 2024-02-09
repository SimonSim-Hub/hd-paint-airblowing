package communication

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"iotedge-master/pkg/config"
)

// GetRegisterLength 함수는 태그의 데이터 타입에 따라 필요한 레지스터의 길이를 반환합니다.
func GetRegisterLength(dataType string) (uint16, error) {
	switch dataType {
	case "int8", "uint8":
		return 1, nil // 8비트 데이터는 반 레지스터를 차지하지만, 최소 단위가 1이므로 1을 반환
	case "int16", "uint16":
		return 1, nil // 16비트 데이터는 1 레지스터
	case "int32", "uint32", "float":
		return 2, nil // 32비트 데이터는 2 레지스터
	case "double":
		return 4, nil // 64비트 데이터는 4 레지스터
	default:
		return 0, fmt.Errorf("unsupported data type: %s", dataType)
	}
}

// ConvertToType 함수는 byte 슬라이스 결과를 주어진 타입에 맞게 변환합니다.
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

// ApplyScaling 함수는 변환된 값을 받아 스케일을 적용합니다.
func ApplyScaling(convertedValue interface{}, tag config.Tag) (interface{}, error) {
	if !tag.Scaling {
		// 스케일링을 적용하지 않고 원래 값 반환
		return convertedValue, nil
	}

	// 스케일링 적용
	switch value := convertedValue.(type) {
	case float32:
		scaledValue := value*tag.Scale + tag.Offset
		return scaledValue, nil
	case float64:
		scaledValue := value*float64(tag.Scale) + float64(tag.Offset)
		return scaledValue, nil
	case int8, int16, int32, uint8, uint16, uint32:
		// 정수 타입의 경우 float64로 변환하여 스케일링 적용
		var scaledValue float64
		switch intValue := value.(type) {
		case int8:
			scaledValue = float64(intValue)*float64(tag.Scale) + float64(tag.Offset)
		case int16:
			scaledValue = float64(intValue)*float64(tag.Scale) + float64(tag.Offset)
		case int32:
			scaledValue = float64(intValue)*float64(tag.Scale) + float64(tag.Offset)
		case uint8:
			scaledValue = float64(intValue)*float64(tag.Scale) + float64(tag.Offset)
		case uint16:
			scaledValue = float64(intValue)*float64(tag.Scale) + float64(tag.Offset)
		case uint32:
			scaledValue = float64(intValue)*float64(tag.Scale) + float64(tag.Offset)
		default:
			return nil, fmt.Errorf("unsupported type for scaling: %T", value)
		}
		return scaledValue, nil
	default:
		return nil, fmt.Errorf("unsupported type for scaling: %T", value)
	}
}

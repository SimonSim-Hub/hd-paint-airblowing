package modbus

import (
	"fmt"
	"github.com/goburrow/modbus"
	"iotedge-master/pkg/common/config"
	"iotedge-master/pkg/common/systemLog"
	"iotedge-master/pkg/communication/common"
	"strconv"
	"sync"
	"time"
)

type ModbusClientInfo struct {
	Client  modbus.Client
	Handler *modbus.TCPClientHandler // TCP 핸들러를 저장
}

type Value struct {
	Tag         config.Tag
	ScaledValue interface{}
	Otime       string
}

var ModbusClients = make(map[string]ModbusClientInfo)
var mutex sync.Mutex

// NewModbusTCPClient ****************************************************************
// ********** 기능		: 새로운 Modbus TCP 클라이언트를 생성하고 연결을 초기화합니다.
// ********** INPUT		: network *config.ModbusTCPNetwork - 연결할 Modbus TCP 네트워크의 설정 정보
// ********** OUTPUT	: error - 연결 실패 시 반환되는 오류 정보
// ********** 비고		: 이미 연결된 네트워크 코드가 있을 경우 오류를 반환합니다. 성공적으로 연결되면, 연결 정보를 ModbusClients 맵에 저장합니다.
// ***********************************************************************************
func NewModbusTCPClient(network *config.ModbusTCPNetwork) error {
	mutex.Lock()
	defer mutex.Unlock()

	if _, exists := ModbusClients[network.Code]; exists {
		return fmt.Errorf("[pkg/communication/modbus/modbus.go] [NewModbusTCPClient()] 이미 '%s' 코드를 가진 모드버스 클라이언트 핸들러가 존재합니다", network.Code)
	}

	systemLog.Debugf("[pkg/communication/modbus/modbus.go] [NewModbusTCPClient()] Modbus TCP 클라이언트 생성 시도: %s", network.Code)

	handler := modbus.NewTCPClientHandler(fmt.Sprintf("%s:%d", network.IP, network.Port))
	handler.Timeout = time.Duration(network.Timeout) * time.Millisecond
	handler.SlaveId = byte(network.SlaveID)

	err := handler.Connect()
	if err != nil {
		systemLog.RateLimitedErrorf("[pkg/communication/modbus/modbus.go] [NewModbusTCPClient()] Modbus 연결 실패: %s %v", network.Code, err)
		return err
	}

	client := modbus.NewClient(handler)
	ModbusClients[network.Code] = ModbusClientInfo{
		Client:  client,
		Handler: handler,
	}

	systemLog.Infof("[pkg/communication/modbus/modbus.go] [NewModbusTCPClient()] Modbus 서버 연결 성공: %s", network.Code)
	return nil
}

// ReadModbusValue *******************************************************************
// ********** 기능		: 지정된 네트워크 코드와 태그 정보를 사용하여 Modbus 값을 읽습니다.
// ********** INPUT		: networkCode string - 읽기 작업을 수행할 네트워크의 코드
// **********             tag config.Tag - 읽을 태그의 정보
// ********** OUTPUT	: interface{} - 읽은 데이터 값, error - 읽기 작업 중 발생한 오류
// ********** 비고		: 태그 주소에 따라 적절한 Modbus 함수를 호출하여 데이터를 읽습니다. 데이터 타입 변환과 스케일링을 적용합니다.
// ***********************************************************************************
func ReadModbusValue(startTime string, networkCode string, tag config.Tag) (Value, error) {
	clientInfo, exists := ModbusClients[networkCode]
	if !exists {
		return Value{}, fmt.Errorf("[pkg/communication/modbus/modbus.go] [ReadModbusValue()] 클라이언트를 찾을 수 없습니다: %s", networkCode)
	}

	address, err := strconv.Atoi(tag.Address[1:])
	if err != nil {
		return Value{}, fmt.Errorf("[pkg/communication/modbus/modbus.go] [ReadModbusValue()] address conversion error: %v", err)
	}
	regType := tag.Address[:1]

	var results []byte

	switch regType {
	case "3":
		if tag.Type == "string" {
			// 문자열의 경우, 각 문자를 16비트 레지스터로 읽습니다.
			numRegisters := tag.Length / 2 // 각 문자는 2바이트로 표현됩니다.

			results, err = clientInfo.Client.ReadInputRegisters(uint16(address-1), uint16(numRegisters))
		} else {
			results, err = clientInfo.Client.ReadInputRegisters(uint16(address-1), uint16(common.GetRegisterLength(tag.Type)))
		}
	case "4":
		if tag.Type == "string" {
			// 문자열의 경우, 각 문자를 16비트 레지스터로 읽습니다.
			numRegisters := tag.Length / 2 // 각 문자는 2바이트로 표현됩니다.
			results, err = clientInfo.Client.ReadHoldingRegisters(uint16(address-1), uint16(numRegisters))
		} else {
			results, err = clientInfo.Client.ReadHoldingRegisters(uint16(address-1), uint16(common.GetRegisterLength(tag.Type)))
		}
	default:
		return Value{}, fmt.Errorf("[pkg/communication/modbus/modbus.go] [ReadModbusValue()] unsupported address type: %s", regType)
	}

	if err != nil {
		return Value{}, err
	}

	if tag.ByteSwap && len(results) >= 2 {
		for i := 0; i < len(results); i += 2 {
			results[i], results[i+1] = results[i+1], results[i]
		}
	}

	if tag.Type == "string" {
		value := string(results)

		return Value{
			Tag:         tag,
			ScaledValue: value,
			Otime:       startTime,
		}, nil
	} else {
		value, convertErr := common.ConvertBytesToTagType(results, tag.Type)
		if convertErr != nil {
			return Value{}, convertErr
		}

		if tag.Scaling {
			value = common.ApplyScaling(value, tag.Scale, tag.Offset)
		}

		return Value{
			Tag:         tag,
			ScaledValue: value,
			Otime:       startTime,
		}, nil
	}
}

func WriteModbusValue(tagCode string, value string) error {
	// 태그 정보 조회
	var targetTag config.Tag
	found := false
	for _, tag := range config.GlobalConfig.Tags {
		if tag.Code == tagCode {
			targetTag = tag
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("[pkg/communication/modbus/modbus.go] [WriteModbusValue()] 태그를 찾을 수 없습니다: %s", tagCode)
	}

	// 클라이언트 정보 조회
	clientInfo, exists := ModbusClients[targetTag.ParentCode]
	if !exists {
		return fmt.Errorf("[pkg/communication/modbus/modbus.go] [WriteModbusValue()] 클라이언트를 찾을 수 없습니다: %s", targetTag.ParentCode)
	}

	address, err := strconv.Atoi(targetTag.Address[1:])
	if err != nil {
		return fmt.Errorf("[pkg/communication/modbus/modbus.go] [WriteModbusValue()] address conversion error: %v", err)
	}
	regType := targetTag.Address[:1]

	switch regType {
	case "3", "4": // 3: Input Registers, 4: Holding Registers
		// 데이터 변환 로직 (예: 문자열을 Modbus 레지스터에 쓸 수 있는 바이트 배열로 변환)
		data, convertErr := common.ConvertTagValueToBytes(value, targetTag)
		if convertErr != nil {
			return fmt.Errorf("[pkg/communication/modbus/modbus.go] [WriteModbusValue()] 데이터 변환 오류: %v", convertErr)
		}

		var writeErr error
		if regType == "4" { // Holding Registers에만 쓰기 가능
			// 오류 처리를 위해 두 번째 반환 값인 error만 사용합니다.
			_, writeErr := clientInfo.Client.WriteMultipleRegisters(uint16(address-1), uint16(len(data)/2), data)
			if writeErr != nil {
				return fmt.Errorf("[pkg/communication/modbus/modbus.go] [WriteModbusValue()] 데이터 쓰기 오류: %v", writeErr)
			}
		} else {
			return fmt.Errorf("[pkg/communication/modbus/modbus.go] [WriteModbusValue()] 읽기 전용 주소 타입: %s", regType)
		}

		if writeErr != nil {
			return writeErr
		}
	default:
		return fmt.Errorf("[pkg/communication/modbus/modbus.go] [WriteModbusValue()] 지원되지 않는 주소 타입: %s", regType)
	}

	systemLog.Infof("[pkg/communication/modbus/modbus.go] [WriteModbusValue()] 데이터 쓰기 완료 %s: %s", tagCode, value)
	return nil
}

// Reconnect ************************************************************************
// ********** 기능		: 지정된 네트워크 코드에 대한 Modbus 연결을 다시 시도합니다.
// ********** INPUT		: networkCode string - 재연결을 시도할 네트워크의 코드
// ********** OUTPUT	: bool - 재연결 성공 여부, error - 재연결 시도 중 발생한 오류
// ********** 비고		: 기존 연결 정보가 있으면 삭제하고, 지정된 네트워크 설정으로 새 연결을 시도합니다. 성공적으로 연결되면, 연결 정보를 ModbusClients 맵에 업데이트합니다.
// ***********************************************************************************
func Reconnect(networkCode string) (bool, error) {
	mutex.Lock()
	defer mutex.Unlock()

	delete(ModbusClients, networkCode)

	networkStruct, err := config.GetNetworkStruct(networkCode)
	if err != nil {
		systemLog.Errorf("[pkg/communication/modbus/modbus.go] [Reconnect()] 네트워크 구조체 조회 중 오류 발생: %v", err)
	}

	switch network := networkStruct.(type) {
	case *config.ModbusTCPNetwork:
		systemLog.Debugf("[pkg/communication/modbus/modbus.go] [Reconnect()] Modbus TCP 네트워크:", network)

		handler := modbus.NewTCPClientHandler(fmt.Sprintf("%s:%d", network.IP, network.Port))
		handler.Timeout = time.Duration(network.Timeout) * time.Millisecond
		handler.SlaveId = byte(network.SlaveID)

		err := handler.Connect()
		if err != nil {
			systemLog.RateLimitedErrorf("[pkg/communication/modbus/modbus.go] [Reconnect()] Modbus 서버 연결 실패: %s", networkCode)
			return false, err
		}

		client := modbus.NewClient(handler)
		ModbusClients[networkCode] = ModbusClientInfo{
			Client:  client,
			Handler: handler,
		}
	}

	systemLog.Infof("[pkg/communication/modbus/modbus.go] [Reconnect()] Modbus 서버 연결 성공: %s", networkCode)
	return true, nil
}

// CheckConnection *********************************************************************
// ********** 기능    : 지정된 네트워크 코드에 해당하는 Modbus 클라이언트의 연결 상태를 확인합니다.
// ********** INPUT   : networkCode - 연결 상태를 확인할 Modbus 네트워크의 고유 코드
// ********** OUTPUT  : bool - 연결이 유효한 경우 true, 그렇지 않은 경우 false 반환
// ********** 비고    : 이 함수는 네트워크 코드에 해당하는 Modbus 클라이언트가 존재하는지 확인하고,
//   - 존재하는 경우 해당 클라이언트를 사용하여 Modbus 서버에 경량의 요청(예: 단일 레지스터 읽기)을 수행하여
//   - 연결 상태를 검증합니다. 요청이 성공하면 연결이 유효한 것으로 간주하고 true를,
//   - 실패하면 연결이 끊어진 것으로 간주하고 false를 반환합니다.
//
// ***************************************************************************************
func CheckConnection(networkCode string) bool {
	clientInfo, exists := ModbusClients[networkCode]
	if !exists {
		systemLog.RateLimitedErrorf("[pkg/communication/modbus/modbus.go] [CheckConnection()] 클라이언트를 찾을 수 없습니다: %s", networkCode)
		return false
	}

	// 예시로, 레지스터 주소 0에서 단일 레지스터를 읽어보는 경량의 요청을 수행합니다.
	// 실제 사용 시에는 적절한 주소와 길이를 선택해야 합니다.
	_, err := clientInfo.Client.ReadHoldingRegisters(0, 1)
	if err != nil {
		// 요청 실패 시, 연결이 끊어진 것으로 간주합니다.
		systemLog.Errorf("[pkg/communication/modbus/modbus.go] [CheckConnection()] 연결 확인 실패: %s, 오류: %v", networkCode, err)
		return false
	}

	// 요청이 성공하면, 연결이 유효한 것으로 간주합니다.
	return true
}

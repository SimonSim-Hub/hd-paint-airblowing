package modbus

import (
	"fmt"
	"github.com/goburrow/modbus"
	"iotedge-master/pkg/common/config"
	"iotedge-master/pkg/common/systemLog"
	"iotedge-master/pkg/common/util/convert"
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

type TagChangeListener func(tagName string, oldValue, newValue interface{})

type TagState struct {
	config.Tag
	Value interface{}
}

var (
	CurrentTags        sync.Map // 변경됨
	OldTags            sync.Map // 변경됨
	ModbusClients      = make(map[string]ModbusClientInfo)
	TagChangeListeners = make(map[string][]TagChangeListener)
	mutex              sync.Mutex

	reconnectStatusMap   = make(map[string]bool)
	reconnectStatusMutex sync.Mutex
)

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
		return Value{}, fmt.Errorf("[pkg/communication/modbus/modbus.go] [ReadModbusValue()] 지원되지 않는 주소 유형: %s", regType)
	}

	if err != nil {
		return Value{}, err
	}
	// fmt.Println(results)
	if tag.ByteSwap {
		results, err = common.SwapBytes(results)
		if err != nil {
			systemLog.RateLimitedErrorf("[pkg/communication/modbus/modbus.go] [WriteModbusValue()] 바이트 스왑 오류: %v", err.Error())
		} else {
			systemLog.RateLimitedDebugf("[pkg/communication/modbus/modbus.go] [WriteModbusValue()] 스왑된 데이터: %v", string(results))
		}
	}

	if tag.Type == "string" {
		value := string(results)
		//fmt.Println(value)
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
		//fmt.Println(value)
		return Value{
			Tag:         tag,
			ScaledValue: value,
			Otime:       startTime,
		}, nil
	}
}

func WriteModbusStringValue(tagCode string, value string) error {
	mutex.Lock()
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
	mutex.Unlock()

	if !found {
		return fmt.Errorf("태그를 찾을 수 없습니다: %s", tagCode)
	}

	// 클라이언트 정보 조회
	clientInfo, exists := ModbusClients[targetTag.ParentCode]
	if !exists {
		return fmt.Errorf("클라이언트를 찾을 수 없습니다: %s", targetTag.ParentCode)
	}

	address, err := strconv.Atoi(targetTag.Address[1:])

	if err != nil {
		return fmt.Errorf("address conversion error: %v", err)
	}

	regType := targetTag.Address[:1]

	switch regType {
	case "3", "4": // 3: Input Registers, 4: Holding Registers
		// 데이터 변환 로직
		data, convertErr := convert.StringToAsciiWord(value, targetTag.Length)
		if convertErr != nil {
			return fmt.Errorf("데이터 변환 오류: %v", convertErr)
		}

		var writeErr error
		if regType == "4" { // Holding Registers에만 쓰기 가능
			if targetTag.ByteSwap {
				data, err = common.SwapBytes(data)
				if err != nil {
					systemLog.Errorf("[pkg/communication/modbus/modbus.go] [WriteModbusValue()] 바이트 스왑 오류: %v", err)
				} else {
					systemLog.Infof("[pkg/communication/modbus/modbus.go] [WriteModbusValue()] 스왑된 데이터: %v", data)
				}
			}

			_, writeErr := clientInfo.Client.WriteMultipleRegisters(uint16(address-1), uint16(targetTag.Length)/2, data)
			if writeErr != nil {
				return fmt.Errorf("데이터 쓰기 오류: %v", writeErr)
			}
		} else {
			return fmt.Errorf("읽기 전용 주소 타입: %s", regType)
		}

		if writeErr != nil {
			return fmt.Errorf("데이터 쓰기 오류: %v", writeErr)
		}
	default:
		return fmt.Errorf("지원되지 않는 주소 타입: %s", regType)
	}

	systemLog.Infof("데이터 쓰기 완료 %s: %s", tagCode, value)
	return nil
}

// Reconnect ************************************************************************
// ********** 기능		: 지정된 네트워크 코드에 대한 Modbus 연결을 다시 시도합니다.
// ********** INPUT		: networkCode string - 재연결을 시도할 네트워크의 코드
// ********** OUTPUT	: bool - 재연결 성공 여부, error - 재연결 시도 중 발생한 오류
// ********** 비고		: 기존 연결 정보가 있으면 삭제하고, 지정된 네트워크 설정으로 새 연결을 시도합니다. 성공적으로 연결되면, 연결 정보를 ModbusClients 맵에 업데이트합니다.
// ***********************************************************************************
func Reconnect(networkCode string) (bool, error) {
	reconnectStatusMutex.Lock()
	if reconnectStatusMap[networkCode] {
		// 이미 재연결 시도중인 경우
		systemLog.RateLimitedWarnf("[pkg/communication/modbus/modbus.go] [Reconnect()] 이미 재연결 시도중입니다: %s", networkCode)
		reconnectStatusMutex.Unlock()
		return false, fmt.Errorf("네트워크 코드에 대해 이미 재연결이 진행 중입니다.: %s", networkCode)
	}
	// 연결 시도 상태를 true로 설정하여 진행 중임을 표시합니다.
	reconnectStatusMap[networkCode] = true
	reconnectStatusMutex.Unlock()

	defer func() {
		// 함수가 반환될 때 연결 시도 상태를 false로 설정합니다.
		reconnectStatusMutex.Lock()
		reconnectStatusMap[networkCode] = false
		reconnectStatusMutex.Unlock()
	}()

	// 기존 연결 정보를 제거합니다.
	reconnectStatusMutex.Lock()
	delete(ModbusClients, networkCode)
	reconnectStatusMutex.Unlock()

	// 네트워크 설정을 가져옵니다.
	networkStruct, err := config.GetNetworkStruct(networkCode)
	if err != nil {
		systemLog.Errorf("[pkg/communication/modbus/modbus.go] [Reconnect()] 네트워크 구조체 조회 중 오류 발생: %v", err)
		return false, err
	}

	// 네트워크 타입에 따라 적절한 연결 로직을 수행합니다.
	switch network := networkStruct.(type) {
	case *config.ModbusTCPNetwork:
		systemLog.RateLimitedDebugf("[pkg/communication/modbus/modbus.go] [Reconnect()] Modbus TCP 네트워크: %s", network.Name)

		handler := modbus.NewTCPClientHandler(fmt.Sprintf("%s:%d", network.IP, network.Port))
		handler.Timeout = time.Duration(network.Timeout) * time.Millisecond
		handler.SlaveId = byte(network.SlaveID)

		err := handler.Connect()
		if err != nil {
			systemLog.RateLimitedErrorf("[pkg/communication/modbus/modbus.go] [Reconnect()] Modbus 서버 연결 실패: %s", networkCode)
			return false, err
		}

		client := modbus.NewClient(handler)
		reconnectStatusMutex.Lock()
		ModbusClients[networkCode] = ModbusClientInfo{
			Client:  client,
			Handler: handler,
		}
		reconnectStatusMutex.Unlock()
	}

	systemLog.RateLimitedInfof("[pkg/communication/modbus/modbus.go] [Reconnect()] Modbus 서버 연결 성공: %s", networkCode)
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

// UpdateTagDataInMemory **************************************************************************
// ********** 기능    : 단일 태그 데이터를 메모리에 업데이트합니다.
// ********** INPUT   : tag - 업데이트할 태그의 정보, newValue - 태그의 새로운 값
// ********** OUTPUT  : 없음
// ********** 비고    :
//   - 태그의 값이 변경될 경우, 현재 상태를 OldTags에 저장하고 새로운 값을 CurrentTags에 업데이트합니다.
//   - 태그 값이 변경되었을 때만 OldTags가 업데이트되며, 모든 변경 사항은 CurrentTags에 반영됩니다.
//   - 태그 값의 변경 사항을 등록된 리스너들에게 알리기 위해 notifyTagChangeListeners 함수를 호출합니다.
//   - 태그가 CurrentTags에 존재하지 않는 경우, 새로운 태그로 추가됩니다.
//   - 함수는 태그의 고유 코드(tag.Code)를 사용하여 변경 사항을 리스너에게 알립니다.
//
// ***************************************************************************************************
func UpdateTagDataInMemory(tag config.Tag, newValue interface{}) {
	tagCode := tag.Code

	systemLog.RateLimitedDebugf("[pkg/communication/modbus/modbus.go] [UpdateTagDataInMemory()] 태그 데이터 메모리 업데이트 시작: %s", tagCode)

	// CurrentTags에서 기존 태그 상태를 로드합니다.
	value, ok := CurrentTags.Load(tagCode)
	var oldValue interface{} // 이전 값을 저장할 변수

	needToUpdate := !ok // 존재하지 않으면 업데이트 필요

	// 존재하는 경우, 값 비교를 통해 업데이트 여부 결정
	if ok {
		current := value.(TagState) // Type assertion 필요
		oldValue = current.Value    // oldValue에 이전 값을 저장합니다.

		if current.Value != newValue {
			needToUpdate = true
		}
	}
	if needToUpdate {
		if ok {
			// 이전 값을 OldTags에 저장합니다.
			// oldValue가 아닌 value를 저장하는 것은 value가 TagState 전체를 포함하고 있기 때문입니다.
			OldTags.Store(tagCode, value)
		}
		// 새로운 값을 CurrentTags에 저장합니다.
		CurrentTags.Store(tagCode, TagState{Tag: tag, Value: newValue})

		// 변경 사항이 있을 경우 리스너에게 알림
		if ok {
			// oldValue는 태그가 존재할 때만 의미가 있으므로, ok가 true인 경우에만 notifyTagChangeListeners를 호출합니다.
			notifyTagChangeListeners(tagCode, oldValue, newValue)
		}
		systemLog.RateLimitedDebugf("[pkg/communication/modbus/modbus.go] [UpdateTagDataInMemory()] 태그 %s의 값이 업데이트됨: %v -> %v", tagCode, oldValue, newValue)
	} else {
		systemLog.RateLimitedDebugf("[pkg/communication/modbus/modbus.go] [UpdateTagDataInMemory()] 태그 %s의 값에 변화 없음", tagCode)
	}
}

// notifyTagChangeListeners ************************************************************************
// ********** 기능    : 특정 태그 코드의 모든 리스너에게 태그 값 변경을 알립니다.
// ********** INPUT   : tagCode - 변경 알림을 보낼 태그의 고유 코드, oldValue - 변경 전 태그의 값, newValue - 변경 후 태그의 새로운 값
// ********** OUTPUT  : 없음
// ********** 비고    : 이 함수는 태그의 값이 실제로 변경될 때 내부적으로 호출되어, 해당 태그 코드에 등록된 모든 리스너에게 변경 사항을 전달합니다.
// ***************************************************************************************************
func notifyTagChangeListeners(tagCode string, oldValue, newValue interface{}) {
	systemLog.Debugf("[pkg/communication/modbus/modbus.go] [notifyTagChangeListeners()] 태그 %s의 변경 사항 리스너에게 알림: %v -> %v", tagCode, oldValue, newValue)
	if listeners, exists := TagChangeListeners[tagCode]; exists {
		for _, listener := range listeners {
			listener(tagCode, oldValue, newValue)
		}
	}
}

// RegisterTagChangeListener ***********************************************************************
// ********** 기능    : 특정 태그 코드에 대한 변경 리스너를 등록합니다.
// ********** INPUT   : tagCode - 리스너를 등록할 태그의 고유 코드, listener - 태그 값이 변경될 때 호출될 콜백 함수
// ********** OUTPUT  : 없음
// ********** 비고    : 등록된 리스너는 태그의 값이 변경될 때마다 호출되어, 태그 값 변경에 대한 사용자 정의 작업을 수행할 수 있습니다.
// ***************************************************************************************************
func RegisterTagChangeListener(tagCode string, listener TagChangeListener) {
	systemLog.Infof("[pkg/system/script/serverScript.go] [RegisterTagChangeListener()] 태그 %s에 대한 변경 리스너 등록", tagCode)
	TagChangeListeners[tagCode] = append(TagChangeListeners[tagCode], listener)
}

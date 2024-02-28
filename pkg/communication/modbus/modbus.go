package modbus

import (
	"fmt"
	"github.com/goburrow/modbus"
	"iotedge-master/pkg/common/config"
	"iotedge-master/pkg/communication/common"
	"iotedge-master/pkg/logger"
	"strconv"
	"sync"
	"time"
)

var log = logger.GetLogger()

// ModbusClientInfo 구조체는 modbus 클라이언트와 그에 대한 핸들러를 모두 포함합니다.
type ModbusClientInfo struct {
	Client  modbus.Client
	Handler *modbus.TCPClientHandler // TCP 핸들러를 저장
}

// ModbusClients 맵은 networkCode를 키로 하여 ModbusClientInfo 구조체를 값으로 가집니다.
var ModbusClients = make(map[string]ModbusClientInfo)
var mutex sync.Mutex

func NewModbusTCPClient(network *config.ModbusTCPNetwork) error {
	// 맵에 대한 접근 전에 뮤텍스로 잠금을 설정합니다.
	mutex.Lock()
	// 함수가 반환될 때 뮤텍스 잠금을 해제합니다.
	defer mutex.Unlock()

	// 이미 등록된 클라이언트가 있는지 확인
	if _, exists := ModbusClients[network.Code]; exists {
		log.Errorf("[pkg/communication/modbus/modbus.go] [NewModbusTCPClient()] 이미 '%s' 코드를 가진 모드버스 클라이언트 핸들러가 존재합니다", network.Code)
		return fmt.Errorf("[pkg/communication/modbus/modbus.go] [NewModbusTCPClient()] 이미 '%s' 코드를 가진 모드버스 클라이언트 핸들러가 존재합니다", network.Code)
	}

	log.Infof("[pkg/communication/modbus/modbus.go] [NewModbusTCPClient()] Modbus TCP 클라이언트 생성 시도: %s", network.Code)

	// Modbus TCP 클라이언트 핸들러 생성
	handler := modbus.NewTCPClientHandler(fmt.Sprintf("%s:%d", network.IP, network.Port))
	handler.Timeout = time.Duration(network.Timeout) * time.Millisecond
	handler.SlaveId = byte(network.SlaveID)

	// 서버에 연결 시도
	err := handler.Connect()
	if err != nil {
		log.Errorf("[pkg/communication/modbus/modbus.go] [NewModbusTCPClient()] Modbus 연결 실패: %s %v", network.Code, err)
		return err
	}

	// 연결 성공, 클라이언트 생성 및 저장
	client := modbus.NewClient(handler)
	ModbusClients[network.Code] = ModbusClientInfo{
		Client:  client,
		Handler: handler,
	}

	log.Infof("[pkg/communication/modbus/modbus.go] [NewModbusTCPClient()] Modbus 서버 연결 성공: %s", network.Code)
	return nil
}

func ReadModbusValue(networkCode string, tag config.Tag) (interface{}, error) {
	// 네트워크 코드를 사용하여 ModbusClientInfo 구조체 조회
	clientInfo, exists := ModbusClients[networkCode]
	if !exists {
		return nil, fmt.Errorf("[pkg/communication/modbus/modbus.go] [ReadModbusValue()] 클라이언트를 찾을 수 없습니다: %s", networkCode)
	}

	// 주소와 레지스터 타입 결정
	address, err := strconv.Atoi(tag.Address[1:]) // 맨 앞자리를 제외한 나머지 숫자를 주소로 사용
	if err != nil {
		return nil, fmt.Errorf("[pkg/communication/modbus/modbus.go] [ReadModbusValue()] address conversion error: %v", err)
	}
	regType := tag.Address[:1] // 맨 앞자리 숫자로 레지스터 타입 결정

	var results []byte

	switch regType {
	case "3": // Input Register
		results, err = clientInfo.Client.ReadInputRegisters(uint16(address-1), uint16(common.GetRegisterLength(tag.Type)))
	case "4": // Holding Register
		results, err = clientInfo.Client.ReadHoldingRegisters(uint16(address-1), uint16(common.GetRegisterLength(tag.Type)))
	default:
		return nil, fmt.Errorf("[pkg/communication/modbus/modbus.go] [ReadModbusValue()] unsupported address type: %s", regType)
	}

	if err != nil {
		return nil, err
	}

	// 결과값 변환
	value, convertErr := common.ConvertBytesToTagType(results, tag.Type)
	if convertErr != nil {
		return nil, convertErr
	}

	// 스케일링 적용 로직이 필요하면 여기에 추가
	if tag.Scaling {
		value = common.ApplyScaling(value, tag.Scale, tag.Offset)
	}

	return value, nil
}

func Reconnect(networkCode string) (bool, error) {
	mutex.Lock()
	defer mutex.Unlock()

	// 기존 클라이언트 및 핸들러 정보 제거
	delete(ModbusClients, networkCode)

	networkStruct, err := config.GetNetworkStruct(networkCode)
	if err != nil {
		log.Errorf("네트워크 구조체 조회 중 오류 발생: %v", err)
	}

	switch network := networkStruct.(type) {
	case *config.ModbusTCPNetwork:
		// ModbusTCPNetwork 구조체로 작업 수행
		fmt.Println("Modbus TCP 네트워크:", network)

		// 새로운 핸들러 생성
		handler := modbus.NewTCPClientHandler(fmt.Sprintf("%s:%d", network.IP, network.Port))
		handler.Timeout = time.Duration(network.Timeout) * time.Millisecond
		handler.SlaveId = byte(network.SlaveID)

		// 서버에 새로운 연결 시도
		err := handler.Connect()
		if err != nil {
			log.Errorf("[pkg/communication/modbus/modbus.go] [Reconnect()] Modbus 서버 연결 실패: %s", networkCode)
			return false, err
		}

		// 연결 성공, 새로운 클라이언트 생성 및 저장
		client := modbus.NewClient(handler)
		ModbusClients[networkCode] = ModbusClientInfo{
			Client:  client,
			Handler: handler,
		}
	}

	log.Infof("[pkg/communication/modbus/modbus.go] [Reconnect()] Modbus 서버 연결 성공: %s", networkCode)
	return true, nil
}

package modbus

import (
	"fmt"
	"github.com/goburrow/modbus"
	"iotedge-master/pkg/common/config"
	"iotedge-master/pkg/common/util/communication"
	"iotedge-master/pkg/common/util/convert"
	"iotedge-master/pkg/logger"
	"strconv"
	"time"
)

var log = logger.GetLogger()

type ModbusClient struct {
	Address                string
	Timeout                time.Duration
	SlaveID                byte
	handler                *modbus.TCPClientHandler
	isConnectionInProgress bool
}

// NewModbusClient ****************************************************************************
// ********** 기능		: ModbusClient 구조체의 새 인스턴스를 생성하고 반환
// ********** INPUT		: 없음
// ********** OUTPUT	: *ModbusClient
// ********** 비고		: ModbusClient 인스턴스를 초기화하지만 연결은 수행하지 않음
// ********************************************************************************************
func NewModbusClient() *ModbusClient {
	return &ModbusClient{}
}

// ConnectClient ******************************************************************************
// ********** 기능		: Modbus TCP 서버에 연결 시도
// ********** INPUT		: *config.ModbusTCPNetwork - 연결 설정 정보를 담고 있는 구조체 포인터
// ********** OUTPUT	: error - 연결 시도 중 발생한 오류
// ********** 비고		: 연결 설정에는 네트워크 IP, 포트, 타임아웃, 슬레이브 ID가 포함됨. 연결 중복 시도 방지.
// ********************************************************************************************
func (client *ModbusClient) ConnectClient(networkConfig *config.ModbusTCPNetwork) error {
	if client.isConnectionInProgress {
		msg := fmt.Sprintf("[pkg/modbus/modbus.go] [ConnectClient] %s 이전 연결 시도가 아직 진행 중입니다.", networkConfig.Name)
		logger.LogInfoWithThrottle(msg)
		return nil // 연결 시도 중인 경우 바로 반환
	}

	client.isConnectionInProgress = true
	defer func() {
		client.isConnectionInProgress = false
		log.Debug("[pkg/modbus/modbus.go] [ConnectClient] 연결 시도 플래그를 false로 설정")
	}()

	client.Address = fmt.Sprintf("%s:%d", networkConfig.IP, networkConfig.Port)
	client.Timeout = time.Duration(networkConfig.Timeout) * time.Second
	client.SlaveID = convert.IntToByte(networkConfig.SlaveID)

	client.handler = modbus.NewTCPClientHandler(client.Address)
	client.handler.Timeout = client.Timeout
	client.handler.SlaveId = client.SlaveID

	log.Debugf("[pkg/modbus/modbus.go] [ConnectClient] Modbus TCP 연결 시도 - 주소: %s, 포트: %d", networkConfig.IP, networkConfig.Port)
	err := client.handler.Connect()
	if err != nil {
		log.Errorf("[pkg/modbus/modbus.go] [ConnectClient] 모드버스 클라이언트 연결 실패 - [%s]: %v", client.Address, err)
		return err
	}

	log.Infof("[pkg/modbus/modbus.go] [ConnectClient] 모드버스 클라이언트 연결 성공 - [%s]", client.Address)
	return nil
}

// CloseClient ********************************************************************************
// ********** 기능		: Modbus TCP 서버 연결 해제
// ********** INPUT		: 없음
// ********** OUTPUT	: 없음
// ********** 비고		: handler가 nil이 아닌 경우 연결을 해제하고 로그를 기록
// ********************************************************************************************
func (client *ModbusClient) CloseClient() {
	if client.handler != nil {
		client.handler.Close()
		log.Debug("[pkg/modbus/modbus.go] [CloseClient] 모드버스 클라이언트 연결 종료")
	}
}

// ReadTagData ********************************************************************************
// ********** 기능		: 특정 태그에 대한 데이터를 읽음
// ********** INPUT		: config.Tag - 읽을 태그의 설정 정보
// ********** OUTPUT	: interface{}, error - 읽은 데이터와 발생한 오류
// ********** 비고		: 태그의 주소, 타입에 따라 적절한 Modbus 함수를 호출하여 데이터를 읽음
// ********************************************************************************************
func (client *ModbusClient) ReadTagData(tag config.Tag) (interface{}, error) {
	log.Debugf("[pkg/modbus/modbus.go] [ReadTagData] 태그 데이터 읽기 시작 - 태그명: %s", tag.Name)

	registerType := tag.Address[0]
	var startAddress uint16
	var baseAddress uint64
	var err error

	baseAddress, err = strconv.ParseUint(tag.Address[1:], 10, 16)
	if err != nil {
		logger.LogInfoWithThrottle("[pkg/modbus/modbus.go] [ReadTagData] 태그 주소 파싱 오류 - 태그명: %s, 오류: %v", tag.Name, err)
		return nil, err
	}

	startAddress = uint16(baseAddress - 1)
	quantity, err := communication.GetRegisterLength(tag.Type)
	if err != nil {
		logger.LogInfoWithThrottle("[pkg/modbus/modbus.go] [ReadTagData] 태그 길이 설정 오류 - 태그명: %s, 타입: %s, 오류: %v", tag.Name, tag.Type, err)
		return nil, err
	}

	var results []byte
	switch registerType {
	case '3':
		results, err = client.ReadInputRegisters(startAddress, quantity)
	case '4':
		results, err = client.ReadHoldingRegisters(startAddress, quantity)
	default:
		log.Errorf("[pkg/modbus/modbus.go] [ReadTagData] 지원하지 않는 레지스터 타입 - 태그명: %s, 타입: %c", tag.Name, registerType)
		return nil, nil
	}

	if err != nil {
		logger.LogInfoWithThrottle("[pkg/modbus/modbus.go] [ReadTagData] 태그 데이터 읽기 오류 - 태그명: %s, 오류: %v", tag.Name, err)
		return nil, err
	}

	convertedValue, err := communication.ConvertToType(results, tag.Type)
	if err != nil {
		logger.LogInfoWithThrottle("[pkg/modbus/modbus.go] [ReadTagData] 태그 데이터 변환 오류 - 태그명: %s, 오류: %v", tag.Name, err)
		return nil, err
	}

	scaledValue, err := communication.ApplyScaling(convertedValue, tag)
	if err != nil {
		logger.LogInfoWithThrottle("[pkg/modbus/modbus.go] [ReadTagData] 태그 데이터 스케일링 오류 - 태그명: %s, 오류: %v", tag.Name, err)
		return nil, err
	}

	log.Infof("[pkg/modbus/modbus.go] [ReadTagData] 태그 데이터 읽기 완료 - 태그명: %s, 값: %v", tag.Name, scaledValue)
	return scaledValue, nil
}

// ReadHoldingRegisters ***********************************************************************
// ********** 기능		: Holding Registers에서 데이터 읽기
// ********** INPUT		: startAddress uint16 - 시작 주소, quantity uint16 - 읽을 레지스터의 수
// ********** OUTPUT	: []byte, error - 읽은 데이터와 발생한 오류
// ********** 비고		: Modbus 함수 0x03(Read Holding Registers)를 사용하여 데이터 읽기
// ********************************************************************************************
func (client *ModbusClient) ReadHoldingRegisters(startAddress, quantity uint16) ([]byte, error) {
	log.Debugf("[ReadHoldingRegisters] 시작 - 시작 주소: %d, 수량: %d", startAddress, quantity)
	mbClient := modbus.NewClient(client.handler)
	results, err := mbClient.ReadHoldingRegisters(startAddress, quantity)
	if err != nil {
		log.Errorf("[ReadHoldingRegisters] 읽기 오류 - 시작 주소: %d, 수량: %d, 오류: %v", startAddress, quantity, err)
		return nil, err
	}
	log.Debugf("[ReadHoldingRegisters] 성공 - 시작 주소: %d, 수량: %d", startAddress, quantity)
	return results, nil
}

// ReadInputRegisters *************************************************************************
// ********** 기능		: Input Registers에서 데이터 읽기
// ********** INPUT		: startAddress uint16 - 시작 주소, quantity uint16 - 읽을 레지스터의 수
// ********** OUTPUT	: []byte, error - 읽은 데이터와 발생한 오류
// ********** 비고		: Modbus 함수 0x04(Read Input Registers)를 사용하여 데이터 읽기
// ********************************************************************************************
func (client *ModbusClient) ReadInputRegisters(startAddress, quantity uint16) ([]byte, error) {
	log.Debugf("[ReadInputRegisters] 시작 - 시작 주소: %d, 수량: %d", startAddress, quantity)
	mbClient := modbus.NewClient(client.handler)
	results, err := mbClient.ReadInputRegisters(startAddress, quantity)
	if err != nil {
		log.Errorf("[ReadInputRegisters] 읽기 오류 - 시작 주소: %d, 수량: %d, 오류: %v", startAddress, quantity, err)
		return nil, err
	}
	log.Debugf("[ReadInputRegisters] 성공 - 시작 주소: %d, 수량: %d", startAddress, quantity)
	return results, nil
}

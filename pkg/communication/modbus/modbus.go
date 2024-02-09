package modbus

import (
	"fmt"
	"github.com/goburrow/modbus"
	"iotedge-master/pkg/common/communication"
	"iotedge-master/pkg/common/util/convert"
	"iotedge-master/pkg/config"
	"log"
	"strconv"
	"time"
)

type ModbusClient struct {
	Address string
	Timeout time.Duration
	SlaveID byte
	handler *modbus.TCPClientHandler
}

func NewModbusClient() *ModbusClient {
	return &ModbusClient{}
}

func (client *ModbusClient) ConnectClient(networkConfig *config.ModbusTCPNetwork) error {
	client.Address = fmt.Sprintf("%s:%d", networkConfig.IP, networkConfig.Port)
	client.Timeout = time.Duration(networkConfig.Timeout) * time.Second
	client.SlaveID = convert.IntToByte(networkConfig.SlaveID)

	client.handler = modbus.NewTCPClientHandler(client.Address)
	client.handler.Timeout = client.Timeout
	client.handler.SlaveId = client.SlaveID

	err := client.handler.Connect()
	if err != nil {
		log.Printf("Failed to connect to Modbus server at %s: %v", client.Address, err)
		return err
	}
	return nil
}

func (client *ModbusClient) CloseClient() {
	if client.handler != nil {
		client.handler.Close()
	}
}

func (client *ModbusClient) ReadTagData(tag config.Tag) (interface{}, error) {
	registerType := tag.Address[0]

	var startAddress uint16
	var baseAddress uint64
	var err error

	baseAddress, err = strconv.ParseUint(tag.Address[1:], 10, 16)
	if err != nil {
		log.Printf("Error parsing address for tag %s: %v", tag.Name, err)
		return nil, err
	}

	startAddress = uint16(baseAddress - 1)

	/*switch registerType {
	case '4':
		baseAddress, err = strconv.ParseUint(tag.Address[1:], 10, 16)
		if err != nil {
			log.Printf("Error parsing address for tag %s: %v", tag.Name, err)
			return nil, err
		}

		startAddress = uint16(baseAddress - 1)
	case '3':
		baseAddress, err = strconv.ParseUint(tag.Address[1:], 10, 16)
		if err != nil {
			log.Printf("Error parsing address for tag %s: %v", tag.Name, err)
			return nil, err
		}

		startAddress = uint16(baseAddress - 1)
	default:
		return nil, fmt.Errorf("unsupported register type '%c' for tag %s", registerType, tag.Name)
	}*/

	// 데이터 타입에 따라 읽을 레지스터의 수 결정
	quantity, err := communication.GetRegisterLength(tag.Type)
	if err != nil {
		log.Printf("Error determining quantity for tag %s with type %s: %v", tag.Name, tag.Type, err)
		return nil, err
	}

	var results []byte
	switch registerType {
	case '3': // Input Registers
		results, err = client.ReadInputRegisters(startAddress, quantity)
	case '4': // Holding Registers
		results, err = client.ReadHoldingRegisters(startAddress, quantity)
	}

	if err != nil {
		log.Printf("Error reading data for tag %s: %v", tag.Name, err)
		return nil, err
	}

	// 데이터 변환
	convertedValue, err := communication.ConvertToType(results, tag.Type)
	if err != nil {
		log.Printf("Error converting data for tag %s: %v", tag.Name, err)
		return nil, err
	}

	// fmt.Printf("Tag - Name: %s, Code: %s, Device: %s, Address: %s, Value: %v\n", tag.Name, tag.Code, tag.Device, tag.Address, convertedValue)

	// 스케일링 적용
	scaledValue, err := communication.ApplyScaling(convertedValue, tag)
	if err != nil {
		log.Printf("Error applying scaling for tag %s: %v", tag.Name, err)
		return nil, err
	}

	// fmt.Printf("Tag - Name: %s, Code: %s, Device: %s, Address: %s, Scaled Value: %v\n", tag.Name, tag.Code, tag.Device, tag.Address, scaledValue)

	// 필요한 경우 여기에서 further processing을 수행할 수 있습니다.
	return scaledValue, nil
}

// ReadHoldingRegisters는 주어진 시작 주소에서부터 지정된 수의 holding 레지스터를 읽습니다.
func (client *ModbusClient) ReadHoldingRegisters(startAddress, quantity uint16) ([]byte, error) {
	mbClient := modbus.NewClient(client.handler)
	return mbClient.ReadHoldingRegisters(startAddress, quantity)
}

// ReadInputRegisters는 주어진 시작 주소에서부터 지정된 수의 input 레지스터를 읽습니다.
func (client *ModbusClient) ReadInputRegisters(startAddress, quantity uint16) ([]byte, error) {
	mbClient := modbus.NewClient(client.handler)
	return mbClient.ReadInputRegisters(startAddress, quantity)
}

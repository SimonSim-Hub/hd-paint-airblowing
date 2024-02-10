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

	convertedValue, err := communication.ConvertToType(results, tag.Type)
	if err != nil {
		log.Printf("Error converting data for tag %s: %v", tag.Name, err)
		return nil, err
	}

	scaledValue, err := communication.ApplyScaling(convertedValue, tag)
	if err != nil {
		log.Printf("Error applying scaling for tag %s: %v", tag.Name, err)
		return nil, err
	}

	return scaledValue, nil
}

func (client *ModbusClient) ReadHoldingRegisters(startAddress, quantity uint16) ([]byte, error) {
	mbClient := modbus.NewClient(client.handler)
	return mbClient.ReadHoldingRegisters(startAddress, quantity)
}

func (client *ModbusClient) ReadInputRegisters(startAddress, quantity uint16) ([]byte, error) {
	mbClient := modbus.NewClient(client.handler)
	return mbClient.ReadInputRegisters(startAddress, quantity)
}

package workers

import (
	"iotedge-master/pkg/common/globals/deviceInfo"
	"iotedge-master/pkg/config"
	"iotedge-master/pkg/database/postgreSQL"
	"iotedge-master/pkg/logger"
)

type TagDataDBInsertRequest struct {
	Tag         config.Tag
	ScaledValue interface{}
	Otime       string
}

var (
	TagDataDBInsertQueue = make(chan TagDataDBInsertRequest, 10000)
)

func InitTagDataDBInsertDBWorkers() {
	for i := 0; i < 5; i++ {
		go TagDataDBInsertDBWorker()
	}
}

func TagDataDBInsertDBWorker() {
	for request := range TagDataDBInsertQueue {
		DBInsertTagDataToDatabase(request.Tag, request.ScaledValue, request.Otime)
	}
}

func DBInsertTagDataToDatabase(tag config.Tag, newValue interface{}, otime string) {
	dbConfig := postgreSQL.DBConfig{
		Host:     "127.0.0.1",
		Port:     "5432",
		User:     "postgres",
		Password: "welcome1!",
		DBName:   "postgres",
	}

	db := postgreSQL.NewDBClient(dbConfig)

	logger.LogInfoWithThrottle("[%s] DB에 데이터 저장 중.", tag.Name)

	_, err := db.Exec("INSERT INTO sensor_data_tt (otime, mac, name, value) VALUES ($1, $2, $3, $4)", otime, deviceInfo.MACAddress, tag.Name, newValue)
	if err != nil {
		log.Printf("Failed to insert data: %v", err)
		return
	}

	postgreSQL.CloseDBClient(db)
}

package workers

import (
	"iotedge-master/pkg/config"
	"iotedge-master/pkg/database/postgreSQL"
	"log"
)

type TagDataDBInsertRequest struct {
	Tag         config.Tag
	ScaledValue interface{}
	Otime       string
}

var (
	TagDataDBInsertQueue = make(chan TagDataDBInsertRequest, 10000)
)

// InitTagDataDBInsertDBWorkers initializes the worker queue for saving tag data to the database.
func InitTagDataDBInsertDBWorkers() {
	for i := 0; i < 5; i++ {
		go TagDataDBInsertDBWorker()
	}
}

// TagDataDBInsertDBWorker processes data from its own queue and DBInserts it to the database.
func TagDataDBInsertDBWorker() {
	for request := range TagDataDBInsertQueue {
		DBInsertTagDataToDatabase(request.Tag, request.ScaledValue, request.Otime)
	}
}

// DBInsertTagDataToDatabase DBInserts the given tag data to the database and then closes the database connection.
func DBInsertTagDataToDatabase(tag config.Tag, newValue interface{}, otime string) {
	dbConfig := postgreSQL.DBConfig{
		Host:     "127.0.0.1",
		Port:     "5432",
		User:     "postgres",
		Password: "welcome1!",
		DBName:   "postgres",
	}

	db := postgreSQL.NewDBClient(dbConfig)

	_, err := db.Exec("INSERT INTO sensor_data_ft (name, value, otime) VALUES ($1, $2, $3)", tag.Name, newValue, otime)
	if err != nil {
		log.Printf("Failed to insert data: %v", err)
		return
	}

	postgreSQL.CloseDBClient(db)
}

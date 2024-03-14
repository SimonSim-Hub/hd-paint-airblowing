// monitoring.go
package monitoring

import (
	"database/sql"
	"iotedge-master/pkg/common/config"
	"iotedge-master/pkg/database/postgreSQL"
	"time"
)

var (
	TagDataDBInsertQueue chan TagDataDBInsertRequest
	db                   *sql.DB
)

func init() {
	// DB 클라이언트 및 큐 초기화
	dbConfig := postgreSQL.DBConfig{
		Host:     "127.0.0.1",
		Port:     "5432",
		User:     "postgres",
		Password: "welcome1!",
		DBName:   "postgres",
	}
	var err error
	db, err = postgreSQL.NewDBClient(dbConfig)
	if err != nil {
		log.Fatalf("Failed to initialize database client: %v", err)
	}

	TagDataDBInsertQueue = make(chan TagDataDBInsertRequest, 10000)
}

type TagDataDBInsertRequest struct {
	Tag         config.Tag
	ScaledValue interface{}
	Otime       string
}

func InitTagDataDBInsertDBWorkers(size int) {
	for i := 0; i < size; i++ {
		go TagDataDBInsertDBWorker()
	}
}

func TagDataDBInsertDBWorker() {
	batchSize := 100
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	var batch []TagDataDBInsertRequest

	for {
		select {
		case request := <-TagDataDBInsertQueue:
			batch = append(batch, request)
			if len(batch) >= batchSize {
				DBInsertTagDataToDatabaseBatch(batch)
				batch = []TagDataDBInsertRequest{} // Clear the batch
			}
		case <-ticker.C:
			if len(batch) > 0 {
				DBInsertTagDataToDatabaseBatch(batch)
				batch = []TagDataDBInsertRequest{} // Clear the batch
			}
		}
	}
}

func DBInsertTagDataToDatabaseBatch(requests []TagDataDBInsertRequest) {
	if len(requests) == 0 {
		return
	}

	// 트랜잭션 시작
	tx, err := db.Begin()
	if err != nil {
		log.Errorf("Failed to begin transaction: %v", err)
		return
	}

	stmt, err := tx.Prepare("INSERT INTO sensor_data_tt (otime, mac, name, value) VALUES ($1, $2, $3, $4)")
	if err != nil {
		log.Errorf("Failed to prepare statement: %v", err)
		// 트랜잭션 롤백
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			log.Errorf("Failed to rollback transaction: %v", rollbackErr)
		}
		return
	}
	defer stmt.Close()

	for _, request := range requests {
		_, err := stmt.Exec(request.Otime, config.MACAddress, request.Tag.Name, request.ScaledValue)
		if err != nil {
			log.Errorf("Failed to execute statement: %v", err)
			// 트랜잭션 롤백
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				log.Errorf("Failed to rollback transaction: %v", rollbackErr)
			}
			return
		}
	}

	// 트랜잭션 커밋
	if err := tx.Commit(); err != nil {
		log.Errorf("Failed to commit transaction: %v", err)
		return
	}
}

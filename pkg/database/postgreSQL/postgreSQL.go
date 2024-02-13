package postgreSQL

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"iotedge-master/pkg/logger"
)

var log = logger.GetLogger()

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

func NewDBClient(dbConfig DBConfig) *sql.DB {
	connectionString := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbConfig.Host, dbConfig.Port, dbConfig.User, dbConfig.Password, dbConfig.DBName)

	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		log.Errorf("[pkg/database/postgreSQL/postgreSQL.go] [NewDBClient()] 데이터베이스 연결 오류: %v", err)
	}

	// 연결 상태 확인
	if err = db.Ping(); err != nil {
		log.Errorf("[pkg/database/postgreSQL/postgreSQL.go] [NewDBClient()] 데이터베이스 핑테스트 오류: %v", err)
	}

	return db
}

func CloseDBClient(db *sql.DB) {
	if err := db.Close(); err != nil {
		log.Errorf("[pkg/database/postgreSQL/postgreSQL.go] [CloseDBClient()] 데이터베이스 연결 해제 오류: %v", err)
	}
}

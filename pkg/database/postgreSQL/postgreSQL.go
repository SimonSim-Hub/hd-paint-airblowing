package postgreSQL

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"log"
)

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
		log.Fatalf("Failed to open database: %s", err)
	}

	// 연결 상태 확인
	if err = db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %s", err)
	}

	return db
}

func CloseDBClient(db *sql.DB) {
	if err := db.Close(); err != nil {
		log.Printf("Failed to close database connection: %v", err)
	}
}

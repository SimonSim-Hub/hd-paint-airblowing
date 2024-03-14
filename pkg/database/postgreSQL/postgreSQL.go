// postgreSQL.go
package postgreSQL

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq" // PostgreSQL 드라이버 임포트
	"time"
)

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

// NewDBClient 함수는 주어진 DBConfig를 사용하여 데이터베이스 클라이언트를 생성하고 초기화합니다.
func NewDBClient(dbConfig DBConfig) (*sql.DB, error) {
	connectionString := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbConfig.Host, dbConfig.Port, dbConfig.User, dbConfig.Password, dbConfig.DBName)

	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}

	// 커넥션 풀 설정
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	return db, nil
}

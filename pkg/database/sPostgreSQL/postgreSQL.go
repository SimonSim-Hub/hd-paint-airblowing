package sPostgreSQL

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
	SSLMode  string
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

func CreateTable(config DBConfig, tableName string, queryString string) (*sql.DB, error) {
	// 데이터베이스 연결 문자열 생성
	connStr := fmt.Sprintf("host=%s port=%s user=%s dbname=%s sslmode=%s password=%s",
		config.Host, config.Port, config.User, config.DBName, config.SSLMode, config.Password)

	// 데이터베이스 연결
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("데이터베이스 연결 실패: %v", err)
	}

	// 테이블 존재 여부 확인 및 생성
	err = checkAndCreateTable(db, tableName, queryString)
	if err != nil {
		db.Close() // 테이블 생성 실패 시 연결 닫기
		return nil, fmt.Errorf("데이터베이스 테이블 확인/생성 실패: %v", err)
	}

	return db, nil
}

func checkAndCreateTable(db *sql.DB, tableName string, queryString string) error {
	var exists sql.NullString
	query := fmt.Sprintf("SELECT to_regclass('public.%s');", tableName)
	err := db.QueryRow(query).Scan(&exists)
	if err != nil {
		return fmt.Errorf("테이블이 존재하는지 확인하는 동안 오류가 발생했습니다.: %v", err)
	}

	// 테이블이 이미 존재하면 아무것도 하지 않음
	if exists.Valid && exists.String == tableName {
		return nil
	}

	// 테이블 생성 쿼리 실행
	_, err = db.Exec(queryString)
	if err != nil {
		return fmt.Errorf("테이블을 만드는 중 오류가 발생했습니다. '%s': %v", tableName, err)
	}

	return nil
}

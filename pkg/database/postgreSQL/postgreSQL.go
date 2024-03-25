// postgreSQL.go
package postgreSQL

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq" // PostgreSQL 드라이버 임포트
	"iotedge-master/pkg/common/systemLog"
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

func CreateTableIfNotExists(db *sql.DB, tableName string) {
	// 지정된 테이블 구조로 테이블 생성 SQL 문 수정
	createTableSQL := fmt.Sprintf(`
    CREATE TABLE IF NOT EXISTS public.%s
    (
        otime timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
        site_code character varying COLLATE pg_catalog."default",
        site_name character varying COLLATE pg_catalog."default",
        mac character varying COLLATE pg_catalog."default",
        code character varying COLLATE pg_catalog."default",
        name character varying COLLATE pg_catalog."default",
        value character varying COLLATE pg_catalog."default"
    );`, tableName)

	if _, err := db.Exec(createTableSQL); err != nil {
		systemLog.Errorf("[pkg/database/postgreSQL/postgreSQL.go] [CreateTableIfNotExists()] 테이블을 생성하지 못했습니다. '%s': %v", tableName, err)
	} else {
		systemLog.Infof("[pkg/database/postgreSQL/postgreSQL.go] [CreateTableIfNotExists()] Table '%s' 생성되었거나 이미 존재합니다.", tableName)
	}
}

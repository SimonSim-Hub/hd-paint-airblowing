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

// NewDBClient ********************************************************************************
// ********** 기능		: PostgreSQL 데이터베이스 클라이언트 생성
// ********** INPUT		: dbConfig DBConfig - 데이터베이스 연결 설정
// ********** OUTPUT	: *sql.DB - 생성된 데이터베이스 클라이언트
// ********** 비고		: 지정된 설정을 사용하여 PostgreSQL 데이터베이스에 연결을 시도하고 클라이언트 인스턴스를 반환
// ********************************************************************************************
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

// CloseDBClient ******************************************************************************
// ********** 기능		: PostgreSQL 데이터베이스 클라이언트 연결 해제
// ********** INPUT		: db *sql.DB - 해제할 데이터베이스 클라이언트
// ********** OUTPUT	: 없음
// ********** 비고		: 데이터베이스 클라이언트의 연결을 안전하게 해제. 오류 발생 시 로그 기록
// ********************************************************************************************
func CloseDBClient(db *sql.DB) {
	if err := db.Close(); err != nil {
		log.Errorf("[pkg/database/postgreSQL/postgreSQL.go] [CloseDBClient()] 데이터베이스 연결 해제 오류: %v", err)
	}
}

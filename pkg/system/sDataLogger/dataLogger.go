package sDataLogger

import (
	"database/sql"
	"fmt"
	"iotedge-master/pkg/common/sConfig"
	"iotedge-master/pkg/common/sSystemLog"
	"iotedge-master/pkg/common/sUtil/convert"
	timeUtil "iotedge-master/pkg/common/sUtil/time"
	"iotedge-master/pkg/database/sPostgreSQL"
	"iotedge-master/pkg/workers/common"
	"sync"
	"time"
)

var (
	siteCode       string
	siteName       string
	macAddress     string
	rwMu           sync.RWMutex
	previousValues = make(map[string]interface{})
)

type BatchData struct {
	TagCode string
	TagName string
	Value   interface{}
}

// InitializeDataLogging ************************************************************************
// 기능     : 데이터 로깅 프로세스를 초기화합니다.
// 입력     : 없음
// 출력     : 없음
// 비고     : 시스템 시작 시 호출되어 전역 로거 구성을 설정하고, 필요한 데이터베이스 연결을 초기화합니다.
// **********************************************************************************************
func InitializeDataLogging() {
	sSystemLog.Infof("[pkg/system/sDataLogger/sDataLogger.go] [InitializeDataLogging()] 데이터 로깅 프로세스를 초기화합니다.")
	siteStruct := sConfig.GetSiteStruct()
	siteCode = siteStruct.Code
	siteName = siteStruct.Name
	macAddress = sConfig.GetMACAddress()

	initializeLoggerConnections()
}

// initializeLoggerConnections ******************************************************************
// 기능     : 데이터베이스 연결을 초기화합니다.
// 입력     : 없음
// 출력     : 없음
// 비고     : 각 로거 구성에 대해 데이터베이스 연결을 설정하고, 필요한 테이블이 존재하지 않는 경우 생성합니다.
// **********************************************************************************************
func initializeLoggerConnections() {
	sSystemLog.Infof("[pkg/system/sDataLogger/sDataLogger.go] [initializeLoggerConnections()] 데이터베이스 연결을 초기화 중입니다...")
	dbConnections := make(map[string]*sql.DB)

	for _, logger := range sConfig.GlobalConfig.LoggerMaster {
		rwMu.RLock() // 각 로거 설정 읽기 직전에만 잠금
		if !logger.Enabled {
			sSystemLog.Debugf("[pkg/system/sDataLogger/sDataLogger.go] [initializeLoggerConnections()] 로거 '%s'가 비활성화되었습니다. 건너뜁니다.", logger.Name)
			rwMu.RUnlock()
			continue
		}
		rwMu.RUnlock()

		var db *sql.DB
		var err error
		dbConfig := sPostgreSQL.DBConfig{
			Host:     logger.Server,
			Port:     logger.Port,
			User:     logger.ID,
			Password: logger.Password,
			DBName:   logger.Database,
			SSLMode:  logger.SSLMode,
		}
		tableName := logger.Table
		queryString := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS public.%s
            (
                otime timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
                site_code character varying COLLATE pg_catalog."default",
                site_name character varying COLLATE pg_catalog."default",
                mac character varying COLLATE pg_catalog."default",
                code character varying COLLATE pg_catalog."default",
                name character varying COLLATE pg_catalog."default",
                value character varying COLLATE pg_catalog."default"
            );`, tableName)

		// 무한 재시도 로직
		for {
			db, err = sPostgreSQL.CreateTable(dbConfig, tableName, queryString)
			if err == nil {
				sSystemLog.Infof("[pkg/system/sDataLogger/sDataLogger.go] [initializeLoggerConnections()] PostgreSQL 데이터베이스 연결 성공: %s", logger.Name)
				break // 연결 성공 시 무한 루프 탈출
			}
			sSystemLog.Errorf("[pkg/system/sDataLogger/sDataLogger.go] [initializeLoggerConnections()] PostgreSQL 데이터베이스 연결 실패: %s, 재시도 중... 오류: %v", logger.Name, err)
			// fmt.Println("[pkg/system/sDataLogger/sDataLogger.go] [initializeLoggerConnections()] PostgreSQL 데이터베이스 연결 실패")
			time.Sleep(30 * time.Second) // 30초 대기 후 재시도
		}

		if db != nil {
			dbConnections[logger.Code] = db
			handleLoggerMaster(logger, dbConnections)
		}
	}

	sSystemLog.Infof("[pkg/system/sDataLogger/sDataLogger.go] [initializeLoggerConnections()] 모든 데이터베이스 연결 초기화 완료.")
}

// handleLoggerMaster ****************************************************************************
// 기능     : 로거 모드에 따라 적절한 로깅 핸들러를 호출합니다.
// 입력     : logger sConfig.LoggerMaster - 로거 마스터 구성, dbConnections map[string]*sql.DB - 로거별 데이터베이스 연결
// 출력     : 없음
// 비고     : 'Periodic' 모드와 'ValueChanged' 모드를 처리합니다. 지원되지 않는 모드에 대해서는 경고 로그를 출력합니다.
// **********************************************************************************************
func handleLoggerMaster(logger sConfig.LoggerMaster, dbConnections map[string]*sql.DB) {
	db := dbConnections[logger.Code]
	if db == nil {
		sSystemLog.Errorf("[pkg/system/sDataLogger/sDataLogger.go] [handleLoggerMaster()] 로거 '%s'에 대한 데이터베이스 연결이 없습니다.", logger.Name)
	}
	sSystemLog.Infof("[pkg/system/sDataLogger/sDataLogger.go] [handleLoggerMaster()] 로거 '%s' 처리를 시작합니다. 모드: %s", logger.Name, logger.Mode)

	switch logger.Mode {
	case "Periodic":
		handlePeriodicLogging(db, logger)
	case "ValueChanged":
		handleValueChangedLogging(db, logger)
	default:
		sSystemLog.Errorf("[pkg/system/sDataLogger/sDataLogger.go] [handleLoggerMaster()] 로거 '%s'의 모드 '%s'는 지원되지 않습니다.", logger.Name, logger.Mode)
	}
}

// handlePeriodicLogging ************************************************************************
// 기능     : 주기적 로깅을 수행합니다.
// 입력     : db *sql.DB - 데이터베이스 연결, logger sConfig.LoggerMaster - 로거 구성
// 출력     : 없음
// 비고     : 설정된 주기마다 데이터를 수집하고 데이터베이스에 삽입합니다.
// **********************************************************************************************
func handlePeriodicLogging(db *sql.DB, logger sConfig.LoggerMaster) {
	ticker := time.NewTicker(time.Duration(logger.Interval) * time.Millisecond)

	go func() {
		for range ticker.C {
			oTime := timeUtil.GetCurrentTimeAsString()

			// 데이터 수집 로직 시작
			rwMu.RLock()
			var batch []BatchData
			for _, listItem := range sConfig.GlobalConfig.LoggerList {
				for _, loggerItem := range sConfig.GlobalConfig.LoggerMaster {
					if loggerItem.Code == logger.Code {
						if loggerItem.Enabled {
							if listItem.ParentCode == logger.Code {
								value, exists := common.GetCurrentTagValueByCode(listItem.TagCode)
								if !exists {
									sSystemLog.Debugf("[pkg/system/sDataLogger/sDataLogger.go] [handlePeriodicLogging()] 태그 '%s'의 값을 찾을 수 없습니다.", listItem.TagCode)
									continue
								}

								tag, found := sConfig.GetTagByCode(listItem.TagCode)
								if !found {
									sSystemLog.Errorf("[pkg/system/sDataLogger/sDataLogger.go] [handlePeriodicLogging()] 태그 '%s'에 해당하는 태그 정보를 찾을 수 없습니다.", listItem.TagCode)
									continue
								}

								batchData := BatchData{
									TagCode: listItem.TagCode,
									TagName: tag.Name,
									Value:   value,
								}
								batch = append(batch, batchData)
							}
						}
					}
				}
			}

			parentLoggerCount := 0

			for _, l := range sConfig.GlobalConfig.LoggerList {
				if l.ParentCode == logger.Code {
					parentLoggerCount++
				}
			}
			rwMu.RUnlock()

			if len(batch) >= parentLoggerCount {
				sSystemLog.Debugf("[pkg/system/sDataLogger/sDataLogger.go] [handlePeriodicLogging()] '%s' 로거에 대해 %d개의 데이터를 수집했습니다. 배치 삽입을 시작합니다.", logger.Name, len(batch))
				insertBatchData(db, logger.Table, oTime, batch, logger.Type)
			} else {
				sSystemLog.Debugf("[pkg/system/sDataLogger/sDataLogger.go] [handlePeriodicLogging()] '%s' 로거에 대한 데이터 수집 결과, 삽입할 데이터가 없습니다.", logger.Name)
			}
		}
	}()
	sSystemLog.Infof("[pkg/system/sDataLogger/sDataLogger.go] [handlePeriodicLogging()] 주기적 로깅 종료: %s", logger.Name)
}

// handleValueChangedLogging ********************************************************************
// 기능     : 값 변경 시 로깅을 수행합니다.
// 입력     : db *sql.DB - 데이터베이스 연결, logger sConfig.LoggerMaster - 로거 구성
// 출력     : 없음
// 비고     : 태그 값이 변경될 때마다 데이터를 수집하고 데이터베이스에 삽입합니다.
// **********************************************************************************************
func handleValueChangedLogging(db *sql.DB, logger sConfig.LoggerMaster) {
	sSystemLog.Infof("[pkg/system/sDataLogger/sDataLogger.go] [handleValueChangedLogging()] 값 변경 감지 로깅 시작: %s", logger.Name)
	checkInterval := 200 * time.Millisecond

	go func() {
		for {
			time.Sleep(checkInterval)
			oTime := timeUtil.GetCurrentTimeAsString()
			var batch []BatchData

			rwMu.Lock() // 값 비교 및 업데이트를 위해 쓰기 잠금 사용
			for _, list := range sConfig.GlobalConfig.LoggerList {
				if list.ParentCode != logger.Code {
					continue
				}

				currentValue, exists := common.GetCurrentTagValueByCode(list.TagCode)
				if !exists || currentValue == nil {
					continue // 현재 값이 없는 경우도 저장하지 않음
				}

				// previousValues 맵을 사용하여 이전 값을 저장 및 비교
				previousValue, exists := previousValues[list.TagCode]
				// previousValue가 nil이 아니고, 값이 변경되었을 때만 저장
				if exists && previousValue != nil && previousValue != currentValue {

					tag, tagFound := sConfig.GetTagByCode(list.TagCode)
					if !tagFound {
						continue
					}

					batch = append(batch, BatchData{TagCode: list.TagCode, TagName: tag.Name, Value: currentValue})
					previousValues[list.TagCode] = currentValue // 이전 값 업데이트
				} else if !exists {
					previousValues[list.TagCode] = currentValue
				}
			}
			rwMu.Unlock() // 잠금 해제

			if len(batch) > 0 {
				insertBatchData(db, logger.Table, oTime, batch, logger.Type)
			}
		}
	}()
}

// insertBatchData ******************************************************************************
// 기능     : 배치 데이터를 데이터베이스에 삽입합니다.
// 입력     : db *sql.DB - 데이터베이스 연결, table string - 데이터를 삽입할 테이블 이름, oTime string - 삽입 시간,
//
//	batch []BatchData - 삽입할 데이터 배치, dbType string - 데이터베이스 유형
//
// 출력     : 없음
// 비고     : 삽입 실패 시 트랜잭션을 롤백합니다. 성공적으로 데이터를 삽입하면 해당 정보를 로깅합니다.
// **********************************************************************************************
func insertBatchData(db *sql.DB, table string, oTime string, batch []BatchData, dbType string) {
	switch dbType {
	case "PostgreSQL":
		tx, err := db.Begin()
		if err != nil {
			errString := err.Error() // err을 string으로 변환
			sSystemLog.Errorf("[pkg/system/sDataLogger/sDataLogger.go] [insertBatchData()] 트랜잭선 실패: %v", errString)
			return
		}

		stmt, err := tx.Prepare(fmt.Sprintf("INSERT INTO %s (otime, site_code, site_name, mac, code, name, value) VALUES ($1, $2, $3, $4, $5, $6, $7)", table))
		if err != nil {
			sSystemLog.Errorf("[pkg/system/sDataLogger/sDataLogger.go] [insertBatchData()] SQL 문법 오류: %v", err)
			tx.Rollback()
			return
		}
		defer stmt.Close()

		for _, data := range batch {
			// fmt.Printf("OTIME : %s    TAG_NAME : %s    VALUE : %s\n", oTime, data.TagName, convert.CleanInterface(data.Value))
			_, err := stmt.Exec(oTime, siteCode, siteName, macAddress, data.TagCode, data.TagName, convert.CleanInterface(data.Value))
			if err != nil {
				sSystemLog.Errorf("[pkg/system/sDataLogger/sDataLogger.go] [insertBatchData()] 배치 저장을 실행하지 못했습니다: %v", err)
				tx.Rollback()
				return
			}
		}

		if err := tx.Commit(); err != nil {
			sSystemLog.Errorf("[pkg/system/sDataLogger/sDataLogger.go] [insertBatchData()] 트랜잭션을 커밋하지 못했습니다: %v", err)
		} else {
			sSystemLog.Debugf("[pkg/system/sDataLogger/sDataLogger.go] [insertBatchData()] 배치 데이터가 테이블에 성공적으로 삽입됨 '%s'. Batch size: %d", table, len(batch))
		}
	case "MSSQL":
		// MSSQL 연결 로직 (예시로는 포함되지 않음)
	default:
		sSystemLog.Warnf("[pkg/system/sDataLogger/sDataLogger.go] [insertBatchData()] 지원하지 않는 데이터베이스 유형: %s", dbType)
	}

}

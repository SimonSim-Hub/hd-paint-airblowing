package sDataLogger

import (
	"database/sql"
	"fmt"
	"iotedge-master/pkg/common/sConfig"
	"iotedge-master/pkg/common/sSystemLog"
	"iotedge-master/pkg/common/sUtil/convert"
	timeUtil "iotedge-master/pkg/common/sUtil/time"
	"iotedge-master/pkg/communication/sCommon"
	"iotedge-master/pkg/database/sPostgreSQL"
	"sync"
	"time"
)

var (
	rwMu           sync.RWMutex
	previousValues = make(map[string]interface{})

	configMutex sync.RWMutex
)

type BatchData struct {
	TagCode string
	TagName string
	Value   interface{}
}

// InitializeDataLogging 데이터 로깅 프로세스를 초기화합니다.
func InitDataLogging() {
	sSystemLog.Infof("데이터 로깅 프로세스를 초기화합니다.")

	configMutex.RLock()
	siteConfig, err := sConfig.ReadSiteConfig()
	if err != nil {
		sSystemLog.Errorf("설정 파일 읽기 실패: %v", err)
		configMutex.RUnlock()
		return
	}

	macAddress, err := sConfig.GetMacAddress()
	if err != nil {
		sSystemLog.Errorf("MAC 주소 가져오기 실패: %v", err)
		return
	}

	initLoggerConnections(siteConfig, macAddress)
}

// initializeLoggerConnections 데이터베이스 연결을 초기화합니다.
func initLoggerConnections(siteConfig *sConfig.SiteConfig, macAddress string) {
	sSystemLog.Infof("데이터베이스 연결을 초기화 중입니다...")
	dbConnections := make(map[string]*sql.DB)

	// LoggerMaster 설정 파일에서 로거 마스터 목록을 읽어옵니다.
	loggerMasters, err := sConfig.ReadLoggerMasterConfig("config/system/dataLogger/loggerMaster.json")
	if err != nil {
		sSystemLog.Errorf("LoggerMaster 설정 파일 읽기 실패: %v", err)
		return
	}

	for _, loggerMaster := range loggerMasters {
		if !loggerMaster.Enabled {
			sSystemLog.Debugf("로거 '%s'가 비활성화되었습니다. 건너뜁니다.", loggerMaster.Name)
			continue
		}

		var db *sql.DB
		dbConfig := sPostgreSQL.DBConfig{
			Host:     loggerMaster.Server,
			Port:     loggerMaster.Port,
			User:     loggerMaster.ID,
			Password: loggerMaster.Password,
			DBName:   loggerMaster.Database,
			SSLMode:  loggerMaster.SSLMode,
		}
		tableName := loggerMaster.Table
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
				sSystemLog.Infof("PostgreSQL 데이터베이스 연결 성공: %s", loggerMaster.Name)
				break // 연결 성공 시 무한 루프 탈출
			}
			sSystemLog.Errorf("PostgreSQL 데이터베이스 연결 실패: %s, 재시도 중. 오류: %v", loggerMaster.Name, err)
			time.Sleep(30 * time.Second) // 30초 대기 후 재시도
		}

		if db != nil {
			dbConnections[loggerMaster.Code] = db
			handleLoggerMaster(siteConfig, macAddress, loggerMaster, dbConnections)
		}
	}

	sSystemLog.Infof("모든 데이터베이스 연결 초기화 완료.")
}

// handleLoggerMaster 로거 모드에 따라 적절한 로깅 핸들러를 호출합니다.
func handleLoggerMaster(siteConfig *sConfig.SiteConfig, macAddress string, loggerMaster sConfig.LoggerMaster, dbConnections map[string]*sql.DB) {
	db := dbConnections[loggerMaster.Code]
	if db == nil {
		sSystemLog.Errorf("로거 '%s'에 대한 데이터베이스 연결이 없습니다.", loggerMaster.Name)
	}
	sSystemLog.Infof("로거 '%s' 처리를 시작합니다. 모드: %s", loggerMaster.Name, loggerMaster.Mode)

	switch loggerMaster.Mode {
	case "Periodic":
		handlePeriodicLogging(siteConfig, macAddress, loggerMaster, db)
	case "ValueChanged":
		handleValueChangedLogging(siteConfig, macAddress, loggerMaster, db)
	default:
		sSystemLog.Errorf("로거 '%s'의 모드 '%s'는 지원되지 않습니다.", loggerMaster.Name, loggerMaster.Mode)
	}
}

func handleValueChangedLogging(siteConfig *sConfig.SiteConfig, macAddress string, loggerMaster sConfig.LoggerMaster, db *sql.DB) {
	sSystemLog.Infof("값 변경 감지 로깅 시작: %s", loggerMaster.Name)
	checkInterval := 200 * time.Millisecond

	go func() {
		for {
			time.Sleep(checkInterval)
			oTime := timeUtil.GetCurrentTimeAsString()
			var batch []BatchData

			rwMu.Lock() // 값 비교 및 업데이트를 위해 쓰기 잠금 사용

			// Filter logger list by loggerMaster.Code
			filteredLoggerList, err := sConfig.ReadLoggerListByParentCode("config/system/dataLogger/loggerList.json", loggerMaster.Code)
			if err != nil {
				sSystemLog.Errorf("로거 리스트 필터링 실패: %v", err)
				rwMu.Unlock()
				continue
			}

			for _, listItem := range filteredLoggerList {
				value, exists := sCommon.CurrentTagDataMap.Load(listItem.TagCode)
				if !exists || value == nil {
					continue // 현재 값이 없는 경우도 저장하지 않음
				}

				// value를 sCommon.TagData로 변환
				tagData, ok := value.(sCommon.TagData)
				if !ok {
					sSystemLog.Errorf("태그 '%s'의 값을 TagData로 변환하지 못했습니다.", listItem.TagCode)
					continue
				}
				currentValue := tagData.Value // TagData 구조체에서 필요한 값을 추출

				// previousValues 맵을 사용하여 이전 값을 저장 및 비교
				previousValue, exists := previousValues[listItem.TagCode]
				// previousValue가 nil이 아니고, 값이 변경되었을 때만 저장
				if exists && previousValue != nil && previousValue != currentValue {
					tag, tagFound := sConfig.GetTagStructByCode("config/communication/common/tags.json", listItem.TagCode)
					if !tagFound {
						continue
					}

					batch = append(batch, BatchData{
						TagCode: listItem.TagCode,
						TagName: tag.Name,
						Value:   currentValue,
					})
					previousValues[listItem.TagCode] = currentValue // 이전 값 업데이트
				} else if !exists {
					previousValues[listItem.TagCode] = currentValue
				}
			}
			rwMu.Unlock() // 잠금 해제

			if len(batch) > 0 {
				insertBatchData(siteConfig, macAddress, loggerMaster, db, oTime, batch)
			}
		}
	}()
}

func handlePeriodicLogging(siteConfig *sConfig.SiteConfig, macAddress string, loggerMaster sConfig.LoggerMaster, db *sql.DB) {
	ticker := time.NewTicker(time.Duration(loggerMaster.Interval) * time.Millisecond)

	go func() {
		for range ticker.C {
			oTime := timeUtil.GetCurrentTimeAsString()

			// 데이터 수집 로직 시작
			rwMu.RLock()
			var batch []BatchData

			// Filter logger list by loggerMaster.Code
			loggerList, err := sConfig.ReadLoggerListByParentCode("config/system/dataLogger/loggerList.json", loggerMaster.Code)
			if err != nil {
				sSystemLog.Errorf("로거 리스트 필터링 실패: %v", err)
				rwMu.RUnlock()
				return
			}

			for _, listItem := range loggerList {
				value, exists := sCommon.CurrentTagDataMap.Load(listItem.TagCode)
				if !exists {
					sSystemLog.Debugf("태그 '%s'의 값을 찾을 수 없습니다.", listItem.TagCode)
					continue
				}

				// value를 sCommon.TagData로 변환
				tagData, ok := value.(sCommon.TagData)
				if !ok {
					sSystemLog.Errorf("태그 '%s'의 값을 TagData로 변환하지 못했습니다.", listItem.TagCode)
					continue
				}
				currentValue := tagData.Value // TagData 구조체에서 필요한 값을 추출

				tag, found := sConfig.GetTagStructByCode("config/communication/common/tags.json", listItem.TagCode)
				if !found {
					sSystemLog.Errorf("태그 '%s'에 해당하는 태그 정보를 찾을 수 없습니다.", listItem.TagCode)
					continue
				}

				batchData := BatchData{
					TagCode: listItem.TagCode,
					TagName: tag.Name,
					Value:   currentValue,
				}

				batch = append(batch, batchData)
			}

			parentLoggerCount := len(loggerList)
			rwMu.RUnlock()

			if len(batch) >= parentLoggerCount {
				sSystemLog.Debugf("'%s' 로거에 대해 %d개의 데이터를 수집했습니다. 배치 삽입을 시작합니다.", loggerMaster.Name, len(batch))
				// sSystemLog.Fmt("'%s' 로거에 대해 %d개의 데이터를 수집했습니다. 배치 삽입을 시작합니다.", loggerMaster.Name, len(batch))
				insertBatchData(siteConfig, macAddress, loggerMaster, db, oTime, batch)
			} else {
				sSystemLog.Debugf("'%s' 로거에 대한 데이터 수집 결과, 삽입할 데이터가 없습니다.", loggerMaster.Name)
			}
		}
	}()
	sSystemLog.Infof("주기적 로깅 시작: %s", loggerMaster.Name)
}

// insertBatchData 배치 데이터를 데이터베이스에 삽입합니다.
func insertBatchData(siteConfig *sConfig.SiteConfig, macAddress string, loggerMaster sConfig.LoggerMaster, db *sql.DB, oTime string, batch []BatchData) {
	switch loggerMaster.Type {
	case "PostgreSQL":
		tx, err := db.Begin()
		if err != nil {
			errString := err.Error() // err을 string으로 변환
			sSystemLog.Errorf("트랜잭선 실패: %v", errString)
			return
		}

		stmt, err := tx.Prepare(fmt.Sprintf("INSERT INTO %s (otime, site_code, site_name, mac, code, name, value) VALUES ($1, $2, $3, $4, $5, $6, $7)", loggerMaster.Table))
		if err != nil {
			sSystemLog.Errorf("SQL 문법 오류: %v", err)
			tx.Rollback()
			return
		}
		defer stmt.Close()

		for _, data := range batch {
			// fmt.Printf("OTIME : %s    TAG_NAME : %s    VALUE : %s\n", oTime, data.TagName, convert.CleanInterface(data.Value))
			_, err := stmt.Exec(oTime, siteConfig.Code, siteConfig.Name, macAddress, data.TagCode, data.TagName, convert.CleanInterface(data.Value))
			if err != nil {
				sSystemLog.Errorf("배치 저장을 실행하지 못했습니다: %v", err)
				tx.Rollback()
				return
			}
		}

		if err := tx.Commit(); err != nil {
			sSystemLog.Errorf("트랜잭션을 커밋하지 못했습니다: %v", err)
		} else {
			sSystemLog.Debugf("배치 데이터가 테이블에 성공적으로 삽입됨 '%s'. Batch size: %d", loggerMaster.Table, len(batch))
			sSystemLog.Fmt("배치 데이터가 테이블에 성공적으로 삽입됨 '%s'. Batch size: %d", loggerMaster.Table, len(batch))
		}
	case "MSSQL":
		// MSSQL 연결 로직 (예시로는 포함되지 않음)
	default:
		sSystemLog.Warnf("지원하지 않는 데이터베이스 유형: %s", loggerMaster.Type)
	}

}

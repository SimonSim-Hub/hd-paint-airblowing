package sAlarm

import (
	"database/sql"
	"fmt"
	"iotedge-master/pkg/common/sConfig"
	"iotedge-master/pkg/common/sSystemLog"
	"iotedge-master/pkg/database/sPostgreSQL"
	"sync"
	"time"
)

var (
	configMutex sync.RWMutex
)

// InitAlarm 태그 정보를 읽어 알람 리스트 작성
func InitAlarm() {
	sSystemLog.Infof("알람 리스트를 초기화합니다.")

	configMutex.RLock()
	loggerListConfig, err := sConfig.ReadLoggerListConfig()
	if err != nil {
		sSystemLog.Errorf("로거 목록 파일 읽기 실패: %v", err)
		configMutex.RUnlock()
		return
	}
	configMutex.RUnlock()

	// 알람 설정 파일을 읽습니다.
	alarmConfig, err := sConfig.ReadAlarmConfig()
	if err != nil {
		sSystemLog.Errorf("알람 설정 파일 읽기 실패: %v", err)
		return
	}

	if len(alarmConfig) == 0 {
		sSystemLog.Warnf("알람 설정 파일이 비어 있습니다.")
		sSystemLog.Warnf("모든 알람 설정 정보를 다시 만듭니다.")
	}

	// 알람 설정 파일에 기반하여 알람 항목을 업데이트합니다.
	updatedAlarmConfig := CheckAndAddAllAlarms(loggerListConfig, alarmConfig)

	// 업데이트된 알람 설정을 파일에 씁니다.
	err = sConfig.WriteAlarmConfig(updatedAlarmConfig)
	if err != nil {
		sSystemLog.Errorf("알람 설정 파일 쓰기 실패: %v", err)
		return
	}

	if len(updatedAlarmConfig) > 0 {
		// 로거 컨피그를 읽어 테이블을 생성하는 함수 호출
		initializePostgresAlarmTable()
	}

	sSystemLog.Infof("알람 리스트 초기화가 완료되었습니다.")
}

// CheckAndAddAllAlarms 모든 태그를 기반으로 알람 설정을 만듭니다.
func CheckAndAddAllAlarms(loggerListConfig []sConfig.LoggerList, alarmConfig []sConfig.Alarm) []sConfig.Alarm {
	existingAlarms := make(map[string]sConfig.Alarm)
	for _, alarm := range alarmConfig {
		key := alarm.ParentCode + "_" + alarm.Type
		existingAlarms[key] = alarm
	}

	for _, logger := range loggerListConfig {
		if logger.AlarmUseYN {
			switch logger.AlarmType {
			case "u":
				alarmConfig = CheckAndAddAlarm(logger.Code, "uw", alarmConfig, existingAlarms)
				alarmConfig = CheckAndAddAlarm(logger.Code, "ua", alarmConfig, existingAlarms)
			case "d":
				alarmConfig = CheckAndAddAlarm(logger.Code, "dw", alarmConfig, existingAlarms)
				alarmConfig = CheckAndAddAlarm(logger.Code, "da", alarmConfig, existingAlarms)
			case "ud":
				alarmConfig = CheckAndAddAlarm(logger.Code, "uw", alarmConfig, existingAlarms)
				alarmConfig = CheckAndAddAlarm(logger.Code, "dw", alarmConfig, existingAlarms)
				alarmConfig = CheckAndAddAlarm(logger.Code, "ua", alarmConfig, existingAlarms)
				alarmConfig = CheckAndAddAlarm(logger.Code, "da", alarmConfig, existingAlarms)
			}
		}
	}

	return alarmConfig
}

// CheckAndAddAlarm 알람 목록에 해당 알람이 없으면 추가합니다.
func CheckAndAddAlarm(parentCode, alarmType string, alarms []sConfig.Alarm, existingAlarms map[string]sConfig.Alarm) []sConfig.Alarm {
	key := parentCode + "_" + alarmType
	if _, exists := existingAlarms[key]; !exists {
		newAlarm := sConfig.Alarm{
			ParentCode: parentCode,
			Type:       alarmType,
			Value:      -9999, // 기본값
		}
		alarms = append(alarms, newAlarm)
		existingAlarms[key] = newAlarm
	}
	return alarms
}

// initializePostgresAlarmTable PostgreSQL에 알람 테이블을 생성합니다.
func initializePostgresAlarmTable() {
	sSystemLog.Infof("알람 PostgreSQL 데이터베이스 연결을 초기화 중입니다...")
	dbConnections := make(map[string]*sql.DB)

	// LoggerMaster 설정 파일에서 로거 마스터 목록을 읽어옵니다.
	loggerMasters, err := sConfig.ReadLoggerMasterConfig()
	if err != nil {
		sSystemLog.Errorf("알람 LoggerMaster 설정 파일 읽기 실패: %v", err)
		return
	}

	for _, loggerMaster := range loggerMasters {
		if !loggerMaster.Enabled {
			sSystemLog.Debugf("알람 로거 '%s'가 비활성화되었습니다. 건너뜁니다.", loggerMaster.Name)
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
		tableName := "iotedge_master_tag_alarm_data"
		queryString := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS public.%s
            (
                otime timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
                site_code character varying COLLATE pg_catalog."default",
                site_name character varying COLLATE pg_catalog."default",
                mac character varying COLLATE pg_catalog."default",
                code character varying COLLATE pg_catalog."default",
                name character varying COLLATE pg_catalog."default",
                alarm_type character varying COLLATE pg_catalog."default",
                up_warning character varying COLLATE pg_catalog."default",
                up_alarm character varying COLLATE pg_catalog."default",
                down_warning character varying COLLATE pg_catalog."default",
                down_alarm character varying COLLATE pg_catalog."default",
                value character varying COLLATE pg_catalog."default"
            );`, tableName)

		// 무한 재시도 로직
		for {
			db, err = sPostgreSQL.CreateTable(dbConfig, tableName, queryString)
			if err == nil {
				sSystemLog.Infof("알람 PostgreSQL 데이터베이스 연결 성공: %s", loggerMaster.Name)
				break // 연결 성공 시 무한 루프 탈출
			}
			sSystemLog.Errorf("알람 PostgreSQL 데이터베이스 연결 실패: %s, 재시도 중. 오류: %v", loggerMaster.Name, err)
			time.Sleep(30 * time.Second) // 30초 대기 후 재시도
		}

		if db != nil {
			dbConnections[loggerMaster.Code] = db
		}
	}

	sSystemLog.Infof("알람 데이터베이스 연결 초기화 완료.")
}

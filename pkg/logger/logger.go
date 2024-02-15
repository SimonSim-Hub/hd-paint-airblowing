package logger

import (
	"encoding/json"
	"fmt"
	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
	"io/ioutil"
	"path/filepath"
	"sync"
	"time"
)

type LogConfig struct {
	Level            string `json:"level"`
	Path             string `json:"path"`
	MaxSize          int    `json:"maxSize"`
	MaxBackups       int    `json:"maxBackups"`
	MaxAge           int    `json:"maxAge"`
	Compress         bool   `json:"compress"`
	ThrottleDuration int64  `json:"throttleDuration"`
}

type LogThrottle struct {
	lastLogTime map[string]time.Time
	mutex       sync.Mutex
}

var (
	log      = logrus.New()
	throttle = NewLogThrottle()
)

// Init ***************************************************************************************
// ********** 기능		: 로거 패키지 초기화
// ********** INPUT		: 없음
// ********** OUTPUT	: 없음
// ********** 비고		: 로거 설정 파일을 로드하고 로그 레벨, 로그 파일 출력 설정을 초기화
// ********************************************************************************************
func init() {
	config, err := loadConfig("config/logger.json")
	if err != nil {
		log.Errorf("[pkg/logger/logger.go] [init] 로그 설정 파일 열기 오류: %v", err)
		return // 초기화 실패시 진행 중단
	}

	level, err := logrus.ParseLevel(config.Level)
	if err != nil {
		log.Errorf("[pkg/logger/logger.go] [init] 잘못된 로그 레벨 설정: %v", err)
	} else {
		log.SetLevel(level)
		log.Infof("[pkg/logger/logger.go] [init] 로그 레벨 설정: %s", config.Level)
	}

	logFileName := time.Now().Format("2006-01-02") + ".log"
	logFilePath := filepath.Join(config.Path, logFileName)

	log.SetOutput(&lumberjack.Logger{
		Filename:   logFilePath,
		MaxSize:    config.MaxSize, // megabytes
		MaxBackups: config.MaxBackups,
		MaxAge:     config.MaxAge, // days
		Compress:   config.Compress,
	})

	log.Infof("[pkg/logger/logger.go] [init] 로그 파일 설정: %s", logFilePath)
}

// loadConfig ********************************************************************************
// ********** 기능		: 로그 설정 파일 로드
// ********** INPUT		: filePath string - 설정 파일 경로
// ********** OUTPUT	: *LogConfig, error - 로드된 설정 및 발생한 오류
// ********** 비고		: 설정 파일에서 로그 설정을 읽어서 LogConfig 구조체로 반환
// ********************************************************************************************
func loadConfig(filePath string) (*LogConfig, error) {
	var config LogConfig
	file, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("[pkg/logger/logger.go] [loadConfig] 설정 파일 읽기 오류: %v", err)
	}
	if err := json.Unmarshal(file, &config); err != nil {
		return nil, fmt.Errorf("[pkg/logger/logger.go] [loadConfig] JSON 언마샬링 오류: %v", err)
	}
	return &config, nil
}

// NewLogThrottle ****************************************************************************
// ********** 기능		: 로그 억제 메커니즘 인스턴스 생성
// ********** INPUT		: 없음
// ********** OUTPUT	: *LogThrottle - 생성된 LogThrottle 인스턴스
// ********** 비고		: 반복되는 로그 메시지의 출력을 제한하기 위한 인스턴스 생성
// ********************************************************************************************
func NewLogThrottle() *LogThrottle {
	return &LogThrottle{
		lastLogTime: make(map[string]time.Time),
	}
}

// ShouldLog *********************************************************************************
// ********** 기능		: 주어진 메시지가 로깅될 수 있는지 여부를 결정
// ********** INPUT		: message string - 로깅 여부를 결정할 메시지
// ********** OUTPUT	: bool - 로깅 가능 여부
// ********** 비고		: 동일한 메시지가 짧은 시간 내에 반복되지 않도록 제어
// ********************************************************************************************
func (lt *LogThrottle) ShouldLog(message string) bool {
	config, err := loadConfig("config/logger.json")
	if err != nil {
		log.Errorf("[pkg/logger/logger.go] [ShouldLog] 로그 설정 파일 열기 오류: %v", err)
	}
	lt.mutex.Lock()
	defer lt.mutex.Unlock()

	now := time.Now()
	if lastTime, ok := lt.lastLogTime[message]; ok {
		// 설정 파일에서 읽어온 ThrottleDuration을 사용하여 시간 비교
		if now.Sub(lastTime) < time.Millisecond*time.Duration(config.ThrottleDuration) {
			return false // 설정한 시간 내에 이미 로그가 출력된 경우
		}
	}

	lt.lastLogTime[message] = now
	return true
}

// LogInfoWithThrottle ***********************************************************************
// ********** 기능		: 정보 로그를 조건부로 출력
// ********** INPUT		: format string, args ...interface{} - 로그 메시지 포맷 및 인자
// ********** OUTPUT	: 없음
// ********** 비고		: 동일한 로그 메시지가 짧은 시간 내에 반복되지 않도록 억제
// ********************************************************************************************
func LogInfoWithThrottle(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	if throttle.ShouldLog(message) {
		log.Info(message)
	} else {
		log.Debugf("[pkg/logger/logger.go] [LogInfoWithThrottle] 로그 억제됨: %s", message)
	}
}

// GetLogger **********************************************************************************
// ********** 기능		: 로거 인스턴스 반환
// ********** INPUT		: 없음
// ********** OUTPUT	: *logrus.Logger - 로거 인스턴스
// ********** 비고		: 외부에서 로거 인스턴스에 접근할 수 있도록 제공
// ********************************************************************************************
func GetLogger() *logrus.Logger {
	return log
}

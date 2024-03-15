package systemLog

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
	"iotedge-master/pkg/common/config" // 실제 경로에 맞게 조정 필요
	"path/filepath"
	"sync"
	"time"
)

var (
	log         = logrus.New()
	throttle    = NewLogThrottle()
	configMutex sync.Mutex
)

// LogThrottle 특정 시간 동안 반복된 로그 메시지의 출력을 제어합니다.
type LogThrottle struct {
	lastLogTime map[string]time.Time
	mutex       sync.Mutex
}

// InitSystemLog *************************************************************************
// 기능    : 시스템 로거 초기화
// 입력값  : 없음
// 출력값  : 없음
// 비고    : 글로벌 설정에 따라 로거 설정 적용
// ***************************************************************************************
func InitSystemLog() {
	updateLogConfig()
	StartConfigMonitor(1 * time.Minute) // Check for configuration updates every minute.
}

// updateLogConfig ***********************************************************************
// 기능    : 현재 로그 설정 적용
// 입력값  : 없음
// 출력값  : 없음
// 비고    : 글로벌 설정에서 로그 설정을 읽어와 적용
// ***************************************************************************************
func updateLogConfig() {
	configMutex.Lock()
	defer configMutex.Unlock()

	// Apply current configuration
	currentConfig := config.GlobalConfig.SystemLog
	applyLogConfig(currentConfig)
}

// applyLogConfig ************************************************************************
// 기능    : 로그 설정 적용
// 입력값  : currentConfig *config.SystemLogConfig - 적용할 로그 설정
// 출력값  : 없음
// 비고    : 로그 레벨, 파일 경로 등 설정 적용
// ***************************************************************************************
func applyLogConfig(currentConfig *config.SystemLogConfig) {
	level, err := logrus.ParseLevel(currentConfig.Level)
	if err != nil {
		log.Errorf("Invalid log level: %v", err)
		return
	}
	log.SetLevel(level)

	// Format log file name with the current date.
	currentDate := time.Now().Format("2006-01-02")
	logFilePath := filepath.Join(currentConfig.Path, fmt.Sprintf("SYSTEM-%s.log", currentDate))

	log.SetOutput(&lumberjack.Logger{
		Filename:   logFilePath,
		MaxSize:    currentConfig.MaxSize, // megabytes
		MaxBackups: currentConfig.MaxBackups,
		MaxAge:     currentConfig.MaxAge, // days
		Compress:   currentConfig.Compress,
	})

	log.Infof("Log configuration updated: Level=%s, File=%s", currentConfig.Level, logFilePath)
}

// NewLogThrottle ************************************************************************
// 기능    : LogThrottle 인스턴스 생성
// 입력값  : 없음
// 출력값  : *LogThrottle - 생성된 LogThrottle 인스턴스
// 비고    : 반복된 로그 메시지 출력을 제어하기 위한 인스턴스 생성
// ***************************************************************************************
func NewLogThrottle() *LogThrottle {
	return &LogThrottle{
		lastLogTime: make(map[string]time.Time),
		mutex:       sync.Mutex{},
	}
}

// StartConfigMonitor ********************************************************************
// 기능    : 설정 변경 감시 고루틴 시작
// 입력값  : updateInterval time.Duration - 설정 감시 주기
// 출력값  : 없음
// 비고    : 주어진 주기마다 로그 설정 변경 여부를 체크
// ***************************************************************************************
func StartConfigMonitor(updateInterval time.Duration) {
	ticker := time.NewTicker(updateInterval)
	go func() {
		for range ticker.C {
			updateLogConfig() // Update configuration.
		}
	}()
}

// ShouldLog *****************************************************************************
// 기능    : 메시지 로그 여부 결정
// 입력값  : message string - 로그 여부를 결정할 메시지
// 출력값  : bool - 로깅 가능 여부
// 비고    : throttle 기간을 기반으로 로그 여부 결정
// ***************************************************************************************
func (lt *LogThrottle) ShouldLog(message string) bool {
	lt.mutex.Lock()
	defer lt.mutex.Unlock()

	throttleDuration := config.GlobalConfig.SystemLog.ThrottleDuration

	now := time.Now()
	if lastTime, exists := lt.lastLogTime[message]; exists && now.Sub(lastTime) < time.Millisecond*time.Duration(throttleDuration) {
		// Do not log if the message was logged recently.
		return false
	}

	// Update the last log time and allow logging.
	lt.lastLogTime[message] = now
	return true
}

// LogInfoWithThrottle *******************************************************************
// 기능    : 조건부로 정보 로그 출력
// 입력값  : format string, args ...interface{} - 로그 메시지 포맷 및 인자
// 출력값  : 없음
// 비고    : throttle 조건을 만족할 경우에만 로그 출력
// ***************************************************************************************
func LogInfoWithThrottle(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	if throttle.ShouldLog(message) {
		log.Info(message)
	} else {
		log.Debugf("Log throttled: %s", message)
	}
}

// GetLogger *****************************************************************************
// 기능    : 글로벌 로거 인스턴스 반환
// 입력값  : 없음
// 출력값  : *logrus.Logger - 글로벌 로거 인스턴스
// 비고    : 외부에서 로거 인스턴스에 접근할 수 있도록 제공
// ***************************************************************************************
func GetLogger() *logrus.Logger {
	return log
}

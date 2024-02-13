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
	Level      string `json:"level"`
	Path       string `json:"path"`
	MaxSize    int    `json:"maxSize"`
	MaxBackups int    `json:"maxBackups"`
	MaxAge     int    `json:"maxAge"`
	Compress   bool   `json:"compress"`
}

type LogThrottle struct {
	lastLogTime map[string]time.Time
	mutex       sync.Mutex
}

var (
	log      = logrus.New()
	throttle = NewLogThrottle()
)

func init() {
	config, err := loadConfig("config/logger.json")
	if err != nil {
		log.Errorf("[pkg/logger/logger.go] [init()] 로그 설정 파일 열기 오류: %v", err)
	}

	level, err := logrus.ParseLevel(config.Level)
	if err != nil {
		log.Errorf("[pkg/logger/logger.go] [init()] 잘못된 로그 레벨: %v", err)
	}
	log.SetLevel(level)

	logFileName := time.Now().Format("2006-01-02") + ".log"
	logFilePath := filepath.Join(config.Path, logFileName)

	log.SetOutput(&lumberjack.Logger{
		Filename:   logFilePath,
		MaxSize:    config.MaxSize,
		MaxBackups: config.MaxBackups,
		MaxAge:     config.MaxAge,
		Compress:   config.Compress,
	})
}

func loadConfig(filePath string) (*LogConfig, error) {
	var config LogConfig
	file, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(file, &config)
	if err != nil {
		return nil, err
	}
	return &config, nil
}

func NewLogThrottle() *LogThrottle {
	return &LogThrottle{
		lastLogTime: make(map[string]time.Time),
	}
}

func (lt *LogThrottle) ShouldLog(message string) bool {
	lt.mutex.Lock()
	defer lt.mutex.Unlock()

	now := time.Now()
	if lastTime, ok := lt.lastLogTime[message]; ok && now.Sub(lastTime) < time.Minute {
		// 1분 이내에 이미 로그가 출력된 경우
		return false
	}

	lt.lastLogTime[message] = now
	return true
}

func LogInfoWithThrottle(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	if throttle.ShouldLog(message) {
		log.Info(message)
	}
}

func GetLogger() *logrus.Logger {
	return log
}

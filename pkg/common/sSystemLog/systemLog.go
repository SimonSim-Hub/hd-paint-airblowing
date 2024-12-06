package sSystemLog

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	log              *logrus.Logger
	configMutex      sync.Mutex
	fileMutex        sync.Mutex
	lumberjackLogger *lumberjack.Logger
	initialized      = false
	logQueue         chan *logrus.Entry
)

type SystemLogConfig struct {
	Level            string `json:"level"`
	Path             string `json:"path"`
	Location         string `json:"Location"`
	MaxSize          int    `json:"maxSize"`
	MaxBackups       int    `json:"maxBackups"`
	MaxAge           int    `json:"maxAge"`
	Compress         bool   `json:"compress"`
	ThrottleDuration int    `json:"throttleDuration"`
}

type customFormatter struct{}

func (f *customFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	timestamp := entry.Time.Format("2006-01-02 15:04:05")
	milliseconds := entry.Time.Nanosecond() / 1e6

	msg := fmt.Sprintf("[%s %03d] [%s] [%s:%d] [%s()] %s\n",
		timestamp, milliseconds, entry.Level.String(), entry.Data["file"], entry.Data["line"], entry.Data["function"], entry.Message)
	return []byte(msg), nil
}

func InitSystemLog() {
	if log == nil {
		log = logrus.New()
		log.Formatter = new(customFormatter)
		log.ReportCaller = false

		updateLogConfig()
		StartConfigMonitor(10 * time.Second)
		logQueue = make(chan *logrus.Entry, 1000)
		go processLogQueue()
		initialized = true
	}
}

func processLogQueue() {
	formatter := log.Formatter
	for entry := range logQueue {
		serialized, err := formatter.Format(entry)
		if err != nil {
			Fmt("로그 항목의 형식을 지정하지 못했습니다.: %v\n", err)
			continue
		}

		if _, err := log.Out.Write(serialized); err != nil {
			Fmt("로그 항목을 쓰지 못했습니다.: %v\n", err)
		}
	}
}

func updateLogConfig() {
	configMutex.Lock()
	defer configMutex.Unlock()

	cfg, err := loadLogConfig()
	if err != nil {
		Fmt("로그 설정 로드 오류: %v\n", err)
		return
	}

	applyLogConfig(cfg)
}

func applyLogConfig(cfg *SystemLogConfig) {
	fileMutex.Lock()
	defer fileMutex.Unlock()

	// 로그 레벨 설정
	level, err := logrus.ParseLevel(cfg.Level)
	if err != nil {
		Fmt("잘못된 로그 레벨: %v\n", err)
		return
	}
	log.SetLevel(level)

	// 시간대 설정 (불필요한 loc 제거)
	_, err = time.LoadLocation(cfg.Location)
	if err != nil {
		Fmt("시간대 로드 실패: %v, 기본 시간대를 사용합니다\n", err)
	}

	// 로그 파일 경로 설정 (항상 동일한 파일 사용)
	logDir := filepath.Join(".", "logs") // 현재 실행 위치의 logs 디렉토리 사용
	logFilePath := filepath.Join(logDir, "iotedge-system.log")

	// logs 디렉토리가 없는 경우 생성
	if _, err := ioutil.ReadDir(logDir); err != nil {
		if err := ioutil.WriteFile(logDir, nil, 0755); err != nil {
			Fmt("로그 디렉토리 생성 실패: %v\n", err)
		}
	}

	// lumberjackLogger 설정 (파일 이름 고정)
	if lumberjackLogger == nil {
		lumberjackLogger = &lumberjack.Logger{
			Filename:   logFilePath,
			MaxSize:    cfg.MaxSize,
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAge,
			Compress:   cfg.Compress,
		}

		log.SetOutput(lumberjackLogger)
	} else {
		lumberjackLogger.Filename = logFilePath
		lumberjackLogger.MaxSize = cfg.MaxSize
		lumberjackLogger.MaxBackups = cfg.MaxBackups
		lumberjackLogger.MaxAge = cfg.MaxAge
		lumberjackLogger.Compress = cfg.Compress

		log.SetOutput(lumberjackLogger)
	}
}

func StartConfigMonitor(updateInterval time.Duration) {
	ticker := time.NewTicker(updateInterval)
	go func() {
		for range ticker.C {
			updateLogConfig()
		}
	}()
}

func loadLogConfig() (*SystemLogConfig, error) {
	var config SystemLogConfig
	data, err := ioutil.ReadFile("config/common/systemLog.json")
	if err != nil {
		return nil, fmt.Errorf("설정 파일 읽기 실패: %v", err)
	}
	err = json.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("JSON 파싱 실패: %v", err)
	}
	return &config, nil
}

func logWithCaller(skip int, level logrus.Level, format string, args ...interface{}) {
	pc, file, line, ok := runtime.Caller(skip)
	if !ok {
		file = "???"
		line = 0
	}

	function := runtime.FuncForPC(pc).Name()
	if ind := strings.LastIndex(function, "/"); ind != -1 {
		function = function[ind+1:]
	}
	if dot := strings.LastIndex(function, "."); dot != -1 {
		function = function[dot+1:]
	}

	entry := log.WithFields(logrus.Fields{
		"file":     file,
		"line":     line,
		"function": function,
	})
	formattedMessage := fmt.Sprintf(format, args...)
	entry.Log(level, formattedMessage)
}

func Infof(format string, args ...interface{}) {
	logWithCaller(2, logrus.InfoLevel, format, args...)
}

func Warnf(format string, args ...interface{}) {
	logWithCaller(2, logrus.WarnLevel, format, args...)
}

func Debugf(format string, args ...interface{}) {
	logWithCaller(2, logrus.DebugLevel, format, args...)
}

func Errorf(format string, args ...interface{}) {
	logWithCaller(2, logrus.ErrorLevel, format, args...)
}

func FatalF(format string, args ...interface{}) {
	logWithCaller(2, logrus.FatalLevel, format, args...)
}

func Fmt(format string, args ...interface{}) {
	now := time.Now()
	timestamp := now.Format("2006-01-02 15:04:05")
	milliseconds := now.Nanosecond() / 1e6

	pc, file, line, ok := runtime.Caller(1)
	if !ok {
		file = "???"
		line = 0
	}

	function := runtime.FuncForPC(pc).Name()
	function = function[strings.LastIndex(function, ".")+1:]

	logMessage := fmt.Sprintf("[%s %03d] [%s:%d] [%s()] ", timestamp, milliseconds, file, line, function) + fmt.Sprintf(format, args...)

	fmt.Printf(logMessage + "\n")
}

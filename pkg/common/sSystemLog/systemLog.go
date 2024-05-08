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
	fileMutex        sync.Mutex // 파일 접근을 위한 동기화 뮤텍스 추가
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
	fileMutex.Lock() // 파일 설정 변경 전에 락을 걸어 동기화를 확보합니다.
	defer fileMutex.Unlock()

	level, err := logrus.ParseLevel(cfg.Level)
	if err != nil {
		Fmt("잘못된 로그 레벨: %v\n", err)
		return
	}
	log.SetLevel(level)

	loc, err := time.LoadLocation(cfg.Location)
	if err != nil {
		Fmt("시간대 로드 실패: %v\n", err)
		return
	}

	currentDate := time.Now().In(loc).Format("2006-01-02")
	logFilePath := filepath.Join(cfg.Path, fmt.Sprintf("SYSTEM-%s.log", currentDate))

	// Check if the logger already exists and create if not
	if lumberjackLogger == nil {
		lumberjackLogger = &lumberjack.Logger{
			Filename:   logFilePath,
			MaxSize:    cfg.MaxSize, // in megabytes
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAge, // in days
			Compress:   cfg.Compress,
		}
		log.SetOutput(lumberjackLogger)
	} else {
		// Update the logger configuration
		lumberjackLogger.Filename = logFilePath
		lumberjackLogger.MaxSize = cfg.MaxSize
		lumberjackLogger.MaxBackups = cfg.MaxBackups
		lumberjackLogger.MaxAge = cfg.MaxAge
		lumberjackLogger.Compress = cfg.Compress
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

// 호출 스택에서 정보를 추출하고 로그를 큐에 추가하는 함수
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
	entry.Log(level, formattedMessage) // 명시적으로 `level` 인자를 사용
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

// Fmt 함수는 로그에 시간, 파일명, 라인 번호, 함수명을 포함하여 출력합니다.
func Fmt(format string, args ...interface{}) {
	// 현재 시간을 포맷합니다.
	now := time.Now()
	timestamp := now.Format("2006-01-02 15:04:05")
	milliseconds := now.Nanosecond() / 1e6

	// 이 함수를 호출한 위치의 정보를 가져옵니다.
	pc, file, line, ok := runtime.Caller(1)
	if !ok {
		file = "???"
		line = 0
	}

	// 함수 이름 추출
	function := runtime.FuncForPC(pc).Name()
	function = function[strings.LastIndex(function, ".")+1:] // 마지막 점 다음부터 문자열 추출하여 패키지 이름 제거

	// 로그 메시지를 생성합니다.
	logMessage := fmt.Sprintf("[%s %03d] [%s:%d] [%s()] ", timestamp, milliseconds, file, line, function) + fmt.Sprintf(format, args...)

	// fmt.Printf를 사용하여 터미널에 로그 메시지 출력
	fmt.Printf(logMessage + "\n")
}

package sSystemLog

import (
	"encoding/json" // JSON 데이터 처리를 위한 표준 라이브러리
	"fmt"           // 표준 출력 및 문자열 포매팅을 위한 표준 라이브러리
	"io/ioutil"     // 파일 입출력을 위한 표준 라이브러리
	"path/filepath" // 파일 경로 처리를 위한 표준 라이브러리
	"runtime"       // Go 런타임 정보 및 기능 제어를 위한 라이브러리
	"strings"       // 문자열 처리를 위한 표준 라이브러리
	"sync"          // 동기화 기능(뮤텍스 등)을 제공하는 표준 라이브러리
	"time"          // 시간 및 날짜 처리를 위한 표준 라이브러리

	"github.com/sirupsen/logrus"       // 로그 처리를 위한 서드파티 라이브러리 logrus
	"gopkg.in/natefinch/lumberjack.v2" // 로그 파일 회전을 위한 서드파티 라이브러리 lumberjack
)

var (
	log              *logrus.Logger     // 로그 기능을 제공하는 logrus의 Logger 인스턴스
	configMutex      sync.Mutex         // 로그 설정을 동기화하기 위한 뮤텍스
	fileMutex        sync.Mutex         // 로그 파일 접근을 동기화하기 위한 뮤텍스
	lumberjackLogger *lumberjack.Logger // 로그 파일 회전을 관리하는 lumberjack의 Logger 인스턴스
	initialized      = false            // 로그 시스템의 초기화 상태를 나타내는 플래그
	logQueue         chan *logrus.Entry // 로그 항목을 큐잉하기 위한 채널
)

type SystemLogConfig struct {
	Level            string `json:"level"`            // 로그 레벨 (예: "info", "error")
	Path             string `json:"path"`             // 로그 파일이 저장될 경로
	Location         string `json:"Location"`         // 로그의 시간대 설정
	MaxSize          int    `json:"maxSize"`          // 로그 파일의 최대 크기 (MB 단위)
	MaxBackups       int    `json:"maxBackups"`       // 보존할 로그 파일의 최대 개수
	MaxAge           int    `json:"maxAge"`           // 로그 파일 보존 기간 (일 단위)
	Compress         bool   `json:"compress"`         // 로그 파일 압축 여부
	ThrottleDuration int    `json:"throttleDuration"` // 로그 처리 간의 최소 대기 시간 (밀리초)
}

type customFormatter struct{}

func (f *customFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	timestamp := entry.Time.Format("2006-01-02 15:04:05") // 로그 시각
	milliseconds := entry.Time.Nanosecond() / 1e6         // 로그 시각의 밀리초 부분

	msg := fmt.Sprintf("[%s %03d] [%s] [%s:%d] [%s()] %s\n",
		timestamp, milliseconds, entry.Level.String(), entry.Data["file"], entry.Data["line"], entry.Data["function"], entry.Message)
	return []byte(msg), nil
}

func InitSystemLog() {
	if log == nil {
		log = logrus.New()
		log.Formatter = new(customFormatter) // 로그 메시지의 형식을 정의
		log.ReportCaller = false             // 로그 호출자 정보를 포함할지 설정

		updateLogConfig()                         // 로그 설정을 갱신
		StartConfigMonitor(10 * time.Second)      // 로그 설정 모니터링 시작
		logQueue = make(chan *logrus.Entry, 1000) // 로그 큐 생성
		go processLogQueue()                      // 로그 큐 처리 루틴 시작
		initialized = true                        // 로그 시스템 초기화 완료 표시
	}
}

func processLogQueue() {
	formatter := log.Formatter
	for entry := range logQueue {
		serialized, err := formatter.Format(entry) // 로그 항목 형식화
		if err != nil {
			Fmt("로그 항목의 형식을 지정하지 못했습니다.: %v\n", err)
			continue
		}

		if _, err := log.Out.Write(serialized); err != nil { // 로그 항목 파일에 쓰기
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
	fileMutex.Lock() // 파일 설정 변경을 위해 락 걸기
	defer fileMutex.Unlock()

	level, err := logrus.ParseLevel(cfg.Level) // 로그 레벨 설정
	if err != nil {
		Fmt("잘못된 로그 레벨: %v\n", err)
		return
	}
	log.SetLevel(level)

	loc, err := time.LoadLocation(cfg.Location) // 시간대 설정
	if err != nil {
		Fmt("시간대 로드 실패: %v\n", err)
		return
	}

	currentDate := time.Now().In(loc).Format("2006-01-02")
	logFilePath := filepath.Join(cfg.Path, fmt.Sprintf("SYSTEM-%s.log", currentDate))

	// 로그 파일 핸들러 업데이트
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

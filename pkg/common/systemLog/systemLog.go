package systemLog

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
	"iotedge-master/pkg/common/config"
	"path/filepath"
	"sync"
	"time"
)

var (
	log            *logrus.Logger
	configMutex    sync.Mutex
	initialized    = false  // 추가된 필드: Logger가 초기화되었는지 추적
	lastLogTimeMap sync.Map // 로그 메시지의 마지막 기록 시간을 저장하는 map
	lastLogLevel   logrus.Level
)

// InitSystemLog *******************************************************************************
// ********** 기능		: 시스템 로그를 초기화
// ********** INPUT		: 없음
// ********** OUTPUT		: 없음
// ********** 비고		: 로거 생성, 로그 설정 업데이트, 설정 모니터링 시작
// **********************************************************************************************
func InitSystemLog() {
	if log == nil {
		log = logrus.New()
	}
	updateLogConfig()
	StartConfigMonitor(1 * time.Minute)
	initialized = true
}

// updateLogConfig ******************************************************************************
// ********** 기능		: 로그 설정을 업데이트
// ********** INPUT		: 없음
// ********** OUTPUT		: 없음
// ********** 비고		: 현재 설정을 사용하여 로그 설정을 적용
// **********************************************************************************************
func updateLogConfig() {
	configMutex.Lock()
	defer configMutex.Unlock()

	currentConfig := config.GlobalConfig.SystemLog

	applyLogConfig(currentConfig)
}

// applyLogConfig *******************************************************************************
// ********** 기능		: 로그 설정을 적용
// ********** INPUT		: *config.SystemLogConfig (현재 로그 설정)
// ********** OUTPUT		: 없음
// ********** 비고		: 로그 레벨 설정, 로그 파일 경로 설정
// **********************************************************************************************
func applyLogConfig(currentConfig *config.SystemLogConfig) {
	level, err := logrus.ParseLevel(currentConfig.Level)
	if err != nil {
		fmt.Printf("[pkg/common/systemLog/systemLog.go] [applyLogConfig()] 잘못된 로그 레벨: %v \n", err)
		return
	}

	log.SetLevel(level)

	// 시스템의 로컬 시간대를 한국 시간대로 설정
	loc, _ := time.LoadLocation("Asia/Seoul")
	currentDate := time.Now().In(loc).Format("2006-01-02")

	logFilePath := filepath.Join(currentConfig.Path, fmt.Sprintf("SYSTEM-%s.log", currentDate))

	log.SetOutput(&lumberjack.Logger{
		Filename:   logFilePath,
		MaxSize:    currentConfig.MaxSize,
		MaxBackups: currentConfig.MaxBackups,
		MaxAge:     currentConfig.MaxAge,
		Compress:   currentConfig.Compress,
	})

	fmt.Printf("[pkg/common/systemLog/systemLog.go] [applyLogConfig()] 로그 구성이 업데이트되었습니다.: Level=%s, File=%s \n", currentConfig.Level, logFilePath)
}

// StartConfigMonitor ***************************************************************************
// ********** 기능		: 설정 모니터링을 시작
// ********** INPUT		: time.Duration (업데이트 간격)
// ********** OUTPUT		: 없음
// ********** 비고		: 주어진 간격으로 로그 설정을 업데이트
// **********************************************************************************************
func StartConfigMonitor(updateInterval time.Duration) {
	ticker := time.NewTicker(updateInterval)
	go func() {
		for range ticker.C {
			if shouldUpdateConfig() {
				fmt.Printf("[pkg/common/systemLog/systemLog.go] [StartConfigMonitor()] 로그 구성이 업데이트 실행. \n")
				updateLogConfig()
			} else {
				fmt.Printf("[pkg/common/systemLog/systemLog.go] [StartConfigMonitor()] 로그 구성이 업데이트 무시. \n")
			}
		}
	}()
}

// shouldUpdateConfig *******************************************************************************
// ********** 기능		: 로그 설정의 업데이트 필요 여부를 판단
// ********** INPUT		: 없음
// ********** OUTPUT		: bool (업데이트가 필요한 경우 true, 그렇지 않은 경우 false 반환)
// ********** 비고		: 현재 로그 레벨과 설정된 로그 레벨을 비교하여, 변경이 필요한지 판단합니다. 설정 파일에서 로그 레벨이
//   - 변경되었을 경우에만 true를 반환하여, 로그 설정을 업데이트해야 함을 나타냅니다. 잘못된 로그 레벨 설정은
//   - 변경을 시도하지 않으며, false를 반환합니다.
//
// ***************************************************************************************************
func shouldUpdateConfig() bool {
	configMutex.Lock()
	currentConfig := config.GlobalConfig.SystemLog
	configMutex.Unlock()

	level, err := logrus.ParseLevel(currentConfig.Level)
	if err != nil {
		fmt.Printf("[pkg/common/systemLog/systemLog.go] [shouldUpdateConfig()] 잘못된 로그 레벨: %v \n", err)
		return false
	}

	// 현재 로그 레벨과 새로운 로그 레벨을 비교합니다.
	if lastLogLevel != level {
		lastLogLevel = level // 새 로그 레벨을 저장합니다.
		return true
	}
	return false
}

// Infof **************************************************************************************
// ********** 기능       : 정보 레벨의 로그 메시지를 기록합니다.
// ********** INPUT      : format string, args ...interface{} (서식 문자열 및 서식에 맞는 변수들)
// ********** OUTPUT     : 없음
// ********** 비고       : 시스템이 올바르게 작동하는 동안의 일반적인 이벤트를 기록하기 위해 사용됩니다.
// *********************************************************************************************
func Infof(format string, args ...interface{}) {
	if !initialized {
		panic("[pkg/common/systemLog/systemLog.go] [Infof()] 시스템 로그가 초기화되지 않았습니다. InitSystemLog를 먼저 호출하세요.")
	}
	log.Infof(format, args...)
}

// Warnf **************************************************************************************
// ********** 기능       : 경고 레벨의 로그 메시지를 기록합니다.
// ********** INPUT      : format string, args ...interface{} (서식 문자열 및 서식에 맞는 변수들)
// ********** OUTPUT     : 없음
// ********** 비고       : 잠재적인 문제를 알리기 위해 사용됩니다. 시스템의 정상 작동에는 영향을 주지 않지만, 주의가 필요한 상황입니다.
// *********************************************************************************************
func Warnf(format string, args ...interface{}) {
	if !initialized {
		panic("[pkg/common/systemLog/systemLog.go] [Warnf()] 시스템 로그가 초기화되지 않았습니다. InitSystemLog를 먼저 호출하세요.")
	}
	log.Warnf(format, args...)
}

// Debugf *************************************************************************************
// ********** 기능       : 디버그 레벨의 로그 메시지를 기록합니다.
// ********** INPUT      : format string, args ...interface{} (서식 문자열 및 서식에 맞는 변수들)
// ********** OUTPUT     : 없음
// ********** 비고       : 개발 과정에서 문제를 진단하기 위한 상세한 정보를 제공합니다. 운영 환경에서는 일반적으로 비활성화됩니다.
// *********************************************************************************************
func Debugf(format string, args ...interface{}) {
	if !initialized {
		panic("[pkg/common/systemLog/systemLog.go] [Debugf()] 시스템 로그가 초기화되지 않았습니다. InitSystemLog를 먼저 호출하세요.")
	}
	log.Debugf(format, args...)
}

// Errorf **************************************************************************************
// ********** 기능       : 오류 레벨의 로그 메시지를 기록합니다.
// ********** INPUT      : format string, args ...interface{} (서식 문자열 및 서식에 맞는 변수들)
// ********** OUTPUT     : 없음
// ********** 비고       : 시스템의 정상적인 작동에 영향을 줄 수 있는 오류를 기록합니다. 처리되지 않은 예외, 시스템 오류 등이 이에 해당됩니다.
// **********************************************************************************************
func Errorf(format string, args ...interface{}) {
	if !initialized {
		panic("[pkg/common/systemLog/systemLog.go] [Errorf()] 시스템 로그가 초기화되지 않았습니다. InitSystemLog를 먼저 호출하세요.")
	}
	log.Errorf(format, args...)
}

// FatalF **************************************************************************************
// ********** 기능       : 치명적 오류 레벨의 로그 메시지를 기록하고 프로그램을 종료합니다.
// ********** INPUT      : format string, args ...interface{} (서식 문자열 및 서식에 맞는 변수들)
// ********** OUTPUT     : 없음
// ********** 비고       : 복구할 수 없는 심각한 문제가 발생했을 때 사용됩니다. 이 함수가 호출되면, 로그 기록 후 프로그램은 즉시 종료됩니다.
// **********************************************************************************************
func FatalF(format string, args ...interface{}) {
	if !initialized {
		panic("[pkg/common/systemLog/systemLog.go] [FatalF()] 시스템 로그가 초기화되지 않았습니다. InitSystemLog를 먼저 호출하세요.")
	}
	log.Fatalf(format, args...)
}

// RateLimitedInfof ****************************************************************************
// ********** 기능       : 주어진 키에 대해 5분에 한 번만 정보 로그를 기록합니다.
// ********** INPUT      : key string (로그 메시지를 구분하는 키),
//   - format string, args ...interface{} (서식 문자열 및 서식에 맞는 변수들)
//
// ********** OUTPUT     : 없음
// ********** 비고       : 로그 메시지의 과도한 반복을 방지하고, 중요한 정보 메시지만을 강조하기 위해 사용됩니다.
//   - 동일한 키에 대한 로그 메시지가 5분 이내에 반복하여 발생할 경우, 첫 번째 메시지만 기록되고
//   - 이후 메시지는 생략됩니다. 이는 로그의 과도한 증가를 방지하고 중요한 정보에 집중할 수 있게 합니다.
//
// ***********************************************************************************************
func RateLimitedInfof(key, format string, args ...interface{}) {
	now := time.Now()

	// 마지막 로그 시간을 가져옵니다. 없다면 초기값(시작 시간)을 설정합니다.
	val, _ := lastLogTimeMap.LoadOrStore(key, now)

	lastLogTime := val.(time.Time)

	// 현재 시간과 마지막 로그 시간의 차이가 5분 이상이라면 로그를 기록하고, 마지막 로그 시간을 업데이트합니다.
	if now.Sub(lastLogTime) >= 1*time.Minute {
		fullMessage := fmt.Sprintf(format, args...) // format과 args를 결합
		Infof(fullMessage)                          // 결합된 메시지를 Infof에 전달
		lastLogTimeMap.Store(key, now)
	}
}

// RateLimitedDebugf ****************************************************************************
// ********** 기능       : 주어진 키에 대해 5분에 한 번만 디버그 로그를 기록합니다.
// ********** INPUT      : key string (로그 메시지를 구분하는 키),
//   - format string, args ...interface{} (서식 문자열 및 서식에 맞는 변수들)
//
// ********** OUTPUT     : 없음
// ********** 비고       : 로그 메시지의 과도한 반복을 방지하고, 중요한 디버그 메시지만을 강조하기 위해 사용됩니다.
//
// ***********************************************************************************************
func RateLimitedDebugf(key, format string, args ...interface{}) {
	now := time.Now()
	val, _ := lastLogTimeMap.LoadOrStore(key, now)
	lastLogTime := val.(time.Time)

	if now.Sub(lastLogTime) >= 1*time.Minute {
		fullMessage := fmt.Sprintf(format, args...)
		Debugf(fullMessage) // Debugf 함수로 메시지 기록 (가정)
		lastLogTimeMap.Store(key, now)
	}
}

// RateLimitedWarnf ****************************************************************************
// ********** 기능       : 주어진 키에 대해 5분에 한 번만 경고 로그를 기록합니다.
// ********** INPUT      : key string (로그 메시지를 구분하는 키),
//   - format string, args ...interface{} (서식 문자열 및 서식에 맞는 변수들)
//
// ********** OUTPUT     : 없음
// ********** 비고       : 로그 메시지의 과도한 반복을 방지하고, 중요한 경고 메시지만을 강조하기 위해 사용됩니다.
//
// ***********************************************************************************************
func RateLimitedWarnf(key, format string, args ...interface{}) {
	now := time.Now()
	val, _ := lastLogTimeMap.LoadOrStore(key, now)
	lastLogTime := val.(time.Time)

	if now.Sub(lastLogTime) >= 1*time.Minute {
		fullMessage := fmt.Sprintf(format, args...)
		Warnf(fullMessage) // Warnf 함수로 메시지 기록 (가정)
		lastLogTimeMap.Store(key, now)
	}
}

// RateLimitedErrorf ****************************************************************************
// ********** 기능       : 주어진 키에 대해 5분에 한 번만 에러 로그를 기록합니다.
// ********** INPUT      : key string (로그 메시지를 구분하는 키),
//   - format string, args ...interface{} (서식 문자열 및 서식에 맞는 변수들)
//
// ********** OUTPUT     : 없음
// ********** 비고       : 로그 메시지의 과도한 반복을 방지하고, 중요한 에러 메시지만을 강조하기 위해 사용됩니다.
//   - 동일한 키에 대한 로그 메시지가 5분 이내에 반복하여 발생할 경우, 첫 번째 메시지만 기록되고
//   - 이후 메시지는 생략됩니다. 이는 로그의 과도한 증가를 방지하고 중요한 정보에 집중할 수 있게 합니다.
//
// ***********************************************************************************************
func RateLimitedErrorf(key, format string, args ...interface{}) {
	now := time.Now()

	// 마지막 로그 시간을 가져옵니다. 없다면 초기값(시작 시간)을 설정합니다.
	val, _ := lastLogTimeMap.LoadOrStore(key, now)

	lastLogTime := val.(time.Time)

	// 현재 시간과 마지막 로그 시간의 차이가 5분 이상이라면 로그를 기록하고, 마지막 로그 시간을 업데이트합니다.
	if now.Sub(lastLogTime) >= 1*time.Minute {
		fullMessage := fmt.Sprintf(format, args...) // format과 args를 결합
		Errorf(fullMessage)                         // 결합된 메시지를 Errorf에 전달
		lastLogTimeMap.Store(key, now)
	}
}

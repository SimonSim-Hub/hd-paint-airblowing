package time

import (
	"fmt"
	"time"
)

// GetCurrentTimeAsString *********************************************************************
// ********** 기능		: 현재 시간을 문자열 형태로 반환
// ********** INPUT		: 없음
// ********** OUTPUT	: string - "YYYY-MM-DD HH:MM:SS.mmm" 형식의 현재 시간 문자열
// ********** 비고		: 시간은 시스템의 로컬 시간대를 기준으로 함. 밀리초 단위까지 표시.
// ********************************************************************************************
func GetCurrentTimeAsString() string {
	currentTime := time.Now()
	return fmt.Sprintf("%d-%02d-%02d %02d:%02d:%02d.%03d",
		currentTime.Year(), currentTime.Month(), currentTime.Day(),
		currentTime.Hour(), currentTime.Minute(), currentTime.Second(), currentTime.Nanosecond()/1000000)
}

// GetCurrentTimeAsStringArg *********************************************************************
// ********** 기능		: 인자로 받은 시간을 문자열 형태로 반환
// ********** INPUT		: startTime time.Time
// ********** OUTPUT	: string - "YYYY-MM-DD HH:MM:SS.mmm" 형식의 현재 시간 문자열
// ********** 비고		: 시간은 시스템의 로컬 시간대를 기준으로 함. 밀리초 단위까지 표시.
// ********************************************************************************************
func GetCurrentTimeAsStringArg(startTime time.Time) string {
	return fmt.Sprintf("%d-%02d-%02d %02d:%02d:%02d.%03d",
		startTime.Year(), startTime.Month(), startTime.Day(),
		startTime.Hour(), startTime.Minute(), startTime.Second(), startTime.Nanosecond()/1000000)
}

package time

import (
	"fmt"
	"time"
)

// GetCurrentTimeAsString 함수는 현재 시간을 "YYYY-MM-DD HH:MM:SS MS" 형식의 문자열로 반환합니다.
func GetCurrentTimeAsString() string {
	currentTime := time.Now()
	return fmt.Sprintf("%d-%02d-%02d %02d:%02d:%02d.%03d",
		currentTime.Year(), currentTime.Month(), currentTime.Day(),
		currentTime.Hour(), currentTime.Minute(), currentTime.Second(), currentTime.Nanosecond()/1000000)
}

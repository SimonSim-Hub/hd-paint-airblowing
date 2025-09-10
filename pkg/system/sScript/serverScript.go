package sScript

import (
	"database/sql"
	"fmt"
	"iotedge-airblowing/pkg/common/sSystemLog"     // 시스템 로그 출력용 패키지
	"iotedge-airblowing/pkg/communication/sCommon" // 공유되는 태그 데이터가 저장된 맵
	"iotedge-airblowing/pkg/communication/sMcProtocol"
	"iotedge-airblowing/pkg/database/sPostgreSQL"
	"strconv"
	"strings"
	"time"
)

// 이전에 수신된 태그 값들을 저장하는 맵
// 태그 코드(string)를 키로, 마지막으로 수신한 값(string)을 저장함
var lastWatchedValues = map[string]string{}

// InitServerScript - 태그 감시 루틴을 주기적으로 실행하는 초기화 함수
// T000003 또는 T000006의 값이 변화되었을 때 관련된 태그 값 출력
func InitServerScript() {
	dbConfig := sPostgreSQL.DBConfig{
		Host:     "localhost",
		Port:     "5432",
		User:     "postgres",
		Password: "welcome1!",
		DBName:   "postgres",
		SSLMode:  "disable",
	}

	var clientDB *sql.DB // 외부에 선언

	// ✅ 별도 고루틴에서 DB 연결 (무한 재시도)
	go func() {
		clientDB = sPostgreSQL.NewDBClient(dbConfig)
		sSystemLog.Fmt("클라이언트 DB 연결 성공")
	}()

	go func() {
		for {
			if clientDB != nil {
				break
			}
			sSystemLog.Fmt("DB 연결 대기 중...")
			time.Sleep(500 * time.Millisecond)
		}

		// 연결되었을 때 감시 루프 시작
		for {
			startAirblowingPlcInterface([]string{"T000003", "T000006"}, clientDB)
			onLoadingRfidDataChanged([]string{"T000001", "T000002"}, clientDB)
			time.Sleep(100 * time.Millisecond)
		}
	}()

	// MCProtocol Write 워커 시작
	sMcProtocol.StartMCWriteWorker()

	// 얼라이브 체크 제어 변수 공유를 위한 채널 사용
	startAliveCh := make(chan struct{})

	// 얼라이브 체크 루프
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		aliveState := 0
		started := false

		for {
			select {
			case <-startAliveCh:
				started = true
				sSystemLog.Infof("[ALIVE_REQ] 얼라이브 체크 시작됨")
			case <-ticker.C:
				if started {
					aliveState ^= 1 // 0과 1을 토글
					// sSystemLog.Fmt("[ALIVE_REQ] 출력 값: %d", aliveState)
					tagCode := "T000009"
					sMcProtocol.EnqueueMCWrite(tagCode, strconv.Itoa(aliveState))
				}
			}
		}
	}()

	// 외부에서 얼라이브 체크를 시작하도록 트리거
	go func() {
		time.Sleep(5 * time.Second) // 예시: 5초 후 시작
		startAliveCh <- struct{}{}
	}()

	// T000009 감시 루틴 - 값이 5초 동안 변하지 않으면 경고 로그 출력 + 1초마다 현재값 출력
	go func() {
		var lastValue string
		var lastChangeTime = time.Now()

		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			raw, ok := sCommon.CurrentTagDataMap.Load("T000010")
			if !ok {
				continue
			}

			currValue := stringify(raw.(sCommon.TagData).Value)
			sSystemLog.Debugf("[ALIVE_SEQ] 현재값: %s", currValue)

			if currValue != lastValue {
				lastValue = currValue
				lastChangeTime = time.Now()
				continue
			}

			if time.Since(lastChangeTime) > 5*time.Second {
				sSystemLog.Fmt("[ALIVE_SEQ] T000010 값이 5초 이상 변하지 않았습니다. 현재값: %s", currValue)
				lastChangeTime = time.Now() // 중복 로그 방지용 초기화
			}
		}
	}()
}

// onLoadingRfidDataChanged 도장 라인 히스토리 테이블 저장
func onLoadingRfidDataChanged(codes []string, clientDB *sql.DB) {
	for _, code := range codes {
		// 현재 값 조회
		raw, ok := sCommon.CurrentTagDataMap.Load(code)
		if !ok {
			continue
		}

		currentValue := raw.(sCommon.TagData).Value
		currStr := stringify(currentValue)

		// 마지막 값과 비교
		lastStr := lastWatchedValues[code]
		lastWatchedValues[code] = currStr // 최신값은 항상 저장

		// 최초 수신 or 동일값이면 무시
		if currStr == lastStr {
			continue
		}

		// 변화 감지 로그
		sSystemLog.Infof("[RFID 데이터 변화 감지] 코드: %s, 이전값: %s → 현재값: %s", code, lastStr, currStr)

		// 기본값 설정
		hangerNo := "null"
		productCode := "null"
		lotNo := "null"
		serialNo := "null"
		antennaNo := 0
		processStep := 0

		// 안테나 번호 설정
		switch code {
		case "T000001":
			antennaNo = 1
			processStep = 4
		case "T000002":
			antennaNo = 2
			processStep = 5
		}

		// 문자열 파싱
		trimmed := strings.TrimSpace(strings.TrimRight(currStr, "\x00"))
		if trimmed != "" {
			// LOT 제거
			lotIndex := strings.Index(trimmed, "LOT")
			if lotIndex != -1 {
				trimmed = trimmed[:lotIndex] + trimmed[lotIndex+3:]
			}

			parts := strings.Split(trimmed, "%")
			switch len(parts) {
			case 5:
				hangerNo = parts[0]
				productCode = parts[1]
				lotNo = parts[2]
				serialNo = parts[3]
			case 4:
				hangerNo = parts[0]
				productCode = parts[1]
				lotNo = parts[2]
				serialNo = parts[3]
			case 3:
				hangerNo = parts[0]
				productCode = parts[1]
				serialNo = parts[2]
			case 1:
				hangerNo = parts[0]
			default:
				sSystemLog.Warnf("⚠️ 데이터 포맷 오류: %s → %q (len=%d)", code, trimmed, len(parts))
			}
		}

		// 출력 로그
		sSystemLog.Fmt("  └─ 안테나번호  = %d", antennaNo)
		sSystemLog.Fmt("  └─ %s 행거번호: %s", code, hangerNo)
		sSystemLog.Fmt("  └─ %s 제품코드: %s", code, productCode)
		sSystemLog.Fmt("  └─ %s 롯트번호: %s", code, lotNo)
		sSystemLog.Fmt("  └─ %s 시퀀스:   %s", code, serialNo)
		sSystemLog.Fmt("  └─ %s 프로세스 스텝:   %d", code, processStep)

		insertIotedgePaingRfidHistory(clientDB, hangerNo, productCode, lotNo, serialNo, processStep)
	}
}

// startAirblowingPlcInterface - 특정 태그들의 값 변화를 감지하고 조건에 맞게 로그를 출력하는 함수
func startAirblowingPlcInterface(codes []string, clientDB *sql.DB) {
	for _, code := range codes {
		raw, ok := sCommon.CurrentTagDataMap.Load(code)
		if !ok {
			sSystemLog.Warnf("⚠️ 태그 로드 실패: code=%s", code)
			continue
		}

		currentValue := raw.(sCommon.TagData).Value
		currStr := stringify(currentValue)

		lastStr := lastWatchedValues[code]
		lastWatchedValues[code] = currStr // 최신값 저장

		// 동일 값 무시
		if currStr == lastStr {
			sSystemLog.Debugf("ℹ️ 값 변동 없음 (무시): code=%s, value=%s", code, currStr)
			continue
		}

		currInt, err1 := strconv.Atoi(currStr)
		prevInt, err2 := strconv.Atoi(lastStr)

		if err1 != nil || err2 != nil {
			sSystemLog.Warnf("⚠️ 문자열→정수 변환 실패: code=%s, prev='%s', curr='%s'", code, lastStr, currStr)
			continue
		}

		// ❌ 출력 제외 조건
		if prevInt == 0 && currInt > 0 {
			sSystemLog.Debugf("ℹ️ 조건 불충족(0→양수): code=%s, prev=%d, curr=%d", code, prevInt, currInt)
			continue
		}
		if prevInt > 0 && currInt == 0 {
			sSystemLog.Debugf("ℹ️ 조건 불충족(양수→0): code=%s, prev=%d, curr=%d", code, prevInt, currInt)
			continue
		}
		if prevInt < 1000 && currInt >= 1000 {
			sSystemLog.Debugf("ℹ️ 조건 불충족(1000 이상): code=%s, prev=%d, curr=%d", code, prevInt, currInt)
			continue
		}

		// ✅ 조건 통과
		sSystemLog.Infof("✅ [태그 변화 감지] code=%s, prev=%d → curr=%d", code, prevInt, currInt)

		var dataTagCode string
		switch code {
		case "T000003":
			dataTagCode = "T000001"
		case "T000006":
			dataTagCode = "T000002"
		default:
			sSystemLog.Warnf("⚠️ 알 수 없는 트리거 태그: code=%s", code)
			continue
		}

		rawData, ok := sCommon.CurrentTagDataMap.Load(dataTagCode)
		if !ok {
			sSystemLog.Warnf("⚠️ 데이터 태그 로드 실패: code=%s", dataTagCode)
			continue
		}

		data := rawData.(sCommon.TagData)
		val := data.Value

		strVal, ok := val.(string)
		if !ok {
			sSystemLog.Warnf("⚠️ 데이터 변환 실패: 태그 %s 값이 문자열이 아님", dataTagCode)
			continue
		}

		trimmed := strings.TrimSpace(strings.TrimRight(strVal, "\x00"))
		trimmed = strings.Replace(trimmed, "LOT", "", 1)

		sSystemLog.Infof("🔍 수신된 태그 데이터 (%s): %q", dataTagCode, trimmed)

		// 기본값
		hangerNo, productCode, lotNo, serialNo := "null", "null", "null", "null"

		antennaNo := "0"
		switch code {
		case "T000003":
			antennaNo = "1"
		case "T000006":
			antennaNo = "2"
		}

		if trimmed != "" {
			parts := strings.Split(trimmed, "%")
			switch len(parts) {
			case 5:
				hangerNo = parts[0]
				productCode = parts[1]
				lotNo = parts[2]
				serialNo = parts[3]
			case 4:
				hangerNo = parts[0]
				productCode = parts[1]
				lotNo = parts[2]
				serialNo = parts[3]
			case 3:
				hangerNo = parts[0]
				productCode = parts[1]
				serialNo = parts[2]
			case 1:
				hangerNo = parts[0]
			default:
				sSystemLog.Warnf("⚠️ 데이터 포맷 오류: %s (%s) = %q (len=%d)", dataTagCode, data.TagInfo.Name, trimmed, len(parts))
			}

			sSystemLog.Infof("📤 PLC 인터페이스 호출: antenna=%s, hanger=%s, product=%s, lot=%s, serial=%s",
				antennaNo, hangerNo, productCode, lotNo, serialNo)

			airblowingPLCInterface(antennaNo, hangerNo, productCode, lotNo, serialNo, clientDB)
		} else {
			sSystemLog.Warnf("⚠️ 수신 문자열이 비어 있음 → 안테나 행거번호 999, 구분코드 98 전달")
			airblowingPLCInterface(antennaNo, "999", productCode, lotNo, serialNo, clientDB)
		}
	}
}

func airblowingPLCInterface(antennaNo string, hangerNo string, productCode string, lotNo string, serialNo string, clientDB *sql.DB) {
	// 기본값 설정
	teachingType := "98"

	// productCode가 유효한 경우에만 조회
	if productCode != "null" {
		err := clientDB.QueryRow("SELECT registration_no FROM iotedge_paint_rfid_master WHERE product_code = $1", productCode).Scan(&teachingType)
		if err != nil {
			sSystemLog.Warnf("  ⚠️ 등록번호 조회 실패: product_code=%s, 오류=%v", productCode, err)
			teachingType = "조회실패"
		} else {
			sSystemLog.Infof("  🔍 등록번호 조회 성공: product_code=%s → registration_no=%s", productCode, teachingType)
		}
	} else {
		sSystemLog.Warnf("  ℹ️ productCode가 null이므로 등록번호 조회 생략")
	}

	// 결과코드 조합
	resultCode := fmt.Sprintf("%s%s", hangerNo, teachingType)

	// 상세 로그 출력
	sSystemLog.Fmt("📦 [PLC 인터페이스 데이터 파싱 결과]")
	sSystemLog.Fmt("  └─ 안테나번호    = %s", antennaNo)
	sSystemLog.Fmt("  └─ 헹거번호      = %s", hangerNo)
	sSystemLog.Fmt("  └─ 품목코드      = %s", productCode)
	sSystemLog.Fmt("  └─ 롯트번호      = %s", lotNo)
	sSystemLog.Fmt("  └─ 시리얼번호    = %s", serialNo)
	sSystemLog.Fmt("  └─ 티칭구분      = %s", teachingType)
	sSystemLog.Fmt("  └─ 결과코드      = %s", resultCode)

	// 태그 쓰기
	switch antennaNo {
	case "1":
		sSystemLog.Infof("  📝 안테나 1 - 태그 쓰기 시작")
		sSystemLog.Infof("    → T000005 = %s (티칭코드)", teachingType)
		sSystemLog.Infof("    → T000004 = %s (헹거번호)", hangerNo)
		sSystemLog.Infof("    → T000011 = %s (품목코드)", productCode)

		sMcProtocol.EnqueueMCWrite("T000005", teachingType)
		sMcProtocol.EnqueueMCWrite("T000004", hangerNo)
		sMcProtocol.EnqueueMCWrite("T000011", productCode)

	case "2":
		sSystemLog.Infof("  📝 안테나 2 - 태그 쓰기 시작")
		sSystemLog.Infof("    → T000008 = %s (티칭코드)", teachingType)
		sSystemLog.Infof("    → T000007 = %s (헹거번호)", hangerNo)
		sSystemLog.Infof("    → T000012 = %s (품목코드)", productCode)

		sMcProtocol.EnqueueMCWrite("T000008", teachingType)
		sMcProtocol.EnqueueMCWrite("T000007", hangerNo)
		sMcProtocol.EnqueueMCWrite("T000012", productCode)

	default:
		sSystemLog.Errorf("  ❌ 잘못된 안테나번호: %s → 태그 쓰기 중단", antennaNo)
		return
	}
}

// 중복 데이터 확인 함수
func checkDuplicateData(clientDB *sql.DB, hangerNo, productCode, lotNo, serialNo string, processStep int) bool {
	query := `
        SELECT EXISTS (
            SELECT 1 FROM public.iotedge_paint_rfid_history 
            WHERE hanger_no = $1 AND product_code = $2 
            AND lot_no = $3 AND sequence_no = $4 AND process_step = $5
        )
    `

	var exists bool
	err := clientDB.QueryRow(query, hangerNo, productCode, lotNo, serialNo, processStep).Scan(&exists)
	if err != nil {
		sSystemLog.Errorf("❌ 중복 체크 오류: %v", err)
		return false
	}

	return exists
}

// RFID 데이터 저장 함수 (중복 체크 후 실행)
func insertIotedgePaingRfidHistory(clientDB *sql.DB, hangerNo, productCode, lotNo, serialNo string, processStep int) {
	// 중복 체크
	if checkDuplicateData(clientDB, hangerNo, productCode, lotNo, serialNo, processStep) {
		sSystemLog.Fmt("⚠️ 이미 처리된 데이터: 행거번호=%s, 제품코드=%s, 롯트번호=%s, 시리얼넘버=%s, 프로세스 스텝=%d",
			hangerNo, productCode, lotNo, serialNo, processStep)
		return
	}

	// 중복이 없으면 데이터 저장
	query := `
        INSERT INTO public.iotedge_paint_rfid_history 
        (otime, hanger_no, lot_no, product_code, sequence_no, process_step, is_active)
        VALUES (NOW(), $1, $2, $3, $4, $5, false)
    `

	_, err := clientDB.Exec(query, hangerNo, lotNo, productCode, serialNo, processStep)
	if err != nil {
		sSystemLog.Errorf("❌ RFID 데이터 삽입 오류: %v", err)
	} else {
		sSystemLog.Fmt("✅ RFID 데이터 저장 완료: 행거번호=%s, 제품코드=%s, 롯트번호=%s, 시리얼넘버=%s, 프로세스 스텝=%d",
			hangerNo, productCode, lotNo, serialNo, processStep)
	}
}

// stringify - 다양한 타입을 문자열로 변환하는 유틸 함수
func stringify(v interface{}) string {
	switch val := v.(type) {
	case string:
		return val
	case uint:
		return strconv.FormatUint(uint64(val), 10)
	case uint8:
		return strconv.FormatUint(uint64(val), 10)
	case uint16:
		return strconv.FormatUint(uint64(val), 10)
	case uint32:
		return strconv.FormatUint(uint64(val), 10)
	case uint64:
		return strconv.FormatUint(val, 10)
	case int:
		return strconv.Itoa(val)
	case int64:
		return strconv.FormatInt(val, 10)
	default:
		return ""
	}
}

package workers

import (
	"iotedge-master/pkg/common/globals/deviceInfo"
	"iotedge-master/pkg/config"
	"iotedge-master/pkg/database/postgreSQL"
)

type TagDataDBInsertRequest struct {
	Tag         config.Tag
	ScaledValue interface{}
	Otime       string
}

var (
	TagDataDBInsertQueue = make(chan TagDataDBInsertRequest, 10000)
)

// InitTagDataDBInsertDBWorkers *********************************************************************
// ********** 기능		: 태그 데이터 DB 삽입 워커를 초기화합니다.
// ********** INPUT		: 없음
// ********** OUTPUT	: 없음
// ********** 비고		: 고루틴을 사용하여 병렬로 DB 삽입 작업을 처리합니다.
// **************************************************************************************************
func InitTagDataDBInsertDBWorkers() {
	log.Infof("태그 데이터 DB 삽입 워커 초기화 시작") // 초기화 로그는 일반적으로 한 번만 발생하므로 Throttle을 사용하지 않음
	for i := 0; i < 5; i++ {
		go TagDataDBInsertDBWorker()
		log.Debugf("[pkg/workers/tagDataDBInsertWorker.go] [InitTagDataDBInsertDBWorkers] DB 삽입 워커 #%d 시작됨", i) // 작업자 시작 로그는 빈번하지 않으므로 Throttle을 사용하지 않음
	}
}

// TagDataDBInsertDBWorker **************************************************************************
// ********** 기능		: 태그 데이터 DB 삽입 요청을 처리합니다.
// ********** INPUT		: 없음
// ********** OUTPUT	: 없음
// ********** 비고		: TagDataDBInsertQueue 채널에서 요청을 받아 데이터베이스에 삽입합니다.
// **************************************************************************************************
func TagDataDBInsertDBWorker() {
	for request := range TagDataDBInsertQueue {
		log.Debugf("[pkg/workers/tagDataDBInsertWorker.go] [TagDataDBInsertDBWorker] [%s] 태그에 대한 DB 삽입 작업 시작", request.Tag.Name) // 작업 시작 로그는 Throttle을 사용하지 않음
		DBInsertTagDataToDatabase(request.Tag, request.ScaledValue, request.Otime)
	}
}

// DBInsertTagDataToDatabase ************************************************************************
// ********** 기능		: 데이터베이스에 태그 데이터를 삽입합니다.
// ********** INPUT		: tag - 삽입할 태그, newValue - 새로운 값, otime - 측정된 시간
// ********** OUTPUT	: 없음
// ********** 비고		: 삽입 실패 시 에러 로그를 기록합니다.
// **************************************************************************************************
func DBInsertTagDataToDatabase(tag config.Tag, newValue interface{}, otime string) {
	dbConfig := postgreSQL.DBConfig{
		Host:     "127.0.0.1",
		Port:     "5432",
		User:     "postgres",
		Password: "welcome1!",
		DBName:   "postgres",
	}

	db := postgreSQL.NewDBClient(dbConfig)

	defer postgreSQL.CloseDBClient(db)

	log.Debugf("[pkg/workers/tagDataDBInsertWorker.go] [DBInsertTagDataToDatabase] [%s] DB에 데이터 저장 시도 중", tag.Name) // 반복될 위험이 있는 로그에 Throttle 적용

	_, err := db.Exec("INSERT INTO sensor_data_tt (otime, mac, name, value) VALUES ($1, $2, $3, $4)", otime, deviceInfo.MACAddress, tag.Name, newValue)
	if err != nil {
		log.Errorf("[pkg/workers/tagDataDBInsertWorker.go] [DBInsertTagDataToDatabase] 데이터 삽입 실패: %v", err)
		return
	}

	log.Debugf("[pkg/workers/tagDataDBInsertWorker.go] [DBInsertTagDataToDatabase] [%s] 데이터가 DB에 성공적으로 삽입됨", tag.Name)
}

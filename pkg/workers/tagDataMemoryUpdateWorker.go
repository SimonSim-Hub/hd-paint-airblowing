package workers

import (
	"iotedge-master/pkg/config"
	"sync"
)

type TagDataMemoryUpdateRequest struct {
	Tag         config.Tag
	ScaledValue interface{}
	Otime       string
}

var (
	TagDataMemoryUpdateQueue = make(chan TagDataMemoryUpdateRequest, 10000)
	CurrentTags              = make(map[string]TagState)
	OldTags                  = make(map[string]TagState)
	mu                       sync.Mutex
)

type TagState struct {
	config.Tag
	Value interface{}
}

func InitTagDataMemoryUpdateWorkers() {
	for i := 0; i < 5; i++ {
		go TagDataMemoryUpdateWorkers()
	}
}

func TagDataMemoryUpdateWorkers() {
	for request := range TagDataMemoryUpdateQueue {
		UpdateTagDataInMemory(request.Tag, request.ScaledValue)
	}
}

func UpdateTagDataInMemory(tag config.Tag, newValue interface{}) {
	mu.Lock()
	defer mu.Unlock()

	tagName := tag.Name

	if current, exists := CurrentTags[tagName]; exists {
		OldTags[tagName] = current
	}
	CurrentTags[tagName] = TagState{Tag: tag, Value: newValue}
}

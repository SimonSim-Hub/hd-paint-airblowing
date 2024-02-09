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

// InitCurrentTagMemoryUpdateWorkers initializes the worker queue for updating current tag states in memory.
func InitTagDataMemoryUpdateWorkers() {
	for i := 0; i < 5; i++ {
		go TagDataMemoryUpdateWorkers()
	}
}

// CurrentTagMemoryUpdateWorker processes data from its own queue and updates current tag states in memory.
func TagDataMemoryUpdateWorkers() {
	for request := range TagDataMemoryUpdateQueue {
		UpdateTagDataInMemory(request.Tag, request.ScaledValue)
	}
}

// UpdateCurrentTagStateInMemory updates the current and old tag states in memory.
func UpdateTagDataInMemory(tag config.Tag, newValue interface{}) {
	mu.Lock()
	defer mu.Unlock()

	tagName := tag.Name

	if current, exists := CurrentTags[tagName]; exists {
		OldTags[tagName] = current
	}
	CurrentTags[tagName] = TagState{Tag: tag, Value: newValue}

	// 모든 현재 태그 상태와 이전 태그 상태를 콘솔에 출력
	/*fmt.Println("Current Tags State:")
	for name, state := range CurrentTags {
		fmt.Printf("  %s: %v\n", name, state.Value)
	}
	fmt.Println("Old Tags State:")
	for name, state := range OldTags {
		fmt.Printf("  %s: %v\n", name, state.Value)
	}*/
}

package concurrent

import (
	"fmt"
	"sync"
	"time"
)

var (
	idempoMutex      sync.Mutex
	IdempotencyStore = make(map[string]string)
)

// EnrollCourseIdempotent memastikan proses idempotent berdasarkan key
func EnrollCourseIdempotent(key string) string {
	idempoMutex.Lock()
	result, exists := IdempotencyStore[key]
	idempoMutex.Unlock()
	if exists {
		return result
	}
	// Simulasi proses hanya untuk goroutine pertama
	time.Sleep(1500 * time.Millisecond)
	newResult := fmt.Sprintf("Enrollment sukses untuk %s", key)
	idempoMutex.Lock()
	IdempotencyStore[key] = newResult
	idempoMutex.Unlock()
	return newResult
}

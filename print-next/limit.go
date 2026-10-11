package printnext

import (
	"sync"
	"time"
)

const loginAttempts = 10

type attemptLimit struct {
	mu    sync.Mutex
	start time.Time
	count int
}

func (limit *attemptLimit) allow() bool {
	limit.mu.Lock()
	defer limit.mu.Unlock()
	if time.Since(limit.start) >= time.Minute {
		limit.start = time.Now()
		limit.count = 0
	}
	limit.count++
	return limit.count <= loginAttempts
}

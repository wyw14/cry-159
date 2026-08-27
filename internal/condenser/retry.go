package condenser

import (
	"context"
	"errors"
	"sync"
	"time"
)

type RetryLoop struct {
	mu sync.RWMutex
	activeTimers int
	attempts int
}

func NewRetryLoop() *RetryLoop {
	return &RetryLoop{}
}

func (r *RetryLoop) WaitForStable(ctx context.Context, pressure <-chan bool, delay time.Duration, maxAttempts int) error {
	if pressure == nil || delay <= 0 || maxAttempts <= 0 {
		return errors.New("retry settings are invalid")
	}
	for attempt := 0; attempt < maxAttempts; attempt++ {
		r.mu.Lock()
		r.attempts++
		r.activeTimers++
		r.mu.Unlock()
		timer := time.After(delay)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case stable := <-pressure:
			if stable {
				return nil
			}
		case <-timer:
			r.timerDone()
		}
	}
	return errors.New("condenser pressure did not stabilize")
}

func (r *RetryLoop) timerDone() {
	r.mu.Lock()
	r.activeTimers--
	r.mu.Unlock()
}

func (r *RetryLoop) Metrics() (int, int) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.attempts, r.activeTimers
}

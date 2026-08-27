package miscella

import (
	"errors"
	"sync"

	"oilseed/internal/model"
)

type FlowStatus struct {
	RouteID string `json:"route_id"`
	LastSequence uint64 `json:"last_sequence"`
	Stable bool `json:"stable"`
	LitersPerMinute int `json:"liters_per_minute"`
}

type RouteTracker struct {
	mu sync.RWMutex
	status map[string]FlowStatus
	stableSamples int
	counts map[string]int
}

func NewRouteTracker(stableSamples int) (*RouteTracker, error) {
	if stableSamples <= 0 {
		return nil, errors.New("stable sample count must be positive")
	}
	return &RouteTracker{status: map[string]FlowStatus{}, stableSamples: stableSamples, counts: map[string]int{}}, nil
}

func (t *RouteTracker) Observe(frame model.FlowFrame) error {
	if err := frame.Validate(); err != nil {
		return err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	current := t.status[frame.RouteID]
	if current.LastSequence > 0 && frame.Sequence != current.LastSequence+1 {
		t.counts[frame.RouteID] = 0
		return errors.New("flow sequence gap")
	}
	if current.LitersPerMinute == frame.LitersPerMinute {
		t.counts[frame.RouteID]++
	} else {
		t.counts[frame.RouteID] = 1
	}
	current.RouteID = frame.RouteID
	current.LastSequence = frame.Sequence
	current.LitersPerMinute = frame.LitersPerMinute
	current.Stable = t.counts[frame.RouteID] >= t.stableSamples
	t.status[frame.RouteID] = current
	return nil
}

func (t *RouteTracker) Status(routeID string) (FlowStatus, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	status, exists := t.status[routeID]
	return status, exists
}

func (t *RouteTracker) Reset(routeID string) {
	t.mu.Lock()
	delete(t.status, routeID)
	delete(t.counts, routeID)
	t.mu.Unlock()
}

package service

import (
	"sync"
	"time"
)

type MetricsSnapshot struct {
	Requests uint64 `json:"requests"`
	Failures uint64 `json:"failures"`
	CampaignsStarted uint64 `json:"campaigns_started"`
	TimerAttempts int `json:"timer_attempts"`
	ActiveTimers int `json:"active_timers"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Metrics struct {
	mu sync.RWMutex
	snapshot MetricsSnapshot
}

func NewMetrics(now time.Time) *Metrics {
	return &Metrics{snapshot: MetricsSnapshot{UpdatedAt: now.UTC()}}
}

func (m *Metrics) Request(now time.Time) {
	m.mu.Lock()
	m.snapshot.Requests++
	m.snapshot.UpdatedAt = now.UTC()
	m.mu.Unlock()
}

func (m *Metrics) Failure(now time.Time) {
	m.mu.Lock()
	m.snapshot.Failures++
	m.snapshot.UpdatedAt = now.UTC()
	m.mu.Unlock()
}

func (m *Metrics) CampaignStarted(now time.Time) {
	m.mu.Lock()
	m.snapshot.CampaignsStarted++
	m.snapshot.UpdatedAt = now.UTC()
	m.mu.Unlock()
}

func (m *Metrics) Timers(attempts, active int, now time.Time) {
	m.mu.Lock()
	m.snapshot.TimerAttempts = attempts
	m.snapshot.ActiveTimers = active
	m.snapshot.UpdatedAt = now.UTC()
	m.mu.Unlock()
}

func (m *Metrics) Snapshot() MetricsSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.snapshot
}

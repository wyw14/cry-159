package extractor

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type State string

const (
	StateIdle State = "idle"
	StateFilling State = "filling"
	StateExtracting State = "extracting"
	StateDraining State = "draining"
	StateStopped State = "stopped"
	StateFaulted State = "faulted"
)

type Snapshot struct {
	Name string `json:"name"`
	State State `json:"state"`
	CampaignID string `json:"campaign_id"`
	Revision uint64 `json:"revision"`
	UpdatedAt time.Time `json:"updated_at"`
	Fault string `json:"fault,omitempty"`
}

type Listener func(Snapshot)

type StateMachine struct {
	mu sync.RWMutex
	snapshot Snapshot
	listeners []Listener
}

func NewStateMachine(name string, now time.Time) (*StateMachine, error) {
	if name == "" || now.IsZero() {
		return nil, errors.New("extractor name and time are required")
	}
	return &StateMachine{snapshot: Snapshot{Name: name, State: StateIdle, Revision: 1, UpdatedAt: now.UTC()}}, nil
}

func (m *StateMachine) Snapshot() Snapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.snapshot
}

func (m *StateMachine) AddListener(listener Listener) error {
	if listener == nil {
		return errors.New("extractor listener is required")
	}
	m.mu.Lock()
	m.listeners = append(m.listeners, listener)
	m.mu.Unlock()
	return nil
}

func (m *StateMachine) Transition(next State, campaignID string, now time.Time) error {
	m.mu.Lock()
	if !validTransition(m.snapshot.State, next) {
		current := m.snapshot.State
		m.mu.Unlock()
		return fmt.Errorf("invalid extractor transition %s to %s", current, next)
	}
	if next != StateIdle && next != StateStopped && campaignID == "" {
		m.mu.Unlock()
		return errors.New("active extractor state requires campaign id")
	}
	m.snapshot.State = next
	m.snapshot.CampaignID = campaignID
	m.snapshot.Revision++
	m.snapshot.UpdatedAt = now.UTC()
	if next != StateFaulted {
		m.snapshot.Fault = ""
	}
	snapshot := m.snapshot
	listeners := append([]Listener(nil), m.listeners...)
	m.mu.Unlock()
	// Listeners are notified without holding the write lock so they may safely
	// re-enter the state machine (e.g. to read a snapshot) without deadlocking.
	for _, listener := range listeners {
		listener(snapshot)
	}
	return nil
}

func (m *StateMachine) Fault(campaignID string, cause error, now time.Time) {
	m.mu.Lock()
	m.snapshot.State = StateFaulted
	m.snapshot.CampaignID = campaignID
	m.snapshot.Revision++
	m.snapshot.UpdatedAt = now.UTC()
	if cause != nil {
		m.snapshot.Fault = cause.Error()
	}
	snapshot := m.snapshot
	listeners := append([]Listener(nil), m.listeners...)
	m.mu.Unlock()
	for _, listener := range listeners {
		listener(snapshot)
	}
}

func validTransition(current, next State) bool {
	switch current {
	case StateIdle:
		return next == StateFilling
	case StateFilling:
		return next == StateExtracting || next == StateFaulted
	case StateExtracting:
		return next == StateDraining || next == StateFaulted
	case StateDraining:
		return next == StateStopped || next == StateFaulted
	case StateStopped:
		return next == StateIdle
	case StateFaulted:
		return next == StateStopped
	default:
		return false
	}
}

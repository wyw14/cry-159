package interlock

import (
	"errors"
	"sort"
	"sync"
	"time"
)

type ShutdownAction struct {
	Device string `json:"device"`
	Reason string `json:"reason"`
	Completed bool `json:"completed"`
	CompletedAt time.Time `json:"completed_at"`
}

type ShutdownPlan struct {
	mu sync.RWMutex
	actions map[string]ShutdownAction
}

func NewShutdownPlan(devices ...string) (*ShutdownPlan, error) {
	plan := &ShutdownPlan{actions: map[string]ShutdownAction{}}
	for _, device := range devices {
		if device == "" {
			return nil, errors.New("shutdown device is required")
		}
		if _, exists := plan.actions[device]; exists {
			return nil, errors.New("duplicate shutdown device")
		}
		plan.actions[device] = ShutdownAction{Device: device}
	}
	return plan, nil
}

func (p *ShutdownPlan) Complete(device, reason string, now time.Time) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	action, exists := p.actions[device]
	if !exists {
		return errors.New("shutdown device is not registered")
	}
	if action.Completed {
		return errors.New("shutdown action already completed")
	}
	action.Reason = reason
	action.Completed = true
	action.CompletedAt = now.UTC()
	p.actions[device] = action
	return nil
}

func (p *ShutdownPlan) Pending() []string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	result := []string{}
	for device, action := range p.actions {
		if !action.Completed {
			result = append(result, device)
		}
	}
	sort.Strings(result)
	return result
}

func (p *ShutdownPlan) Actions() []ShutdownAction {
	p.mu.RLock()
	defer p.mu.RUnlock()
	result := make([]ShutdownAction, 0, len(p.actions))
	for _, action := range p.actions {
		result = append(result, action)
	}
	sort.Slice(result, func(left, right int) bool {
		return result[left].Device < result[right].Device
	})
	return result
}

package interlock

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type Detector interface {
	Name() string
	Check() error
}

type Permit struct {
	mu sync.RWMutex
	detectors []Detector
	lastChecked time.Time
	lastFailure string
}

func NewPermit(detectors ...Detector) (*Permit, error) {
	for _, detector := range detectors {
		if detector == nil {
			return nil, errors.New("nil detector")
		}
	}
	return &Permit{detectors: append([]Detector(nil), detectors...)}, nil
}

func (p *Permit) Add(detector Detector) error {
	if detector == nil {
		return errors.New("nil detector")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, current := range p.detectors {
		if current.Name() == detector.Name() {
			return errors.New("detector already registered")
		}
	}
	p.detectors = append(p.detectors, detector)
	return nil
}

func (p *Permit) Evaluate(ctx context.Context, now time.Time) error {
	p.mu.RLock()
	detectors := append([]Detector(nil), p.detectors...)
	p.mu.RUnlock()
	for _, detector := range detectors {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if err := detector.Check(); err != nil {
			p.record(now, fmt.Sprintf("%s: %v", detector.Name(), err))
			return fmt.Errorf("interlock %s: %w", detector.Name(), err)
		}
	}
	p.record(now, "")
	return nil
}

func (p *Permit) record(now time.Time, failure string) {
	p.mu.Lock()
	p.lastChecked = now.UTC()
	p.lastFailure = failure
	p.mu.Unlock()
}

func (p *Permit) Status() (time.Time, string, int) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.lastChecked, p.lastFailure, len(p.detectors)
}

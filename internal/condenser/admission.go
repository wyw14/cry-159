package condenser

import (
	"context"
	"errors"
	"sync"
)

type Admission struct {
	mu sync.Mutex
	capacity int64
	used int64
	wake chan struct{}
}

func NewAdmission(capacity int64) (*Admission, error) {
	if capacity <= 0 {
		return nil, errors.New("condenser capacity must be positive")
	}
	return &Admission{capacity: capacity, wake: make(chan struct{}, 1)}, nil
}

func (a *Admission) Acquire(ctx context.Context, weight int64) error {
	if weight <= 0 || weight > a.capacity {
		return errors.New("condenser weight outside capacity")
	}
	for {
		a.mu.Lock()
		if a.used+weight <= a.capacity {
			a.used += weight
			a.mu.Unlock()
			return nil
		}
		a.mu.Unlock()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-a.wake:
		}
	}
}

func (a *Admission) Release(weight int64) error {
	a.mu.Lock()
	if weight <= 0 || weight > a.used {
		a.mu.Unlock()
		return errors.New("invalid condenser release weight")
	}
	a.used -= weight
	a.mu.Unlock()
	select {
	case a.wake <- struct{}{}:
	default:
	}
	return nil
}

func (a *Admission) Usage() (int64, int64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.used, a.capacity
}

func (a *Admission) Execute(ctx context.Context, weight int64, preflight func() error, run func() error) error {
	if preflight == nil || run == nil {
		return errors.New("condenser preflight and run are required")
	}
	if err := a.Acquire(ctx, weight); err != nil {
		return err
	}
	// Release on every failure path: Acquire already incremented a.used, so a
	// failing preflight (e.g. dew point self-check) must give the weight back or
	// subsequent batches never regain admission until the process restarts.
	if err := preflight(); err != nil {
		a.Release(weight)
		return err
	}
	if err := run(); err != nil {
		a.Release(weight)
		return err
	}
	return a.Release(weight)
}

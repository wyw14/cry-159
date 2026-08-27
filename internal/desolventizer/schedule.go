package desolventizer

import (
	"context"
	"errors"
	"sync"
	"time"
)

type Schedule struct {
	mu sync.RWMutex
	sequence *Sequence
	running map[string]time.Time
}

func NewSchedule(sequence *Sequence) (*Schedule, error) {
	if sequence == nil {
		return nil, errors.New("desolventizer sequence is required")
	}
	return &Schedule{sequence: sequence, running: map[string]time.Time{}}, nil
}

func (s *Schedule) Start(ctx context.Context, campaignID string, hold time.Duration) <-chan error {
	result := make(chan error, 1)
	s.mu.Lock()
	if _, exists := s.running[campaignID]; exists {
		s.mu.Unlock()
		result <- errors.New("desolventizer campaign already running")
		close(result)
		return result
	}
	s.running[campaignID] = time.Now().UTC()
	s.mu.Unlock()
	go func() {
		defer close(result)
		defer func() {
			s.mu.Lock()
			delete(s.running, campaignID)
			s.mu.Unlock()
		}()
		result <- s.sequence.Run(ctx, campaignID, hold)
	}()
	return result
}

func (s *Schedule) Running(campaignID string) (time.Time, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	started, exists := s.running[campaignID]
	return started, exists
}

package solvent

import (
	"context"
	"errors"
	"sync"

	"oilseed/internal/model"
)

type Loop struct {
	book *RouteBook
	pump *Pump
	mu sync.RWMutex
	recovered map[string]int64
}

func NewLoop(book *RouteBook, pump *Pump) (*Loop, error) {
	if book == nil || pump == nil {
		return nil, errors.New("solvent loop dependencies are required")
	}
	return &Loop{book: book, pump: pump, recovered: map[string]int64{}}, nil
}

func (l *Loop) Start(ctx context.Context, route model.Route) error {
	if err := l.book.Acquire(route); err != nil {
		return err
	}
	if err := l.pump.Start(ctx, route.CampaignID); err != nil {
		l.book.Release(route.CampaignID)
		return err
	}
	return nil
}

func (l *Loop) Recover(campaignID string, liters int64) error {
	if liters <= 0 {
		return errors.New("recovered solvent must be positive")
	}
	l.mu.Lock()
	l.recovered[campaignID] += liters
	l.mu.Unlock()
	return nil
}

func (l *Loop) Stop(campaignID string) error {
	pumpErr := l.pump.Stop(campaignID)
	routeErr := l.book.Release(campaignID)
	if pumpErr != nil {
		return pumpErr
	}
	return routeErr
}

func (l *Loop) Recovered(campaignID string) int64 {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.recovered[campaignID]
}

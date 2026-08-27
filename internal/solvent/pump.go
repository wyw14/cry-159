package solvent

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"
)

type PumpStatus struct {
	Name string `json:"name"`
	CampaignID string `json:"campaign_id"`
	Running bool `json:"running"`
	StartedAt time.Time `json:"started_at"`
}

type Pump struct {
	mu sync.RWMutex
	name string
	running map[string]PumpStatus
}

func NewPump(name string) (*Pump, error) {
	if name == "" {
		return nil, errors.New("pump name is required")
	}
	return &Pump{name: name, running: map[string]PumpStatus{}}, nil
}

func (p *Pump) Start(ctx context.Context, campaignID string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	if campaignID == "" {
		return errors.New("campaign id is required")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.running) > 0 {
		if _, exists := p.running[campaignID]; !exists {
			return errors.New("pump is assigned to another campaign")
		}
	}
	p.running[campaignID] = PumpStatus{Name: p.name, CampaignID: campaignID, Running: true, StartedAt: time.Now().UTC()}
	return nil
}

func (p *Pump) Stop(campaignID string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, exists := p.running[campaignID]; !exists {
		return errors.New("pump is not running for campaign")
	}
	delete(p.running, campaignID)
	return nil
}

func (p *Pump) Statuses() []PumpStatus {
	p.mu.RLock()
	defer p.mu.RUnlock()
	result := make([]PumpStatus, 0, len(p.running))
	for _, status := range p.running {
		result = append(result, status)
	}
	sort.Slice(result, func(left, right int) bool {
		return result[left].CampaignID < result[right].CampaignID
	})
	return result
}

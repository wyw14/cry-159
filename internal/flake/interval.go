package flake

import (
	"errors"
	"fmt"
	"sort"
	"sync"

	"oilseed/internal/model"
)

type IntervalBook struct {
	mu sync.RWMutex
	byCampaign map[string][]model.Interval
}

func NewIntervalBook() *IntervalBook {
	return &IntervalBook{byCampaign: map[string][]model.Interval{}}
}

func (b *IntervalBook) Add(interval model.Interval) error {
	if err := interval.Validate(); err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	values := b.byCampaign[interval.CampaignID]
	for _, current := range values {
		if interval.StartKilogram < current.EndKilogram && current.StartKilogram < interval.EndKilogram {
			return fmt.Errorf("interval overlaps %s", current.ID)
		}
	}
	values = append(values, interval)
	sort.Slice(values, func(left, right int) bool {
		return values[left].StartKilogram < values[right].StartKilogram
	})
	b.byCampaign[interval.CampaignID] = values
	return nil
}

func (b *IntervalBook) ForCampaign(campaignID string) []model.Interval {
	b.mu.RLock()
	defer b.mu.RUnlock()
	values := b.byCampaign[campaignID]
	result := make([]model.Interval, len(values))
	copy(result, values)
	return result
}

func (b *IntervalBook) TotalMass(campaignID string) int64 {
	b.mu.RLock()
	defer b.mu.RUnlock()
	var total int64
	for _, interval := range b.byCampaign[campaignID] {
		total += interval.Mass()
	}
	return total
}

func (b *IntervalBook) ValidateCoverage(campaignID string, expected int64) error {
	b.mu.RLock()
	defer b.mu.RUnlock()
	values := b.byCampaign[campaignID]
	if len(values) == 0 {
		return errors.New("campaign has no flake intervals")
	}
	if values[0].StartKilogram != 0 {
		return errors.New("flake coverage must start at zero")
	}
	for index := 1; index < len(values); index++ {
		if values[index-1].EndKilogram != values[index].StartKilogram {
			return errors.New("flake coverage has a gap")
		}
	}
	if values[len(values)-1].EndKilogram != expected {
		return errors.New("flake coverage does not match planned mass")
	}
	return nil
}

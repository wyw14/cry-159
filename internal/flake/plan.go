package flake

import (
	"errors"
	"fmt"

	"oilseed/internal/model"
)

type Planner struct {
	book *IntervalBook
	registry *Registry
}

func NewPlanner(book *IntervalBook, registry *Registry) (*Planner, error) {
	if book == nil || registry == nil {
		return nil, errors.New("planner dependencies are required")
	}
	return &Planner{book: book, registry: registry}, nil
}

func (p *Planner) Bind(campaign model.Campaign, start, end int64, moisture, protein int) (model.Interval, error) {
	lot, exists := p.registry.Get(campaign.SeedLot)
	if !exists {
		return model.Interval{}, errors.New("campaign seed lot is not registered")
	}
	if end > lot.PlannedMass {
		return model.Interval{}, fmt.Errorf("interval end %d exceeds lot mass %d", end, lot.PlannedMass)
	}
	interval, err := model.NewInterval(campaign.ID, start, end, moisture, protein)
	if err != nil {
		return model.Interval{}, err
	}
	if err := p.book.Add(interval); err != nil {
		return model.Interval{}, err
	}
	if err := p.registry.Attach(campaign.SeedLot, interval); err != nil {
		return model.Interval{}, err
	}
	return interval, nil
}

func (p *Planner) Ready(campaign model.Campaign) error {
	lot, exists := p.registry.Get(campaign.SeedLot)
	if !exists {
		return errors.New("campaign lot is not registered")
	}
	return p.book.ValidateCoverage(campaign.ID, lot.PlannedMass)
}

func (p *Planner) CampaignMass(campaignID string) int64 {
	return p.book.TotalMass(campaignID)
}

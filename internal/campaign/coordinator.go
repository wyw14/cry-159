package campaign

import (
	"context"
	"errors"
	"time"

	"oilseed/internal/model"
)

type Coordinator struct {
	starter *Starter
	repository *Repository
	results *Results
	recovery *Recovery
}

func NewCoordinator(starter *Starter, repository *Repository, results *Results, recovery *Recovery) (*Coordinator, error) {
	if starter == nil || repository == nil || results == nil || recovery == nil {
		return nil, errors.New("campaign coordinator dependencies are required")
	}
	return &Coordinator{starter: starter, repository: repository, results: results, recovery: recovery}, nil
}

func (c *Coordinator) Start(ctx context.Context, seedLot string, duration time.Duration) (model.Campaign, error) {
	return c.starter.Start(ctx, seedLot, duration)
}

func (c *Coordinator) Cancel(campaignID string) error {
	return c.starter.Cancel(campaignID)
}

func (c *Coordinator) Campaign(id string) (model.Campaign, bool) {
	return c.repository.Get(id)
}

func (c *Coordinator) Campaigns() []model.Campaign {
	return c.repository.List()
}

func (c *Coordinator) Advance(id string, now time.Time) (model.Campaign, error) {
	return c.repository.Advance(id, now)
}

func (c *Coordinator) Fail(id string, cause error, now time.Time) (model.Campaign, error) {
	campaign, exists := c.repository.Get(id)
	if !exists {
		return model.Campaign{}, errors.New("campaign not found")
	}
	failed := campaign.Fail(cause, now)
	if err := c.repository.Update(failed); err != nil {
		return model.Campaign{}, err
	}
	return failed, nil
}

func (c *Coordinator) Result(id string) (Result, bool) {
	return c.results.Get(id)
}

func (c *Coordinator) Restore(id string, archive []byte, required int) error {
	return c.recovery.Restore(id, archive, required)
}


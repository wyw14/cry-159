package campaign

import (
	"errors"
	"sort"
	"sync"
	"time"

	"oilseed/internal/journal"
	"oilseed/internal/model"
)

type Repository struct {
	mu sync.RWMutex
	values map[string]model.Campaign
	store *journal.Store
}

func NewRepository(store *journal.Store) (*Repository, error) {
	if store == nil {
		return nil, errors.New("campaign store is required")
	}
	return &Repository{values: map[string]model.Campaign{}, store: store}, nil
}

func (r *Repository) Create(campaign model.Campaign) error {
	if err := campaign.Validate(); err != nil {
		return err
	}
	r.mu.Lock()
	if _, exists := r.values[campaign.ID]; exists {
		r.mu.Unlock()
		return errors.New("campaign already exists")
	}
	r.values[campaign.ID] = campaign
	r.mu.Unlock()
	if err := r.store.SaveCampaign(campaign); err != nil {
		r.mu.Lock()
		delete(r.values, campaign.ID)
		r.mu.Unlock()
		return err
	}
	return nil
}

func (r *Repository) Update(campaign model.Campaign) error {
	if err := campaign.Validate(); err != nil {
		return err
	}
	r.mu.Lock()
	current, exists := r.values[campaign.ID]
	if !exists {
		r.mu.Unlock()
		return errors.New("campaign does not exist")
	}
	if campaign.UpdatedAt.Before(current.UpdatedAt) {
		r.mu.Unlock()
		return errors.New("campaign update is stale")
	}
	r.values[campaign.ID] = campaign
	r.mu.Unlock()
	if err := r.store.SaveCampaign(campaign); err != nil {
		r.mu.Lock()
		r.values[campaign.ID] = current
		r.mu.Unlock()
		return err
	}
	return nil
}

func (r *Repository) Get(id string) (model.Campaign, bool) {
	r.mu.RLock()
	campaign, exists := r.values[id]
	r.mu.RUnlock()
	if exists {
		return campaign, true
	}
	loaded, err := r.store.LoadCampaign(id)
	if err != nil {
		return model.Campaign{}, false
	}
	r.mu.Lock()
	r.values[id] = loaded
	r.mu.Unlock()
	return loaded, true
}

func (r *Repository) List() []model.Campaign {
	r.mu.RLock()
	result := make([]model.Campaign, 0, len(r.values))
	for _, campaign := range r.values {
		result = append(result, campaign)
	}
	r.mu.RUnlock()
	sort.Slice(result, func(left, right int) bool {
		return result[left].StartedAt.After(result[right].StartedAt)
	})
	return result
}

func (r *Repository) Advance(id string, now time.Time) (model.Campaign, error) {
	campaign, exists := r.Get(id)
	if !exists {
		return model.Campaign{}, errors.New("campaign not found")
	}
	next, err := campaign.Advance(now)
	if err != nil {
		return model.Campaign{}, err
	}
	if err := r.Update(next); err != nil {
		return model.Campaign{}, err
	}
	return next, nil
}

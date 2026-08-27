package campaign

import (
	"errors"
	"sync"
	"time"
)

type Result struct {
	CampaignID string `json:"campaign_id"`
	Success bool `json:"success"`
	Message string `json:"message"`
	CompletedAt time.Time `json:"completed_at"`
}

type Results struct {
	mu sync.RWMutex
	values map[string]Result
}

func NewResults() *Results {
	return &Results{values: map[string]Result{}}
}

func (r *Results) Complete(campaignID string, success bool, message string, now time.Time) error {
	if campaignID == "" || now.IsZero() {
		return errors.New("campaign result identity and time are required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.values[campaignID]; exists {
		return errors.New("campaign result already completed")
	}
	r.values[campaignID] = Result{CampaignID: campaignID, Success: success, Message: message, CompletedAt: now.UTC()}
	return nil
}

func (r *Results) Get(campaignID string) (Result, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result, exists := r.values[campaignID]
	return result, exists
}

func (r *Results) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.values)
}

package refinery

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"oilseed/internal/journal"
	"oilseed/internal/model"
	"oilseed/internal/quality"
)

type ProcessState struct {
	CampaignID string `json:"campaign_id"`
	RecipeID string `json:"recipe_id"`
	Running bool `json:"running"`
	StartedAt time.Time `json:"started_at"`
	FinishedAt time.Time `json:"finished_at"`
	Failure string `json:"failure,omitempty"`
}

type Process struct {
	mu sync.RWMutex
	states map[string]ProcessState
	book *RecipeBook
	analyzer *quality.Analyzer
	recorder *journal.Recorder
	now func() time.Time
}

func NewProcess(book *RecipeBook, analyzer *quality.Analyzer, recorder *journal.Recorder, now func() time.Time) (*Process, error) {
	if book == nil || analyzer == nil || recorder == nil || now == nil {
		return nil, errors.New("refinery process dependencies are required")
	}
	return &Process{states: map[string]ProcessState{}, book: book, analyzer: analyzer, recorder: recorder, now: now}, nil
}

func (p *Process) Run(ctx context.Context, campaign model.Campaign, recipeID string, payload []byte) (model.QualitySample, error) {
	recipe, exists := p.book.Get(recipeID)
	if !exists {
		return model.QualitySample{}, errors.New("refinery recipe not found")
	}
	if campaign.State != model.CampaignRefining {
		return model.QualitySample{}, errors.New("campaign is not ready for refining")
	}
	state := ProcessState{CampaignID: campaign.ID, RecipeID: recipe.ID, Running: true, StartedAt: p.now()}
	p.mu.Lock()
	p.states[campaign.ID] = state
	p.mu.Unlock()
	select {
	case <-ctx.Done():
		p.fail(campaign.ID, ctx.Err())
		return model.QualitySample{}, ctx.Err()
	default:
	}
	samples, err := p.analyzer.Consume(campaign.ID, payload)
	if err != nil {
		p.fail(campaign.ID, err)
		return model.QualitySample{}, err
	}
	if len(samples) == 0 {
		err := errors.New("refinery produced no quality sample")
		p.fail(campaign.ID, err)
		return model.QualitySample{}, err
	}
	latest := samples[len(samples)-1]
	if latest.AcidMilli > recipe.TargetAcidMilli {
		err := fmt.Errorf("acid value %d exceeds recipe target %d", latest.AcidMilli, recipe.TargetAcidMilli)
		p.fail(campaign.ID, err)
		return model.QualitySample{}, err
	}
	if _, err := p.recorder.Record(campaign.ID, "refinery-complete", map[string]string{"recipe_id": recipe.ID}); err != nil {
		p.fail(campaign.ID, err)
		return model.QualitySample{}, err
	}
	p.mu.Lock()
	state = p.states[campaign.ID]
	state.Running = false
	state.FinishedAt = p.now()
	p.states[campaign.ID] = state
	p.mu.Unlock()
	return latest.Clone(), nil
}

func (p *Process) fail(campaignID string, cause error) {
	p.mu.Lock()
	state := p.states[campaignID]
	state.Running = false
	state.FinishedAt = p.now()
	state.Failure = cause.Error()
	p.states[campaignID] = state
	p.mu.Unlock()
}

func (p *Process) State(campaignID string) (ProcessState, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	state, exists := p.states[campaignID]
	return state, exists
}

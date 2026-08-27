package campaign

import (
	"context"
	"errors"
	"fmt"
	"time"

	"oilseed/internal/extractor"
	"oilseed/internal/flake"
	"oilseed/internal/journal"
	"oilseed/internal/model"
)

type Starter struct {
	repository *Repository
	planner *flake.Planner
	worker *extractor.Worker
	recorder *journal.Recorder
	results *Results
	now func() time.Time
}

func NewStarter(repository *Repository, planner *flake.Planner, worker *extractor.Worker, recorder *journal.Recorder, results *Results, now func() time.Time) (*Starter, error) {
	if repository == nil || planner == nil || worker == nil || recorder == nil || results == nil || now == nil {
		return nil, errors.New("campaign starter dependencies are required")
	}
	return &Starter{repository: repository, planner: planner, worker: worker, recorder: recorder, results: results, now: now}, nil
}

func (s *Starter) Start(request context.Context, seedLot string, duration time.Duration) (model.Campaign, error) {
	campaign, err := model.NewCampaign(seedLot, s.now())
	if err != nil {
		return model.Campaign{}, err
	}
	if err := s.repository.Create(campaign); err != nil {
		return model.Campaign{}, err
	}
	if _, err := s.planner.Bind(campaign, 0, 1000, 8000, 360000); err != nil {
		return model.Campaign{}, err
	}
	if err := s.planner.Ready(campaign); err != nil {
		return model.Campaign{}, err
	}
	if _, err := s.recorder.Record(campaign.ID, "campaign-created", map[string]string{"seed_lot": seedLot}); err != nil {
		return model.Campaign{}, err
	}
	campaign, err = s.repository.Advance(campaign.ID, s.now())
	if err != nil {
		return model.Campaign{}, err
	}
	runtimeContext, cancel := RuntimeContext(request)
	result := s.worker.Run(runtimeContext, campaign.ID, duration)
	go s.observe(campaign.ID, cancel, result)
	return campaign, nil
}

func (s *Starter) observe(campaignID string, cancel context.CancelFunc, result <-chan error) {
	defer cancel()
	err := <-result
	campaign, exists := s.repository.Get(campaignID)
	if !exists {
		return
	}
	if err != nil {
		failed := campaign.Fail(err, s.now())
		s.repository.Update(failed)
		s.results.Complete(campaignID, false, err.Error(), s.now())
		s.recorder.Record(campaignID, "campaign-failed", map[string]string{"error": err.Error()})
		return
	}
	next, advanceErr := s.repository.Advance(campaignID, s.now())
	if advanceErr != nil {
		failed := campaign.Fail(advanceErr, s.now())
		s.repository.Update(failed)
		s.results.Complete(campaignID, false, advanceErr.Error(), s.now())
		return
	}
	s.results.Complete(campaignID, true, fmt.Sprintf("campaign reached %s", next.State), s.now())
	s.recorder.Record(campaignID, "extraction-complete", map[string]string{"state": string(next.State)})
}

func (s *Starter) Cancel(campaignID string) error {
	if !s.worker.Cancel(campaignID) {
		return errors.New("campaign worker is not running")
	}
	return nil
}

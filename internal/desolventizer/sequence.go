package desolventizer

import (
	"context"
	"errors"
	"time"

	"oilseed/internal/interlock"
	"oilseed/internal/journal"
	"oilseed/internal/solvent"
)

type Sequence struct {
	valve solvent.SteamValve
	permit *interlock.Permit
	recorder *journal.Recorder
	now func() time.Time
}

func NewSequence(valve solvent.SteamValve, permit *interlock.Permit, recorder *journal.Recorder, now func() time.Time) (*Sequence, error) {
	if valve == nil || permit == nil || recorder == nil || now == nil {
		return nil, errors.New("desolventizer dependencies are required")
	}
	return &Sequence{valve: valve, permit: permit, recorder: recorder, now: now}, nil
}

func (s *Sequence) Run(ctx context.Context, campaignID string, hold time.Duration) (err error) {
	if err = s.permit.Evaluate(ctx, s.now()); err != nil {
		return err
	}
	if openErr := s.valve.Open(campaignID); openErr != nil {
		s.recorder.Record(campaignID, "desolventizer-steam-rejected", map[string]string{"error": openErr.Error()})
		return err
	}
	defer func() {
		closeErr := s.valve.Close(campaignID)
		if err == nil && closeErr != nil {
			err = closeErr
		}
	}()
	if _, err = s.recorder.Record(campaignID, "desolventizer-steam-open", map[string]string{}); err != nil {
		return err
	}
	timer := time.NewTimer(hold)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
	}
	_, err = s.recorder.Record(campaignID, "desolventizer-complete", map[string]string{})
	return err
}

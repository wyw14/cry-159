package model

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type CampaignState string

const (
	CampaignFeeding CampaignState = "feeding"
	CampaignExtracting CampaignState = "extracting"
	CampaignDesolventizing CampaignState = "desolventizing"
	CampaignEvaporating CampaignState = "evaporating"
	CampaignRefining CampaignState = "refining"
	CampaignReleased CampaignState = "released"
	CampaignFailed CampaignState = "failed"
)

type Campaign struct {
	ID string `json:"id"`
	Revision string `json:"revision"`
	SeedLot string `json:"seed_lot"`
	State CampaignState `json:"state"`
	StartedAt time.Time `json:"started_at"`
	UpdatedAt time.Time `json:"updated_at"`
	OperationID string `json:"operation_id"`
	Failure string `json:"failure,omitempty"`
}

func NewCampaign(seedLot string, now time.Time) (Campaign, error) {
	seedLot = strings.TrimSpace(seedLot)
	if seedLot == "" {
		return Campaign{}, errors.New("seed lot is required")
	}
	if now.IsZero() {
		return Campaign{}, errors.New("start time is required")
	}
	return Campaign{
		ID: uuid.NewString(),
		Revision: uuid.NewString(),
		SeedLot: seedLot,
		State: CampaignFeeding,
		StartedAt: now.UTC(),
		UpdatedAt: now.UTC(),
		OperationID: uuid.NewString(),
	}, nil
}

func (c Campaign) Validate() error {
	if _, err := uuid.Parse(c.ID); err != nil {
		return fmt.Errorf("campaign id: %w", err)
	}
	if _, err := uuid.Parse(c.Revision); err != nil {
		return fmt.Errorf("revision id: %w", err)
	}
	if strings.TrimSpace(c.SeedLot) == "" {
		return errors.New("seed lot is required")
	}
	if c.StartedAt.IsZero() || c.UpdatedAt.IsZero() {
		return errors.New("campaign timestamps are required")
	}
	if !ValidCampaignState(c.State) {
		return fmt.Errorf("unknown campaign state %q", c.State)
	}
	return nil
}

func ValidCampaignState(state CampaignState) bool {
	switch state {
	case CampaignFeeding, CampaignExtracting, CampaignDesolventizing, CampaignEvaporating, CampaignRefining, CampaignReleased, CampaignFailed:
		return true
	default:
		return false
	}
}

func NextCampaignState(current CampaignState) (CampaignState, error) {
	switch current {
	case CampaignFeeding:
		return CampaignExtracting, nil
	case CampaignExtracting:
		return CampaignDesolventizing, nil
	case CampaignDesolventizing:
		return CampaignEvaporating, nil
	case CampaignEvaporating:
		return CampaignRefining, nil
	case CampaignRefining:
		return CampaignReleased, nil
	case CampaignReleased, CampaignFailed:
		return "", fmt.Errorf("campaign in terminal state %s", current)
	default:
		return "", fmt.Errorf("unknown campaign state %q", current)
	}
}

func (c Campaign) Advance(now time.Time) (Campaign, error) {
	next, err := NextCampaignState(c.State)
	if err != nil {
		return Campaign{}, err
	}
	if now.Before(c.UpdatedAt) {
		return Campaign{}, errors.New("campaign time cannot move backwards")
	}
	c.State = next
	c.Revision = uuid.NewString()
	c.UpdatedAt = now.UTC()
	return c, nil
}

func (c Campaign) Fail(cause error, now time.Time) Campaign {
	c.State = CampaignFailed
	c.Revision = uuid.NewString()
	c.UpdatedAt = now.UTC()
	if cause != nil {
		c.Failure = cause.Error()
	}
	return c
}

type Interval struct {
	ID string `json:"id"`
	CampaignID string `json:"campaign_id"`
	StartKilogram int64 `json:"start_kilogram"`
	EndKilogram int64 `json:"end_kilogram"`
	MoisturePPM int `json:"moisture_ppm"`
	ProteinPPM int `json:"protein_ppm"`
}

func NewInterval(campaignID string, start, end int64, moisture, protein int) (Interval, error) {
	value := Interval{
		ID: uuid.NewString(),
		CampaignID: campaignID,
		StartKilogram: start,
		EndKilogram: end,
		MoisturePPM: moisture,
		ProteinPPM: protein,
	}
	if err := value.Validate(); err != nil {
		return Interval{}, err
	}
	return value, nil
}

func (i Interval) Validate() error {
	if _, err := uuid.Parse(i.ID); err != nil {
		return fmt.Errorf("interval id: %w", err)
	}
	if _, err := uuid.Parse(i.CampaignID); err != nil {
		return fmt.Errorf("campaign id: %w", err)
	}
	if i.StartKilogram < 0 || i.EndKilogram <= i.StartKilogram {
		return errors.New("interval range must increase")
	}
	if i.MoisturePPM < 0 || i.ProteinPPM < 0 {
		return errors.New("interval composition cannot be negative")
	}
	return nil
}

func (i Interval) Mass() int64 {
	return i.EndKilogram - i.StartKilogram
}

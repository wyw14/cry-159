package solvent

import (
	"errors"
	"fmt"

	"oilseed/internal/model"
)

type Reconciler struct {
	loop *Loop
}

func NewReconciler(loop *Loop) (*Reconciler, error) {
	if loop == nil {
		return nil, errors.New("solvent loop is required")
	}
	return &Reconciler{loop: loop}, nil
}

func (r *Reconciler) Restore(campaign model.Campaign, events []model.Event) error {
	var recovered int64
	for _, event := range events {
		if event.CampaignID != campaign.ID {
			continue
		}
		if event.Kind != "solvent-recovered" {
			continue
		}
		value := event.Attributes["liters"]
		var liters int64
		if _, err := fmt.Sscanf(value, "%d", &liters); err != nil {
			return fmt.Errorf("parse recovered solvent: %w", err)
		}
		recovered += liters
	}
	if recovered == 0 {
		return errors.New("recovery archive has no solvent evidence")
	}
	return r.loop.Recover(campaign.ID, recovered)
}

func (r *Reconciler) Difference(campaignID string, expected int64) int64 {
	return expected - r.loop.Recovered(campaignID)
}

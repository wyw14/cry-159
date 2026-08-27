package campaign

import (
	"errors"
	"fmt"

	"oilseed/internal/journal"
	"oilseed/internal/solvent"
)

type Recovery struct {
	repository *Repository
	reconciler *solvent.Reconciler
}

func NewRecovery(repository *Repository, reconciler *solvent.Reconciler) (*Recovery, error) {
	if repository == nil || reconciler == nil {
		return nil, errors.New("campaign recovery dependencies are required")
	}
	return &Recovery{repository: repository, reconciler: reconciler}, nil
}

func (r *Recovery) Restore(campaignID string, archive []byte, required int) error {
	campaign, exists := r.repository.Get(campaignID)
	if !exists {
		return errors.New("campaign not found for recovery")
	}
	events, err := journal.RecoverPrefix(archive, required)
	if err != nil {
		return fmt.Errorf("recover campaign archive: %w", err)
	}
	if err := r.reconciler.Restore(campaign, events); err != nil {
		return fmt.Errorf("reconcile campaign solvent: %w", err)
	}
	return nil
}


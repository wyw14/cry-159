package evaporator

import (
	"context"
	"errors"
	"fmt"
	"time"

	"oilseed/internal/condenser"
	"oilseed/internal/interlock"
	"oilseed/internal/journal"
)

type Plant struct {
	registry *StageRegistry
	coordinator *Coordinator
	condenser *condenser.Controller
	shutdown *interlock.ShutdownPlan
	recorder *journal.Recorder
}

func NewPlant(registry *StageRegistry, coordinator *Coordinator, condenserController *condenser.Controller, shutdown *interlock.ShutdownPlan, recorder *journal.Recorder) (*Plant, error) {
	if registry == nil || coordinator == nil || condenserController == nil || shutdown == nil || recorder == nil {
		return nil, errors.New("evaporator plant dependencies are required")
	}
	return &Plant{registry: registry, coordinator: coordinator, condenser: condenserController, shutdown: shutdown, recorder: recorder}, nil
}

func (p *Plant) Run(ctx context.Context, campaignID string, names []string) error {
	workers := make([]*StageWorker, 0, len(names))
	for index, name := range names {
		spec, exists := p.registry.Get(name)
		if !exists {
			return fmt.Errorf("evaporator stage %s is not registered", name)
		}
		worker, err := NewStageWorker(spec, time.Duration(index+1)*time.Millisecond)
		if err != nil {
			return err
		}
		if spec.PressureKPa > 400 {
			worker.FailWith(errors.New("evaporator pressure exceeds interlock limit"))
		}
		workers = append(workers, worker)
	}
	results, err := p.coordinator.Run(ctx, workers)
	if err != nil {
		for _, device := range p.shutdown.Pending() {
			p.shutdown.Complete(device, err.Error(), time.Now())
		}
		return err
	}
	var recovered int64
	for _, result := range results {
		recovered += result.RecoveredLiters
	}
	if err := p.condenser.Condense(ctx, campaignID, "primary-condenser", 1, recovered); err != nil {
		return err
	}
	_, err = p.recorder.Record(campaignID, "evaporation-complete", map[string]string{"stages": fmt.Sprintf("%d", len(results))})
	return err
}

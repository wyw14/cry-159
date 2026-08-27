package evaporator

import (
	"context"
	"errors"
	"time"

	"oilseed/internal/model"
)

type StageResult struct {
	Name string `json:"name"`
	RecoveredLiters int64 `json:"recovered_liters"`
	Err error `json:"-"`
}

type StageWorker struct {
	spec model.StageSpec
	delay time.Duration
	failure error
}

func NewStageWorker(spec model.StageSpec, delay time.Duration) (*StageWorker, error) {
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	if delay < 0 {
		return nil, errors.New("stage delay cannot be negative")
	}
	return &StageWorker{spec: spec, delay: delay}, nil
}

func (w *StageWorker) FailWith(err error) {
	w.failure = err
}

func (w *StageWorker) Run(ctx context.Context) StageResult {
	timer := time.NewTimer(w.delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return StageResult{Name: w.spec.Name, Err: ctx.Err()}
	case <-timer.C:
	}
	if w.failure != nil {
		return StageResult{Name: w.spec.Name, Err: w.failure}
	}
	return StageResult{Name: w.spec.Name, RecoveredLiters: w.spec.Load / 3}
}


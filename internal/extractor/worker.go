package extractor

import (
	"context"
	"errors"
	"sync"
	"time"
)

type SolventPump interface {
	Start(context.Context, string) error
	Stop(string) error
}

type Worker struct {
	controller *Controller
	pump SolventPump
	now func() time.Time
	mu sync.RWMutex
	running map[string]context.CancelFunc
}

func NewWorker(controller *Controller, pump SolventPump, now func() time.Time) (*Worker, error) {
	if controller == nil || pump == nil || now == nil {
		return nil, errors.New("extractor worker dependencies are required")
	}
	return &Worker{controller: controller, pump: pump, now: now, running: map[string]context.CancelFunc{}}, nil
}

func (w *Worker) Run(ctx context.Context, campaignID string, duration time.Duration) <-chan error {
	result := make(chan error, 1)
	runCtx, cancel := context.WithCancel(ctx)
	w.mu.Lock()
	w.running[campaignID] = cancel
	w.mu.Unlock()
	go func() {
		defer close(result)
		defer func() {
			w.mu.Lock()
			delete(w.running, campaignID)
			w.mu.Unlock()
		}()
		if err := w.controller.Fill(campaignID, w.now()); err != nil {
			result <- err
			return
		}
		if err := w.pump.Start(runCtx, campaignID); err != nil {
			w.controller.state.Fault(campaignID, err, w.now())
			result <- err
			return
		}
		if err := w.controller.Extract(campaignID, w.now()); err != nil {
			w.pump.Stop(campaignID)
			result <- err
			return
		}
		timer := time.NewTimer(duration)
		defer timer.Stop()
		select {
		case <-runCtx.Done():
			w.pump.Stop(campaignID)
			w.controller.state.Fault(campaignID, runCtx.Err(), w.now())
			result <- runCtx.Err()
			return
		case <-timer.C:
		}
		if err := w.controller.Drain(campaignID, w.now()); err != nil {
			result <- err
			return
		}
		if err := w.pump.Stop(campaignID); err != nil {
			result <- err
			return
		}
		if err := w.controller.Stop(campaignID, w.now()); err != nil {
			result <- err
			return
		}
		result <- nil
	}()
	return result
}

func (w *Worker) Cancel(campaignID string) bool {
	w.mu.RLock()
	cancel, exists := w.running[campaignID]
	w.mu.RUnlock()
	if exists {
		cancel()
	}
	return exists
}

func (w *Worker) Running(campaignID string) bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	_, exists := w.running[campaignID]
	return exists
}

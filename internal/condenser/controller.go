package condenser

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"oilseed/internal/interlock"
	"oilseed/internal/journal"
)

type Controller struct {
	mu sync.RWMutex
	admission *Admission
	proofs *interlock.DewPointRegistry
	recorder *journal.Recorder
	now func() time.Time
	running map[string]int64
}

func NewController(admission *Admission, proofs *interlock.DewPointRegistry, recorder *journal.Recorder, now func() time.Time) (*Controller, error) {
	if admission == nil || proofs == nil || recorder == nil || now == nil {
		return nil, errors.New("condenser controller dependencies are required")
	}
	return &Controller{admission: admission, proofs: proofs, recorder: recorder, now: now, running: map[string]int64{}}, nil
}

func (c *Controller) Condense(ctx context.Context, campaignID, unit string, weight int64, recoveredLiters int64) error {
	return c.admission.Execute(ctx, weight, func() error {
		proof, exists := c.proofs.Latest(unit)
		if !exists {
			return errors.New("condenser dew point proof missing")
		}
		return proof.Validate()
	}, func() error {
		c.mu.Lock()
		c.running[campaignID] = weight
		c.mu.Unlock()
		defer func() {
			c.mu.Lock()
			delete(c.running, campaignID)
			c.mu.Unlock()
		}()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Millisecond):
		}
		_, err := c.recorder.Record(campaignID, "solvent-recovered", map[string]string{"liters": fmt.Sprintf("%d", recoveredLiters)})
		return err
	})
}

func (c *Controller) Running() map[string]int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make(map[string]int64, len(c.running))
	for campaignID, weight := range c.running {
		result[campaignID] = weight
	}
	return result
}

func (c *Controller) Capacity() (int64, int64) {
	return c.admission.Usage()
}

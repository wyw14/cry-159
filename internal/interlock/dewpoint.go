package interlock

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type DewPointProof struct {
	Condenser string `json:"condenser"`
	MeasuredC int `json:"measured_c"`
	MaximumC int `json:"maximum_c"`
	CapturedAt time.Time `json:"captured_at"`
}

func (p DewPointProof) Validate() error {
	if p.Condenser == "" {
		return errors.New("condenser is required")
	}
	if p.CapturedAt.IsZero() {
		return errors.New("capture time is required")
	}
	if p.MeasuredC > p.MaximumC {
		return fmt.Errorf("dew point %d exceeds maximum %d", p.MeasuredC, p.MaximumC)
	}
	return nil
}

type DewPointRegistry struct {
	mu sync.RWMutex
	proofs map[string]DewPointProof
}

func NewDewPointRegistry() *DewPointRegistry {
	return &DewPointRegistry{proofs: map[string]DewPointProof{}}
}

func (r *DewPointRegistry) Record(proof DewPointProof) error {
	if err := proof.Validate(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	current, exists := r.proofs[proof.Condenser]
	if exists && proof.CapturedAt.Before(current.CapturedAt) {
		return errors.New("dew point proof is older than current proof")
	}
	r.proofs[proof.Condenser] = proof
	return nil
}

func (r *DewPointRegistry) Latest(name string) (DewPointProof, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	proof, exists := r.proofs[name]
	return proof, exists
}

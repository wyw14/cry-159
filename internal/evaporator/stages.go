package evaporator

import (
	"errors"
	"sort"
	"sync"

	"oilseed/internal/model"
)

type StageRegistry struct {
	mu sync.RWMutex
	stages map[string]model.StageSpec
}

func NewStageRegistry() *StageRegistry {
	return &StageRegistry{stages: map[string]model.StageSpec{}}
}

func (r *StageRegistry) Register(stage model.StageSpec) error {
	if err := stage.Validate(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.stages[stage.Name]; exists {
		return errors.New("evaporator stage already registered")
	}
	r.stages[stage.Name] = stage
	return nil
}

func (r *StageRegistry) Get(name string) (model.StageSpec, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	stage, exists := r.stages[name]
	return stage, exists
}

func (r *StageRegistry) List() []model.StageSpec {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]model.StageSpec, 0, len(r.stages))
	for _, stage := range r.stages {
		result = append(result, stage)
	}
	sort.Slice(result, func(left, right int) bool {
		return result[left].TemperatureC < result[right].TemperatureC
	})
	return result
}

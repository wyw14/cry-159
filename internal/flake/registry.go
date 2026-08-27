package flake

import (
	"errors"
	"sort"
	"sync"

	"oilseed/internal/model"
)

type Lot struct {
	Name string `json:"name"`
	Origin string `json:"origin"`
	PlannedMass int64 `json:"planned_mass"`
	Intervals []string `json:"intervals"`
}

type Registry struct {
	mu sync.RWMutex
	lots map[string]Lot
}

func NewRegistry() *Registry {
	return &Registry{lots: map[string]Lot{}}
}

func (r *Registry) Register(name, origin string, plannedMass int64) error {
	if name == "" || origin == "" || plannedMass <= 0 {
		return errors.New("lot name, origin and positive mass are required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.lots[name]; exists {
		return errors.New("lot already registered")
	}
	r.lots[name] = Lot{Name: name, Origin: origin, PlannedMass: plannedMass, Intervals: []string{}}
	return nil
}

func (r *Registry) Attach(name string, interval model.Interval) error {
	if err := interval.Validate(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	lot, exists := r.lots[name]
	if !exists {
		return errors.New("lot is not registered")
	}
	for _, id := range lot.Intervals {
		if id == interval.ID {
			return errors.New("interval already attached")
		}
	}
	lot.Intervals = append(lot.Intervals, interval.ID)
	r.lots[name] = lot
	return nil
}

func (r *Registry) Get(name string) (Lot, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	lot, exists := r.lots[name]
	lot.Intervals = append([]string(nil), lot.Intervals...)
	return lot, exists
}

func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]string, 0, len(r.lots))
	for name := range r.lots {
		result = append(result, name)
	}
	sort.Strings(result)
	return result
}

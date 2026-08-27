package service

import (
	"errors"
	"sort"
	"sync"
	"time"

	"oilseed/internal/model"
)

type IncidentBook struct {
	mu sync.RWMutex
	values map[string]model.Incident
}

func NewIncidentBook() *IncidentBook {
	return &IncidentBook{values: map[string]model.Incident{}}
}

func (b *IncidentBook) Raise(campaignID, code, message string, now time.Time) (model.Incident, error) {
	incident, err := model.NewIncident(campaignID, code, message, now)
	if err != nil {
		return model.Incident{}, err
	}
	b.mu.Lock()
	b.values[incident.ID] = incident
	b.mu.Unlock()
	return incident, nil
}

func (b *IncidentBook) Resolve(id string, now time.Time) (model.Incident, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	incident, exists := b.values[id]
	if !exists {
		return model.Incident{}, errors.New("incident not found")
	}
	resolved, err := incident.Resolve(now)
	if err != nil {
		return model.Incident{}, err
	}
	b.values[id] = resolved
	return resolved, nil
}

func (b *IncidentBook) List(openOnly bool) []model.Incident {
	b.mu.RLock()
	result := make([]model.Incident, 0, len(b.values))
	for _, incident := range b.values {
		if openOnly && !incident.Open {
			continue
		}
		result = append(result, incident)
	}
	b.mu.RUnlock()
	sort.Slice(result, func(left, right int) bool {
		return result[left].RaisedAt.After(result[right].RaisedAt)
	})
	return result
}

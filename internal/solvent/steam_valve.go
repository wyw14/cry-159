package solvent

import (
	"errors"
	"sync"
	"time"
)

type SteamValve interface {
	Open(string) error
	Close(string) error
}

type Valve struct {
	mu sync.RWMutex
	name string
	owner string
	openedAt time.Time
}

func NewValve(name string) (*Valve, error) {
	if name == "" {
		return nil, errors.New("valve name is required")
	}
	return &Valve{name: name}, nil
}

func (v *Valve) Open(campaignID string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.owner != "" && v.owner != campaignID {
		return errors.New("steam valve belongs to another campaign")
	}
	v.owner = campaignID
	v.openedAt = time.Now().UTC()
	return nil
}

func (v *Valve) Close(campaignID string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.owner != campaignID {
		return errors.New("campaign does not own steam valve")
	}
	v.owner = ""
	v.openedAt = time.Time{}
	return nil
}

func (v *Valve) Status() (string, string, time.Time) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.name, v.owner, v.openedAt
}

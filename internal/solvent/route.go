package solvent

import (
	"errors"
	"sync"

	"oilseed/internal/model"
)

type RouteBook struct {
	mu sync.RWMutex
	owners map[string]string
	routes map[string]model.Route
}

func NewRouteBook() *RouteBook {
	return &RouteBook{owners: map[string]string{}, routes: map[string]model.Route{}}
}

func (b *RouteBook) Acquire(route model.Route) error {
	if err := route.Validate(); err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, segment := range route.Segments {
		if owner, exists := b.owners[segment.Valve]; exists && owner != route.CampaignID {
			return errors.New("route valve belongs to another campaign")
		}
	}
	for _, segment := range route.Segments {
		b.owners[segment.Valve] = route.CampaignID
	}
	b.routes[route.CampaignID] = route.Clone()
	return nil
}

func (b *RouteBook) Release(campaignID string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	route, exists := b.routes[campaignID]
	if !exists {
		return errors.New("campaign does not own a solvent route")
	}
	for _, segment := range route.Segments {
		if b.owners[segment.Valve] == campaignID {
			delete(b.owners, segment.Valve)
		}
	}
	delete(b.routes, campaignID)
	return nil
}

func (b *RouteBook) Route(campaignID string) (model.Route, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	route, exists := b.routes[campaignID]
	return route.Clone(), exists
}

func (b *RouteBook) Owner(valve string) (string, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	owner, exists := b.owners[valve]
	return owner, exists
}

package miscella

import (
	"errors"
	"sort"
	"sync"
	"time"

	"oilseed/internal/model"
)

type Router struct {
	mu sync.RWMutex
	routes map[string]model.Route
	activeByCampaign map[string]string
}

func NewRouter() *Router {
	return &Router{routes: map[string]model.Route{}, activeByCampaign: map[string]string{}}
}

func (r *Router) Register(campaignID string, segments []model.Segment, now time.Time) (model.Route, error) {
	route, err := model.NewRoute(campaignID, segments, now)
	if err != nil {
		return model.Route{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.activeByCampaign[campaignID]; exists {
		return model.Route{}, errors.New("campaign already has an active route")
	}
	route.Committed = true
	r.routes[route.ID] = route.Clone()
	r.activeByCampaign[campaignID] = route.ID
	return route.Clone(), nil
}

func (r *Router) Active(campaignID string) (model.Route, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	id, exists := r.activeByCampaign[campaignID]
	if !exists {
		return model.Route{}, false
	}
	route, exists := r.routes[id]
	return route.Clone(), exists
}

func (r *Router) Route(id string) (model.Route, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	route, exists := r.routes[id]
	return route.Clone(), exists
}

func (r *Router) Close(campaignID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	id, exists := r.activeByCampaign[campaignID]
	if !exists {
		return errors.New("campaign has no active route")
	}
	route := r.routes[id]
	route.Committed = false
	r.routes[id] = route
	delete(r.activeByCampaign, campaignID)
	return nil
}

func (r *Router) Campaigns() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	values := make([]string, 0, len(r.activeByCampaign))
	for campaignID := range r.activeByCampaign {
		values = append(values, campaignID)
	}
	sort.Strings(values)
	return values
}

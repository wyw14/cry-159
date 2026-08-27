package miscella

import (
	"errors"
	"fmt"

	"oilseed/internal/model"
)

func (r *Router) Preview(campaignID string, keep int, replacement []model.Segment) (model.Route, error) {
	r.mu.RLock()
	id, exists := r.activeByCampaign[campaignID]
	active := r.routes[id]
	r.mu.RUnlock()
	if !exists {
		return model.Route{}, errors.New("campaign has no active route")
	}
	if keep < 0 || keep > len(active.Segments) {
		return model.Route{}, fmt.Errorf("preview keep index %d outside route", keep)
	}
	// Build the preview segments on an independent backing array. Aliasing
	// active.Segments[:keep] would share the running route's slice, and the
	// append below could then mutate the live route before the preview is
	// committed, silently injecting extra valve segments into service.
	segments := make([]model.Segment, 0, keep+len(replacement))
	segments = append(segments, active.Segments[:keep]...)
	segments = append(segments, replacement...)
	preview, err := model.NewRoute(campaignID, segments, active.CreatedAt)
	if err != nil {
		return model.Route{}, err
	}
	preview.Committed = false
	return preview, nil
}

func (r *Router) CommitPreview(preview model.Route) (model.Route, error) {
	if preview.Committed {
		return model.Route{}, errors.New("preview is already committed")
	}
	if err := preview.Validate(); err != nil {
		return model.Route{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	currentID, exists := r.activeByCampaign[preview.CampaignID]
	if !exists {
		return model.Route{}, errors.New("campaign has no active route")
	}
	current := r.routes[currentID]
	current.Committed = false
	r.routes[currentID] = current
	preview.Committed = true
	r.routes[preview.ID] = preview.Clone()
	r.activeByCampaign[preview.CampaignID] = preview.ID
	return preview.Clone(), nil
}

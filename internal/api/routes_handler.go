package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"oilseed/internal/model"
	"oilseed/internal/service"
)

type SegmentInput struct {
	From string `json:"from"`
	To string `json:"to"`
	Valve string `json:"valve"`
}

type PreviewRouteRequest struct {
	Keep int `json:"keep"`
	Segments []SegmentInput `json:"segments"`
	Commit bool `json:"commit"`
}

func (s *Server) ListRoutes(writer http.ResponseWriter, request *http.Request) {
	values := []model.Route{}
	for _, campaignID := range s.app.Routes.Campaigns() {
		route, exists := s.app.Routes.Active(campaignID)
		if exists {
			values = append(values, route)
		}
	}
	writeJSON(writer, http.StatusOK, map[string]any{"routes": values})
}

func (s *Server) PreviewRoute(writer http.ResponseWriter, request *http.Request) {
	campaignID := chi.URLParam(request, "campaignID")
	var input PreviewRouteRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, service.Invalid("invalid_json", err.Error()))
		return
	}
	segments := make([]model.Segment, 0, len(input.Segments))
	for _, value := range input.Segments {
		segment, err := model.NewSegment(value.From, value.To, value.Valve, campaignID)
		if err != nil {
			writeError(writer, service.Invalid("invalid_segment", err.Error()))
			return
		}
		segments = append(segments, segment)
	}
	preview, err := s.app.PreviewRoute(campaignID, input.Keep, segments)
	if err != nil {
		writeError(writer, err)
		return
	}
	if input.Commit {
		preview, err = s.app.CommitRoutePreview(preview)
		if err != nil {
			writeError(writer, err)
			return
		}
	}
	writeJSON(writer, http.StatusOK, preview)
}

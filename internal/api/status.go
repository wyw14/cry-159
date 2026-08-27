package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"oilseed/internal/model"
	"oilseed/internal/service"
)

func (s *Server) SolventStatus(writer http.ResponseWriter, request *http.Request) {
	campaignID := request.URL.Query().Get("campaign_id")
	used, capacity := s.app.Condenser.Capacity()
	status := map[string]any{
		"pumps": s.app.SolventPump.Statuses(),
		"condenser_used": used,
		"condenser_capacity": capacity,
		"condenser_running": s.app.Condenser.Running(),
	}
	if campaignID != "" {
		status["recovered_liters"] = s.app.SolventLoop.Recovered(campaignID)
		if route, exists := s.app.SolventRoutes.Route(campaignID); exists {
			status["route"] = route
			owners := map[string]string{}
			for _, segment := range route.Segments {
				if owner, found := s.app.SolventRoutes.Owner(segment.Valve); found {
					owners[segment.Valve] = owner
				}
			}
			status["valve_owners"] = owners
		}
	}
	writeJSON(writer, http.StatusOK, status)
}

func (s *Server) QualityStatus(writer http.ResponseWriter, request *http.Request) {
	campaignID := request.URL.Query().Get("campaign_id")
	values := []model.QualitySample{}
	if campaignID != "" {
		values = s.app.Quality.Samples(campaignID)
	}
	writeJSON(writer, http.StatusOK, map[string]any{"samples": values})
}

func (s *Server) IncidentStatus(writer http.ResponseWriter, request *http.Request) {
	openOnly := request.URL.Query().Get("open") == "true"
	writeJSON(writer, http.StatusOK, map[string]any{"incidents": s.app.Incidents.List(openOnly)})
}

func (s *Server) RecordFlow(writer http.ResponseWriter, request *http.Request) {
	var frame model.FlowFrame
	if err := decodeJSON(request, &frame); err != nil {
		writeError(writer, service.Invalid("invalid_flow_frame", err.Error()))
		return
	}
	if err := s.app.RecordFlow(frame); err != nil {
		writeError(writer, service.Invalid("flow_rejected", err.Error()))
		return
	}
	status, _ := s.app.RouteTracker.Status(frame.RouteID)
	writeJSON(writer, http.StatusAccepted, status)
}

func (s *Server) ResolveIncident(writer http.ResponseWriter, request *http.Request) {
	id := chi.URLParam(request, "incidentID")
	incident, err := s.app.Incidents.Resolve(id, s.app.Now())
	if err != nil {
		writeError(writer, service.Missing("incident_not_found", err.Error()))
		return
	}
	writeJSON(writer, http.StatusOK, incident)
}

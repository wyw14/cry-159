package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"oilseed/internal/service"
)

func (s *Server) GetResult(writer http.ResponseWriter, request *http.Request) {
	id := chi.URLParam(request, "campaignID")
	result, exists := s.app.Result(id)
	if !exists {
		writeError(writer, service.Missing("result_not_found", "campaign result not available"))
		return
	}
	decision, hasDecision := s.app.Release.Decision(id)
	process, hasProcess := s.app.Refinery.State(id)
	writeJSON(writer, http.StatusOK, map[string]any{
		"result": result,
		"release_decision": decision,
		"has_release_decision": hasDecision,
		"refinery_process": process,
		"has_refinery_process": hasProcess,
	})
}

package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"oilseed/internal/service"
)

type Server struct {
	app *service.App
	router chi.Router
}

func NewServer(app *service.App) (*Server, error) {
	if app == nil {
		return nil, service.Invalid("app_required", "service app is required")
	}
	server := &Server{app: app, router: chi.NewRouter()}
	server.routes()
	return server, nil
}

func (s *Server) routes() {
	s.router.Get("/healthz", s.Health)
	s.router.Route("/api", func(router chi.Router) {
		router.Get("/campaigns", s.ListCampaigns)
		router.Post("/campaigns", s.StartCampaign)
		router.Get("/campaigns/{campaignID}", s.GetCampaign)
		router.Post("/campaigns/{campaignID}/advance", s.AdvanceCampaign)
		router.Post("/campaigns/{campaignID}/recover", s.RecoverCampaign)
		router.Get("/campaigns/{campaignID}/result", s.GetResult)
		router.Get("/routes", s.ListRoutes)
		router.Post("/routes/{campaignID}/preview", s.PreviewRoute)
		router.Get("/solvent", s.SolventStatus)
		router.Post("/solvent/flow", s.RecordFlow)
		router.Get("/quality", s.QualityStatus)
		router.Get("/incidents", s.IncidentStatus)
		router.Post("/incidents/{incidentID}/resolve", s.ResolveIncident)
		router.Post("/refinery/recipes", s.RecipeUpload)
	})
}

func (s *Server) Handler() http.Handler {
	return s.router
}

func (s *Server) Health(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"status": "ok", "summary": s.app.Summary()})
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	json.NewEncoder(writer).Encode(value)
}

func writeError(writer http.ResponseWriter, err error) {
	status, payload := service.ClassifyError(err)
	writeJSON(writer, status, payload)
}

func decodeJSON(request *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, request.Body, 1024*1024))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if decoder.More() {
		return errors.New("request contains multiple JSON values")
	}
	return nil
}

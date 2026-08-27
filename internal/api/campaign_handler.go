package api

import (
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"oilseed/internal/service"
)

type StartCampaignRequest struct {
	SeedLot string `json:"seed_lot"`
	ExtractionMilliseconds int `json:"extraction_milliseconds"`
}

func (s *Server) StartCampaign(writer http.ResponseWriter, request *http.Request) {
	var input StartCampaignRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, service.Invalid("invalid_json", err.Error()))
		return
	}
	if input.SeedLot == "" {
		writeError(writer, service.Invalid("seed_lot_required", "seed_lot is required"))
		return
	}
	if input.ExtractionMilliseconds <= 0 {
		input.ExtractionMilliseconds = 25
	}
	if input.ExtractionMilliseconds > 5000 {
		writeError(writer, service.Invalid("duration_out_of_range", "extraction duration exceeds control limit"))
		return
	}
	campaignValue, err := s.app.StartCampaign(request.Context(), input.SeedLot, time.Duration(input.ExtractionMilliseconds)*time.Millisecond)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, campaignValue)
}

func (s *Server) ListCampaigns(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"campaigns": s.app.Campaigns.Campaigns()})
}

func (s *Server) GetCampaign(writer http.ResponseWriter, request *http.Request) {
	id := chi.URLParam(request, "campaignID")
	campaignValue, exists := s.app.Campaigns.Campaign(id)
	if !exists {
		writeError(writer, service.Missing("campaign_not_found", "campaign not found"))
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"campaign": campaignValue, "events": s.app.EventIndex.CampaignEvents(id)})
}

func (s *Server) AdvanceCampaign(writer http.ResponseWriter, request *http.Request) {
	id := chi.URLParam(request, "campaignID")
	campaignValue, err := s.app.RunWorkflow(request.Context(), id)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, campaignValue)
}

func (s *Server) RecoverCampaign(writer http.ResponseWriter, request *http.Request) {
	id := chi.URLParam(request, "campaignID")
	required, err := strconv.Atoi(request.URL.Query().Get("required"))
	if err != nil || required <= 0 {
		writeError(writer, service.Invalid("required_invalid", "required must be a positive integer"))
		return
	}
	archive, err := io.ReadAll(io.LimitReader(request.Body, 8*1024*1024))
	if err != nil {
		writeError(writer, service.Invalid("archive_read_failed", err.Error()))
		return
	}
	if err := s.app.Campaigns.Restore(id, archive, required); err != nil {
		writeError(writer, service.Invalid("archive_rejected", err.Error()))
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"campaign_id": id, "restored": true})
}

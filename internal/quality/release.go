package quality

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"oilseed/internal/model"
)

type ReleaseDecision struct {
	CampaignID string `json:"campaign_id"`
	Revision string `json:"revision"`
	Approved bool `json:"approved"`
	Reason string `json:"reason"`
	DecidedAt time.Time `json:"decided_at"`
}

type ReleaseGate struct {
	mu sync.RWMutex
	decisions map[string]ReleaseDecision
	maxAcid int
	maxMoisture int
	maxColor int
}

func NewReleaseGate(maxAcid, maxMoisture, maxColor int) (*ReleaseGate, error) {
	if maxAcid <= 0 || maxMoisture <= 0 || maxColor <= 0 {
		return nil, errors.New("release limits must be positive")
	}
	return &ReleaseGate{decisions: map[string]ReleaseDecision{}, maxAcid: maxAcid, maxMoisture: maxMoisture, maxColor: maxColor}, nil
}

func (g *ReleaseGate) Decide(campaign model.Campaign, sample model.QualitySample, now time.Time) ReleaseDecision {
	decision := ReleaseDecision{CampaignID: campaign.ID, Revision: campaign.Revision, Approved: true, DecidedAt: now.UTC()}
	switch {
	case sample.CampaignID != campaign.ID:
		decision.Approved = false
		decision.Reason = "quality sample belongs to another campaign"
	case sample.AcidMilli > g.maxAcid:
		decision.Approved = false
		decision.Reason = fmt.Sprintf("acid value %d exceeds %d", sample.AcidMilli, g.maxAcid)
	case sample.MoisturePPM > g.maxMoisture:
		decision.Approved = false
		decision.Reason = fmt.Sprintf("moisture %d exceeds %d", sample.MoisturePPM, g.maxMoisture)
	case sample.ColorIndex > g.maxColor:
		decision.Approved = false
		decision.Reason = fmt.Sprintf("color %d exceeds %d", sample.ColorIndex, g.maxColor)
	default:
		decision.Reason = "quality evidence satisfies release limits"
	}
	g.mu.Lock()
	g.decisions[campaign.ID] = decision
	g.mu.Unlock()
	return decision
}

func (g *ReleaseGate) Decision(campaignID string) (ReleaseDecision, bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	decision, exists := g.decisions[campaignID]
	return decision, exists
}

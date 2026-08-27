package model

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type QualitySample struct {
	ID string `json:"id"`
	CampaignID string `json:"campaign_id"`
	Sequence uint64 `json:"sequence"`
	AcidMilli int `json:"acid_milli"`
	MoisturePPM int `json:"moisture_ppm"`
	ColorIndex int `json:"color_index"`
	Raw []byte `json:"raw"`
	CapturedAt time.Time `json:"captured_at"`
}

func NewQualitySample(campaignID string, sequence uint64, acid, moisture, color int, raw []byte, now time.Time) (QualitySample, error) {
	sample := QualitySample{
		ID: uuid.NewString(),
		CampaignID: campaignID,
		Sequence: sequence,
		AcidMilli: acid,
		MoisturePPM: moisture,
		ColorIndex: color,
		Raw: append([]byte(nil), raw...),
		CapturedAt: now.UTC(),
	}
	if err := sample.Validate(); err != nil {
		return QualitySample{}, err
	}
	return sample, nil
}

func (s QualitySample) Validate() error {
	if _, err := uuid.Parse(s.ID); err != nil {
		return fmt.Errorf("sample id: %w", err)
	}
	if _, err := uuid.Parse(s.CampaignID); err != nil {
		return fmt.Errorf("campaign id: %w", err)
	}
	if s.Sequence == 0 {
		return errors.New("quality sequence must start at one")
	}
	if s.AcidMilli < 0 || s.MoisturePPM < 0 || s.ColorIndex < 0 {
		return errors.New("quality values cannot be negative")
	}
	if s.CapturedAt.IsZero() {
		return errors.New("capture time is required")
	}
	return nil
}

func (s QualitySample) Clone() QualitySample {
	s.Raw = append([]byte(nil), s.Raw...)
	return s
}

type Recipe struct {
	ID string `json:"id"`
	Name string `json:"name"`
	CausticPPM int `json:"caustic_ppm"`
	BleachPPM int `json:"bleach_ppm"`
	TargetAcidMilli int `json:"target_acid_milli"`
	Revision string `json:"revision"`
}

func NewRecipe(name string, caustic, bleach, target int) (Recipe, error) {
	recipe := Recipe{
		ID: uuid.NewString(),
		Name: strings.TrimSpace(name),
		CausticPPM: caustic,
		BleachPPM: bleach,
		TargetAcidMilli: target,
		Revision: uuid.NewString(),
	}
	if err := recipe.Validate(); err != nil {
		return Recipe{}, err
	}
	return recipe, nil
}

func (r Recipe) Validate() error {
	if _, err := uuid.Parse(r.ID); err != nil {
		return fmt.Errorf("recipe id: %w", err)
	}
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("recipe name is required")
	}
	if r.CausticPPM <= 0 || r.BleachPPM <= 0 || r.TargetAcidMilli <= 0 {
		return errors.New("recipe targets must be positive")
	}
	if r.CausticPPM > 100000 || r.BleachPPM > 100000 {
		return errors.New("recipe dosage exceeds operating range")
	}
	return nil
}

type Event struct {
	ID string `json:"id"`
	CampaignID string `json:"campaign_id"`
	Kind string `json:"kind"`
	Sequence uint64 `json:"sequence"`
	OccurredAt time.Time `json:"occurred_at"`
	Attributes map[string]string `json:"attributes"`
}

func NewEvent(campaignID, kind string, sequence uint64, attributes map[string]string, now time.Time) (Event, error) {
	event := Event{
		ID: uuid.NewString(),
		CampaignID: campaignID,
		Kind: strings.TrimSpace(kind),
		Sequence: sequence,
		OccurredAt: now.UTC(),
		Attributes: CloneStringMap(attributes),
	}
	if err := event.Validate(); err != nil {
		return Event{}, err
	}
	return event, nil
}

func (e Event) Validate() error {
	if _, err := uuid.Parse(e.ID); err != nil {
		return fmt.Errorf("event id: %w", err)
	}
	if e.Kind == "" || e.Sequence == 0 || e.OccurredAt.IsZero() {
		return errors.New("event kind, sequence and time are required")
	}
	return nil
}

func (e Event) Clone() Event {
	e.Attributes = CloneStringMap(e.Attributes)
	return e
}

func CloneStringMap(input map[string]string) map[string]string {
	if input == nil {
		return nil
	}
	result := make(map[string]string, len(input))
	for key, value := range input {
		result[key] = value
	}
	return result
}

type Incident struct {
	ID string `json:"id"`
	CampaignID string `json:"campaign_id"`
	Code string `json:"code"`
	Message string `json:"message"`
	Open bool `json:"open"`
	RaisedAt time.Time `json:"raised_at"`
	ResolvedAt *time.Time `json:"resolved_at,omitempty"`
}

func NewIncident(campaignID, code, message string, now time.Time) (Incident, error) {
	incident := Incident{
		ID: uuid.NewString(),
		CampaignID: campaignID,
		Code: strings.TrimSpace(code),
		Message: strings.TrimSpace(message),
		Open: true,
		RaisedAt: now.UTC(),
	}
	if incident.Code == "" || incident.Message == "" {
		return Incident{}, errors.New("incident code and message are required")
	}
	return incident, nil
}

func (i Incident) Resolve(now time.Time) (Incident, error) {
	if !i.Open {
		return Incident{}, errors.New("incident already resolved")
	}
	if now.Before(i.RaisedAt) {
		return Incident{}, errors.New("resolution precedes incident")
	}
	value := now.UTC()
	i.Open = false
	i.ResolvedAt = &value
	return i, nil
}

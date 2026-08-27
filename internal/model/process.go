package model

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Segment struct {
	ID string `json:"id"`
	From string `json:"from"`
	To string `json:"to"`
	Valve string `json:"valve"`
	Owner string `json:"owner"`
	Direction string `json:"direction"`
}

func NewSegment(from, to, valve, owner string) (Segment, error) {
	segment := Segment{
		ID: uuid.NewString(),
		From: strings.TrimSpace(from),
		To: strings.TrimSpace(to),
		Valve: strings.TrimSpace(valve),
		Owner: strings.TrimSpace(owner),
		Direction: "forward",
	}
	if err := segment.Validate(); err != nil {
		return Segment{}, err
	}
	return segment, nil
}

func (s Segment) Validate() error {
	if _, err := uuid.Parse(s.ID); err != nil {
		return fmt.Errorf("segment id: %w", err)
	}
	if s.From == "" || s.To == "" || s.Valve == "" || s.Owner == "" {
		return errors.New("segment endpoints, valve and owner are required")
	}
	if s.From == s.To {
		return errors.New("segment endpoints must differ")
	}
	if s.Direction != "forward" && s.Direction != "reverse" {
		return fmt.Errorf("unsupported segment direction %q", s.Direction)
	}
	return nil
}

func CloneSegments(values []Segment) []Segment {
	if values == nil {
		return nil
	}
	copyOf := make([]Segment, len(values))
	copy(copyOf, values)
	return copyOf
}

type Route struct {
	ID string `json:"id"`
	CampaignID string `json:"campaign_id"`
	Revision string `json:"revision"`
	Committed bool `json:"committed"`
	Segments []Segment `json:"segments"`
	CreatedAt time.Time `json:"created_at"`
}

func NewRoute(campaignID string, segments []Segment, now time.Time) (Route, error) {
	route := Route{
		ID: uuid.NewString(),
		CampaignID: campaignID,
		Revision: uuid.NewString(),
		Segments: CloneSegments(segments),
		CreatedAt: now.UTC(),
	}
	if err := route.Validate(); err != nil {
		return Route{}, err
	}
	return route, nil
}

func (r Route) Validate() error {
	if _, err := uuid.Parse(r.ID); err != nil {
		return fmt.Errorf("route id: %w", err)
	}
	if _, err := uuid.Parse(r.CampaignID); err != nil {
		return fmt.Errorf("campaign id: %w", err)
	}
	if len(r.Segments) == 0 {
		return errors.New("route requires at least one segment")
	}
	owners := map[string]struct{}{}
	for index, segment := range r.Segments {
		if err := segment.Validate(); err != nil {
			return fmt.Errorf("segment %d: %w", index, err)
		}
		if index > 0 && r.Segments[index-1].To != segment.From {
			return fmt.Errorf("segment %d is disconnected", index)
		}
		if _, exists := owners[segment.Valve]; exists {
			return fmt.Errorf("valve %s appears more than once", segment.Valve)
		}
		owners[segment.Valve] = struct{}{}
	}
	return nil
}

func (r Route) Clone() Route {
	r.Segments = CloneSegments(r.Segments)
	return r
}

type FlowFrame struct {
	RouteID string `json:"route_id"`
	Sequence uint64 `json:"sequence"`
	LitersPerMinute int `json:"liters_per_minute"`
	CRC uint32 `json:"crc"`
}

func (f FlowFrame) Validate() error {
	if strings.TrimSpace(f.RouteID) == "" {
		return errors.New("route id is required")
	}
	if f.Sequence == 0 {
		return errors.New("flow sequence must start at one")
	}
	if f.LitersPerMinute < 0 {
		return errors.New("flow cannot be negative")
	}
	return nil
}

type StageSpec struct {
	Name string `json:"name"`
	TemperatureC int `json:"temperature_c"`
	PressureKPa int `json:"pressure_kpa"`
	Load int64 `json:"load"`
}

func (s StageSpec) Validate() error {
	if strings.TrimSpace(s.Name) == "" {
		return errors.New("stage name is required")
	}
	if s.TemperatureC < 20 || s.TemperatureC > 220 {
		return errors.New("stage temperature outside operating range")
	}
	if s.PressureKPa < 10 || s.PressureKPa > 500 {
		return errors.New("stage pressure outside operating range")
	}
	if s.Load <= 0 {
		return errors.New("stage load must be positive")
	}
	return nil
}

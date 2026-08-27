package journal

import (
	"errors"
	"sort"
	"sync"
	"time"

	"oilseed/internal/model"
)

type EventIndex struct {
	mu sync.RWMutex
	byCampaign map[string][]model.Event
	lastSequence map[string]uint64
}

func NewEventIndex() *EventIndex {
	return &EventIndex{
		byCampaign: map[string][]model.Event{},
		lastSequence: map[string]uint64{},
	}
}

func (i *EventIndex) Apply(event model.Event) error {
	if err := event.Validate(); err != nil {
		return err
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	expected := i.lastSequence[event.CampaignID] + 1
	if event.Sequence != expected {
		return errors.New("event sequence is not contiguous")
	}
	i.byCampaign[event.CampaignID] = append(i.byCampaign[event.CampaignID], event.Clone())
	i.lastSequence[event.CampaignID] = event.Sequence
	return nil
}

func (i *EventIndex) NextSequence(campaignID string) uint64 {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.lastSequence[campaignID] + 1
}

func (i *EventIndex) CampaignEvents(campaignID string) []model.Event {
	i.mu.RLock()
	defer i.mu.RUnlock()
	values := i.byCampaign[campaignID]
	result := make([]model.Event, len(values))
	for index, event := range values {
		result[index] = event.Clone()
	}
	return result
}

func (i *EventIndex) CampaignIDs() []string {
	i.mu.RLock()
	defer i.mu.RUnlock()
	ids := make([]string, 0, len(i.byCampaign))
	for id := range i.byCampaign {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

type Recorder struct {
	store *Store
	index *EventIndex
	now func() time.Time
}

func NewRecorder(store *Store, index *EventIndex, now func() time.Time) (*Recorder, error) {
	if store == nil || index == nil || now == nil {
		return nil, errors.New("recorder dependencies are required")
	}
	return &Recorder{store: store, index: index, now: now}, nil
}

func (r *Recorder) Record(campaignID, kind string, attributes map[string]string) (model.Event, error) {
	sequence := r.index.NextSequence(campaignID)
	event, err := model.NewEvent(campaignID, kind, sequence, attributes, r.now())
	if err != nil {
		return model.Event{}, err
	}
	if err := r.store.AppendEvent(event); err != nil {
		return model.Event{}, err
	}
	if err := r.index.Apply(event); err != nil {
		return model.Event{}, err
	}
	return event.Clone(), nil
}

func (r *Recorder) Replay() error {
	events, err := r.store.Events()
	if err != nil {
		return err
	}
	for _, event := range events {
		if err := r.index.Apply(event); err != nil {
			return err
		}
	}
	return nil
}

package campaign

import (
	"sync"

	"oilseed/internal/extractor"
)

type DeviceJournal struct {
	mu sync.RWMutex
	snapshots map[string][]extractor.Snapshot
}

func NewDeviceJournal() *DeviceJournal {
	return &DeviceJournal{snapshots: map[string][]extractor.Snapshot{}}
}

func (j *DeviceJournal) Listener(machine *extractor.StateMachine) extractor.Listener {
	return func(snapshot extractor.Snapshot) {
		committed := machine.Snapshot()
		j.mu.Lock()
		j.snapshots[committed.CampaignID] = append(j.snapshots[committed.CampaignID], committed)
		j.mu.Unlock()
	}
}

func (j *DeviceJournal) Snapshots(campaignID string) []extractor.Snapshot {
	j.mu.RLock()
	defer j.mu.RUnlock()
	values := j.snapshots[campaignID]
	result := make([]extractor.Snapshot, len(values))
	copy(result, values)
	return result
}

func (j *DeviceJournal) Latest(campaignID string) (extractor.Snapshot, bool) {
	values := j.Snapshots(campaignID)
	if len(values) == 0 {
		return extractor.Snapshot{}, false
	}
	return values[len(values)-1], true
}

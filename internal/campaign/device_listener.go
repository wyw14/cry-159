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

// Listener returns a state machine listener that records the committed
// snapshot. The transition already passes the committed snapshot, so the
// listener must not re-enter the state machine (for example by calling
// machine.Snapshot): doing so while the state machine still held its write
// lock deadlocked, stalling every subsequent status read and batch advance on
// the same device until restart.
func (j *DeviceJournal) Listener(machine *extractor.StateMachine) extractor.Listener {
	_ = machine
	return func(snapshot extractor.Snapshot) {
		j.mu.Lock()
		j.snapshots[snapshot.CampaignID] = append(j.snapshots[snapshot.CampaignID], snapshot)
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

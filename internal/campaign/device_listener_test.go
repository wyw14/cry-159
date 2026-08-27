package campaign

import (
	"testing"
	"time"

	"oilseed/internal/extractor"
)

// TestDeviceJournalListenerUsesCommittedSnapshot guards the control-plane
// freeze: the listener must not re-enter the state machine (it previously
// called machine.Snapshot() inside the transition callback, deadlocking under
// the write lock). It must record the snapshot handed to it instead.
func TestDeviceJournalListenerUsesCommittedSnapshot(t *testing.T) {
	machine, err := extractor.NewStateMachine("extractor-A", time.Now())
	if err != nil {
		t.Fatalf("new state machine: %v", err)
	}
	journal := NewDeviceJournal()
	if err := machine.AddListener(journal.Listener(machine)); err != nil {
		t.Fatalf("add listener: %v", err)
	}

	done := make(chan error, 1)
	go func() {
		done <- machine.Transition(extractor.StateFilling, "campaign-A", time.Now())
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("transition returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("transition deadlocked: listener re-entered state machine under write lock")
	}

	latest, ok := journal.Latest("campaign-A")
	if !ok {
		t.Fatal("expected a committed device snapshot")
	}
	if latest.State != extractor.StateFilling || latest.CampaignID != "campaign-A" {
		t.Fatalf("unexpected committed snapshot: %+v", latest)
	}
}

package extractor_test

import (
	"testing"
	"time"

	"oilseed/internal/extractor"
)

func TestExtractorListenerCanReadCommittedState(t *testing.T) {
	machine, err := extractor.NewStateMachine("extractor-test", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	observed := make(chan extractor.Snapshot, 1)
	if err := machine.AddListener(func(snapshot extractor.Snapshot) {
		observed <- machine.Snapshot()
	}); err != nil {
		t.Fatal(err)
	}
	finished := make(chan error, 1)
	go func() {
		finished <- machine.Transition(extractor.StateFilling, "campaign-one", time.Now())
	}()
	select {
	case err := <-finished:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(150 * time.Millisecond):
		t.Fatal("state transition deadlocked while listener read snapshot")
	}
	select {
	case snapshot := <-observed:
		if snapshot.State != extractor.StateFilling {
			t.Fatalf("listener saw %s", snapshot.State)
		}
	case <-time.After(150 * time.Millisecond):
		t.Fatal("listener did not observe committed state")
	}
}

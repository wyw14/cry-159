package extractor

import (
	"sync"
	"testing"
	"time"
)

// TestTransitionReentrantListenerDoesNotDeadlock reproduces the control-plane
// freeze: a listener that re-enters the state machine while a transition is
// in flight must not block. Previously Transition notified listeners under the
// write lock, and DeviceJournal.Listener called machine.Snapshot() (which
// tried to RLock the same mutex), deadlocking the worker and stalling every
// status read / batch advance on that device until restart.
func TestTransitionReentrantListenerDoesNotDeadlock(t *testing.T) {
	machine, err := NewStateMachine("extractor-A", time.Now())
	if err != nil {
		t.Fatalf("new state machine: %v", err)
	}

	ready := make(chan struct{}, 1)
	reentrant := func(snapshot Snapshot) {
		// Re-enter the state machine exactly the way the old device journal did.
		_ = machine.Snapshot()
		select {
		case ready <- struct{}{}:
		default:
		}
	}
	if err := machine.AddListener(reentrant); err != nil {
		t.Fatalf("add listener: %v", err)
	}

	done := make(chan error, 1)
	go func() {
		done <- machine.Transition(StateFilling, "campaign-A", time.Now())
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("transition returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("transition deadlocked: listener re-entry blocked under write lock")
	}

	select {
	case <-ready:
		// listener ran and re-entered the machine successfully
	case <-time.After(time.Second):
		t.Fatal("listener was never notified")
	}
}

// TestConcurrentTransitionsAndSnapshots exercises the read/write paths under
// concurrency to catch any remaining lock-ordering regression.
func TestConcurrentTransitionsAndSnapshots(t *testing.T) {
	machine, err := NewStateMachine("extractor-B", time.Now())
	if err != nil {
		t.Fatalf("new state machine: %v", err)
	}

	var wg sync.WaitGroup
	stop := make(chan struct{})

	// Reader: mirrors status queries hitting Snapshot() while transitions run.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
				_ = machine.Snapshot()
			}
		}
	}()

	// Driver: cycle idle -> filling -> extracting -> draining -> stopped -> idle.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 50; i++ {
			campaignID := "campaign-C"
			_ = machine.Transition(StateFilling, campaignID, time.Now())
			_ = machine.Transition(StateExtracting, campaignID, time.Now())
			_ = machine.Transition(StateDraining, campaignID, time.Now())
			_ = machine.Transition(StateStopped, campaignID, time.Now())
			_ = machine.Transition(StateIdle, "", time.Now())
		}
	}()

	close(stop)
	wg.Wait()
}

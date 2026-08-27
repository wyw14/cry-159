package condenser_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"oilseed/internal/condenser"
)

func TestFailedCondenserPreflightReturnsCapacity(t *testing.T) {
	admission, err := condenser.NewAdmission(2)
	if err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	for index := 0; index < 2; index++ {
		group.Add(1)
		go func() {
			defer group.Done()
			err := admission.Execute(context.Background(), 1, func() error {
				return errors.New("dew point proof rejected")
			}, func() error {
				return nil
			})
			if err == nil {
				t.Error("failed preflight unexpectedly succeeded")
			}
		}()
	}
	group.Wait()
	used, _ := admission.Usage()
	if used != 0 {
		t.Fatalf("failed preflights retained capacity: %d", used)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := admission.Execute(ctx, 2, func() error { return nil }, func() error { return nil }); err != nil {
		t.Fatalf("next condenser task could not start: %v", err)
	}
}

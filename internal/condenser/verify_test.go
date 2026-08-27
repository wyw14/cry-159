package condenser_test

import (
	"context"
	"testing"
	"time"

	"oilseed/internal/condenser"
)

func TestCondenserRetryDoesNotAccumulateTimers(t *testing.T) {
	pressure := make(chan bool, 100)
	for index := 0; index < 100; index++ {
		pressure <- false
	}
	loop := condenser.NewRetryLoop()
	err := loop.WaitForStable(context.Background(), pressure, time.Minute, 100)
	if err == nil {
		t.Fatal("unstable pressure unexpectedly succeeded")
	}
	attempts, active := loop.Metrics()
	if attempts != 100 {
		t.Fatalf("recorded %d attempts", attempts)
	}
	if active != 0 {
		t.Fatalf("retry loop retained %d timers", active)
	}
}

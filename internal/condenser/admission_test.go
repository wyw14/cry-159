package condenser

import (
	"context"
	"errors"
	"testing"
)

// TestExecute_PreflightFailureReleasesAdmission guards against the regression
// where a failing dew point self-check (preflight) leaked one unit of
// admission per attempt. With capacity 8, eight consecutive self-check errors
// used to exhaust admission, so subsequent batches could no longer gain entry
// until the process was restarted. After the fix, each failed preflight must
// release the weight it acquired.
func TestExecute_PreflightFailureReleasesAdmission(t *testing.T) {
	admission, err := NewAdmission(8)
	if err != nil {
		t.Fatalf("NewAdmission: %v", err)
	}
	preflightErr := errors.New("dew point self-check failed")
	ctx := context.Background()

	for attempt := 0; attempt < 8; attempt++ {
		err := admission.Execute(ctx, 1, func() error { return preflightErr }, func() error {
			t.Fatal("run should not execute when preflight fails")
			return nil
		})
		if !errors.Is(err, preflightErr) {
			t.Fatalf("attempt %d: expected preflight error, got %v", attempt, err)
		}
	}

	used, capacity := admission.Usage()
	if used != 0 {
		t.Fatalf("admission leaked after preflight failures: used=%d capacity=%d", used, capacity)
	}

	// A subsequent batch must still be able to gain admission without a restart.
	if err := admission.Acquire(ctx, 1); err != nil {
		t.Fatalf("admission exhausted after preflight failures: %v", err)
	}
}

// TestExecute_RunFailureReleasesAdmission ensures the run-error path keeps
// releasing the weight it acquired.
func TestExecute_RunFailureReleasesAdmission(t *testing.T) {
	admission, err := NewAdmission(8)
	if err != nil {
		t.Fatalf("NewAdmission: %v", err)
	}
	runErr := errors.New("run failed")
	ctx := context.Background()

	if err := admission.Execute(ctx, 1, func() error { return nil }, func() error { return runErr }); !errors.Is(err, runErr) {
		t.Fatalf("expected run error, got %v", err)
	}
	if used, _ := admission.Usage(); used != 0 {
		t.Fatalf("admission leaked after run failure: used=%d", used)
	}
}

// TestExecute_AcquireCtxCancelDoesNotLeak ensures that when admission is
// exhausted and the caller's context is canceled, Execute returns ctx.Err()
// without altering the in-use counter (it never acquired the weight).
func TestExecute_AcquireCtxCancelDoesNotLeak(t *testing.T) {
	admission, err := NewAdmission(1)
	if err != nil {
		t.Fatalf("NewAdmission: %v", err)
	}
	// Fill the single slot so the next Acquire must wait.
	if err := admission.Acquire(context.Background(), 1); err != nil {
		t.Fatalf("fill acquire: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := admission.Execute(ctx, 1, func() error { return nil }, func() error { return nil }); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	used, _ := admission.Usage()
	if used != 1 {
		t.Fatalf("admission leaked on canceled acquire: used=%d", used)
	}
}

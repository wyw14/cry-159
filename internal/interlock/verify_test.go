package interlock_test

import (
	"testing"

	"oilseed/internal/interlock"
)

func TestNoSolventFaultDoesNotBecomeTypedNilError(t *testing.T) {
	detector := interlock.NewSolventDetector("safe-sensor", 500, func() (int, error) {
		return 20, nil
	})
	if err := detector.Check(); err != nil {
		t.Fatalf("safe detector returned non-nil error: %v", err)
	}
}

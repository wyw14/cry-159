package evaporator_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"oilseed/internal/evaporator"
	"oilseed/internal/model"
)

func TestEvaporatorFanInClosesAfterEveryStageSender(t *testing.T) {
	fast, err := evaporator.NewStageWorker(model.StageSpec{Name: "fast", TemperatureC: 90, PressureKPa: 120, Load: 300}, 0)
	if err != nil {
		t.Fatal(err)
	}
	fast.FailWith(errors.New("stage rejected"))
	slow, err := evaporator.NewStageWorker(model.StageSpec{Name: "slow", TemperatureC: 110, PressureKPa: 160, Load: 300}, 30*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	results, runErr := evaporator.NewCoordinator().Run(context.Background(), []*evaporator.StageWorker{fast, slow})
	if runErr == nil {
		t.Fatal("stage failure was lost")
	}
	if len(results) != 2 {
		t.Fatalf("collected %d stage results", len(results))
	}
	time.Sleep(60 * time.Millisecond)
}

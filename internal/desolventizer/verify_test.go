package desolventizer_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"oilseed/internal/desolventizer"
	"oilseed/internal/interlock"
	"oilseed/internal/journal"
)

type rejectedValve struct{}

func (rejectedValve) Open(string) error {
	return errors.New("actuator rejected")
}

func (rejectedValve) Close(string) error {
	return nil
}

func TestSteamValveFailureReachesCampaignResult(t *testing.T) {
	store, err := journal.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	recorder, err := journal.NewRecorder(store, journal.NewEventIndex(), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	permit, err := interlock.NewPermit()
	if err != nil {
		t.Fatal(err)
	}
	sequence, err := desolventizer.NewSequence(rejectedValve{}, permit, recorder, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	err = sequence.Run(context.Background(), "campaign-rejected", time.Millisecond)
	if err == nil || err.Error() != "actuator rejected" {
		t.Fatalf("steam valve failure did not propagate: %v", err)
	}
}

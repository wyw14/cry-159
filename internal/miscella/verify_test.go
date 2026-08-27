package miscella_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"oilseed/internal/miscella"
	"oilseed/internal/model"
)

func TestRoutePreviewCannotMutateActiveSegments(t *testing.T) {
	campaignID := uuid.NewString()
	first, err := model.NewSegment("extractor", "tank", "V1", campaignID)
	if err != nil {
		t.Fatal(err)
	}
	second, err := model.NewSegment("tank", "stage-one", "V2", campaignID)
	if err != nil {
		t.Fatal(err)
	}
	third, err := model.NewSegment("stage-one", "stage-two", "V3", campaignID)
	if err != nil {
		t.Fatal(err)
	}
	router := miscella.NewRouter()
	active, err := router.Register(campaignID, []model.Segment{first, second, third}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	bypass, err := model.NewSegment("tank", "bypass", "VB", campaignID)
	if err != nil {
		t.Fatal(err)
	}
	preview, err := router.Preview(campaignID, 1, []model.Segment{bypass})
	if err != nil {
		t.Fatal(err)
	}
	if preview.Committed {
		t.Fatal("preview must remain uncommitted")
	}
	after, ok := router.Active(campaignID)
	if !ok {
		t.Fatal("active route disappeared")
	}
	if after.Segments[1].ID != active.Segments[1].ID || after.Segments[2].ID != active.Segments[2].ID {
		t.Fatalf("preview mutated active route: %#v", after.Segments)
	}
}

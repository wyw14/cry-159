package miscella

import (
	"testing"
	"time"

	"oilseed/internal/model"
)

func mustSegment(t *testing.T, from, to, valve, owner string) model.Segment {
	t.Helper()
	segment, err := model.NewSegment(from, to, valve, owner)
	if err != nil {
		t.Fatalf("NewSegment(%s,%s,%s): %v", from, to, valve, err)
	}
	return segment
}

// Preview must not mutate the running route. The historical bug aliased the
// active route's backing array via active.Segments[:keep] and then appended
// replacement segments in place, silently growing the live solvent line even
// when the operator never confirmed the commit.
func TestPreviewDoesNotMutateActiveRoute(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	router := NewRouter()

	campaignID := "00000000-0000-0000-0000-000000000001"
	original := []model.Segment{
		mustSegment(t, "a", "b", "v1", campaignID),
		mustSegment(t, "b", "c", "v2", campaignID),
		mustSegment(t, "c", "d", "v3", campaignID),
	}
	if _, err := router.Register(campaignID, original, now); err != nil {
		t.Fatalf("Register: %v", err)
	}

	activeBefore, ok := router.Active(campaignID)
	if !ok {
		t.Fatalf("active route missing before preview")
	}
	if got := len(activeBefore.Segments); got != 3 {
		t.Fatalf("active segments before preview = %d, want 3", got)
	}

	// Bypass candidate: keep the first segment and append two new tail
	// segments. len(replacement) (2) <= cap-len(keep) (3-1=2), which is the
	// exact condition under which the old append mutated the shared array.
	replacement := []model.Segment{
		mustSegment(t, "b", "x", "v4", campaignID),
		mustSegment(t, "x", "y", "v5", campaignID),
	}
	preview, err := router.Preview(campaignID, 1, replacement)
	if err != nil {
		t.Fatalf("Preview: %v", err)
	}

	if preview.Committed {
		t.Fatalf("preview should not be committed")
	}
	if got := len(preview.Segments); got != 3 {
		t.Fatalf("preview segments = %d, want 3", got)
	}

	// Mutating the preview's segments must not bleed into the live route.
	preview.Segments[1].Valve = "tampered"

	activeAfter, ok := router.Active(campaignID)
	if !ok {
		t.Fatalf("active route missing after preview")
	}
	if got := len(activeAfter.Segments); got != 3 {
		t.Fatalf("active segments after preview = %d, want 3 (running line grew)", got)
	}
	want := original
	for index := range activeAfter.Segments {
		if activeAfter.Segments[index].Valve != want[index].Valve {
			t.Fatalf("segment %d valve = %q, want %q (running route was mutated by preview)",
				index, activeAfter.Segments[index].Valve, want[index].Valve)
		}
		if activeAfter.Segments[index].To != want[index].To {
			t.Fatalf("segment %d to = %q, want %q (pump would be sent to wrong evaporator stage)",
				index, activeAfter.Segments[index].To, want[index].To)
		}
	}

	// The active route id must not change just because a preview was viewed.
	if activeAfter.ID != activeBefore.ID {
		t.Fatalf("active route id changed from %s to %s without a commit", activeBefore.ID, activeAfter.ID)
	}
}

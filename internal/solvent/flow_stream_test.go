package solvent

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"oilseed/internal/miscella"
	"oilseed/internal/model"
)

// makeFrame builds a valid encoded flow frame for the given route/sequence/flow.
func makeFrame(t *testing.T, routeID string, sequence uint64, flow int) []byte {
	t.Helper()
	payload, err := EncodeFrame(model.FlowFrame{RouteID: routeID, Sequence: sequence, LitersPerMinute: flow})
	if err != nil {
		t.Fatalf("encode frame: %v", err)
	}
	return payload
}

// newTracker builds a RouteTracker with the project's stable-sample threshold (2).
func newTracker(t *testing.T) *miscella.RouteTracker {
	t.Helper()
	tracker, err := miscella.NewRouteTracker(2)
	if err != nil {
		t.Fatalf("new route tracker: %v", err)
	}
	return tracker
}

func TestConsumeSingleFrame(t *testing.T) {
	tracker := newTracker(t)
	stream, err := NewFlowStream(tracker)
	if err != nil {
		t.Fatalf("new flow stream: %v", err)
	}

	payload := makeFrame(t, "route-A", 1, 50)
	count, err := stream.Consume(bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("consume single frame: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected count 1, got %d", count)
	}
	status, ok := tracker.Status("route-A")
	if !ok || status.LastSequence != 1 || status.LitersPerMinute != 50 {
		t.Fatalf("unexpected status after single frame: %+v", status)
	}
	if status.Stable {
		t.Fatalf("single sample must not be stable, got %+v", status)
	}
}

// TestConsumeTwoBackToBackFrames reproduces the reported defect: when the
// device emits two flow records in immediate succession the framed stream
// arrives as a single byte buffer holding both newline-terminated frames.
// The original Consume treated each raw Read chunk as one frame, so the
// second record was mis-attributed (CRC mismatch then a false "stable" flag).
func TestConsumeTwoBackToBackFrames(t *testing.T) {
	tracker := newTracker(t)
	stream, err := NewFlowStream(tracker)
	if err != nil {
		t.Fatalf("new flow stream: %v", err)
	}

	two := append(makeFrame(t, "route-A", 1, 50), makeFrame(t, "route-A", 2, 50)...)
	// sanity: the concatenation still contains a trailing newline per frame.
	if strings.Count(string(two), "\n") != 2 {
		t.Fatalf("expected two newlines in concatenated payload, got %q", two)
	}

	count, err := stream.Consume(bytes.NewReader(two))
	if err != nil {
		t.Fatalf("consume two frames: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected count 2, got %d", count)
	}

	status, ok := tracker.Status("route-A")
	if !ok {
		t.Fatalf("route status missing after two frames")
	}
	if status.LastSequence != 2 {
		t.Fatalf("expected last sequence 2, got %d", status.LastSequence)
	}
	if status.LitersPerMinute != 50 {
		t.Fatalf("expected flow 50, got %d", status.LitersPerMinute)
	}
	// Both records belong to the same route; two equal-flow samples cross the
	// stable threshold of 2. That is correct *attribution* — the stable flag
	// must reflect exactly these two frames, not a mis-decoded remainder.
	if !status.Stable {
		t.Fatalf("two equal-flow samples on the same route should be stable, got %+v", status)
	}
}

// TestConsumePreservesOrderAcrossRoutes ensures each frame is attributed to
// its own route even when interleaved in one buffer.
func TestConsumePreservesOrderAcrossRoutes(t *testing.T) {
	tracker := newTracker(t)
	stream, err := NewFlowStream(tracker)
	if err != nil {
		t.Fatalf("new flow stream: %v", err)
	}

	payload := bytes.Join([][]byte{
		makeFrame(t, "route-A", 1, 40),
		makeFrame(t, "route-B", 1, 60),
		makeFrame(t, "route-A", 2, 40),
	}, nil)

	count, err := stream.Consume(bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("consume interleaved frames: %v", err)
	}
	if count != 3 {
		t.Fatalf("expected count 3, got %d", count)
	}
	for _, route := range []string{"route-A", "route-B"} {
		if _, ok := tracker.Status(route); !ok {
			t.Fatalf("route %s status missing", route)
		}
	}
}

// TestConsumeRejectsPartialFrame verifies that a frame missing its newline
// terminator is rejected rather than silently accepted as a complete frame.
func TestConsumeRejectsPartialFrame(t *testing.T) {
	tracker := newTracker(t)
	stream, err := NewFlowStream(tracker)
	if err != nil {
		t.Fatalf("new flow stream: %v", err)
	}
	// Drop the trailing newline -> incomplete frame, must error.
	partial := bytes.TrimRight(makeFrame(t, "route-A", 1, 50), "\n")
	_, err = stream.Consume(bytes.NewReader(partial))
	if err == nil {
		t.Fatalf("expected error for partial frame, got nil")
	}
}

// TestConsumeReaderReturningEOFOnly ensures an empty stream is a clean no-op.
func TestConsumeReaderReturningEOFOnly(t *testing.T) {
	tracker := newTracker(t)
	stream, err := NewFlowStream(tracker)
	if err != nil {
		t.Fatalf("new flow stream: %v", err)
	}
	count, err := stream.Consume(bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("consume empty: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected count 0, got %d", count)
	}
}

// TestConsumeStreamedByteAtATime simulates a slow device that delivers bytes
// across many small reads, including reads that split a frame mid-body. The
// line-oriented consumer must reassemble the full frame regardless.
type slowReader struct {
	data   []byte
	offset int
	chunk  int
}

func (s *slowReader) Read(p []byte) (int, error) {
	if s.offset >= len(s.data) {
		return 0, io.EOF
	}
	end := s.offset + s.chunk
	if end > len(s.data) {
		end = len(s.data)
	}
	n := copy(p, s.data[s.offset:end])
	s.offset += n
	return n, nil
}

func TestConsumeByteAtATime(t *testing.T) {
	tracker := newTracker(t)
	stream, err := NewFlowStream(tracker)
	if err != nil {
		t.Fatalf("new flow stream: %v", err)
	}

	two := append(makeFrame(t, "route-A", 1, 50), makeFrame(t, "route-A", 2, 50)...)
	reader := &slowReader{data: two, chunk: 1}

	count, err := stream.Consume(reader)
	if err != nil {
		t.Fatalf("consume byte-at-a-time: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected count 2, got %d", count)
	}
	status, ok := tracker.Status("route-A")
	if !ok || status.LastSequence != 2 {
		t.Fatalf("unexpected status after slow stream: %+v ok=%v", status, ok)
	}
}


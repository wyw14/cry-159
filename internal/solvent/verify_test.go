package solvent_test

import (
	"io"
	"testing"

	"oilseed/internal/miscella"
	"oilseed/internal/model"
	"oilseed/internal/solvent"
)

type flowChunks struct {
	chunks [][]byte
	index int
}

func (r *flowChunks) Read(target []byte) (int, error) {
	if r.index >= len(r.chunks) {
		return 0, io.EOF
	}
	chunk := r.chunks[r.index]
	r.index++
	return copy(target, chunk), nil
}

func TestFlowStreamHonorsProtocolFrameBoundaries(t *testing.T) {
	first, err := solvent.EncodeFrame(model.FlowFrame{RouteID: "route-A", Sequence: 1, LitersPerMinute: 70})
	if err != nil {
		t.Fatal(err)
	}
	second, err := solvent.EncodeFrame(model.FlowFrame{RouteID: "route-A", Sequence: 2, LitersPerMinute: 70})
	if err != nil {
		t.Fatal(err)
	}
	cut := len(first) / 2
	reader := &flowChunks{chunks: [][]byte{first[:cut], append(first[cut:], second...)}}
	tracker, err := miscella.NewRouteTracker(2)
	if err != nil {
		t.Fatal(err)
	}
	stream, err := solvent.NewFlowStream(tracker)
	if err != nil {
		t.Fatal(err)
	}
	count, err := stream.Consume(reader)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("decoded %d frames", count)
	}
	status, exists := tracker.Status("route-A")
	if !exists || !status.Stable || status.LastSequence != 2 {
		t.Fatalf("unexpected route status: %#v", status)
	}
}

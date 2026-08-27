package solvent

import (
	"bufio"
	"errors"
	"fmt"
	"io"

	"oilseed/internal/miscella"
)

type FlowStream struct {
	tracker *miscella.RouteTracker
}

func NewFlowStream(tracker *miscella.RouteTracker) (*FlowStream, error) {
	if tracker == nil {
		return nil, errors.New("route tracker is required")
	}
	return &FlowStream{tracker: tracker}, nil
}

func (s *FlowStream) Consume(reader io.Reader) (int, error) {
	buffered := bufio.NewReader(reader)
	count := 0
	for {
		payload, err := buffered.ReadBytes('\n')
		if len(payload) > 0 {
			if payload[len(payload)-1] != '\n' {
				return count, errors.New("truncated flow frame")
			}
			frame, decodeErr := DecodeFrame(payload)
			if decodeErr != nil {
				return count, decodeErr
			}
			if trackErr := s.tracker.Observe(frame); trackErr != nil {
				return count, trackErr
			}
			count++
		}
		if errors.Is(err, io.EOF) {
			return count, nil
		}
		if err != nil {
			return count, fmt.Errorf("read flow stream: %w", err)
		}
	}
}

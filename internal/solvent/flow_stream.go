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
	buffer := make([]byte, 64)
	for {
		read, err := buffered.Read(buffer)
		if read > 0 {
			frame, decodeErr := DecodeFrame(buffer[:read])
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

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

// Consume reads newline-terminated flow frames from reader until EOF. The
// device may batch several records into a single read, or split one record
// across several reads; each frame is delimited by a trailing '\n'. Decoding
// must therefore operate per-line rather than per raw read chunk, otherwise
// concatenated frames are mis-attributed (a CRC mismatch on the first chunk
// followed by a falsely "stable" second record).
func (s *FlowStream) Consume(reader io.Reader) (int, error) {
	if reader == nil {
		return 0, errors.New("flow stream reader is required")
	}
	buffered := bufio.NewReader(reader)
	count := 0
	for {
		line, err := buffered.ReadSlice('\n')
		if len(line) > 0 {
			// A complete frame ends with '\n'; an EOF without a trailing
			// newline means the final frame was truncated mid-body.
			if err != nil && !errors.Is(err, io.EOF) {
				if errors.Is(err, bufio.ErrBufferFull) {
					return count, errors.New("flow frame exceeds stream buffer")
				}
				return count, fmt.Errorf("read flow stream: %w", err)
			}
			if len(line) < 2 || line[len(line)-1] != '\n' {
				return count, errors.New("flow frame is not newline terminated")
			}
			frame, decodeErr := DecodeFrame(line)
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

package journal

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"oilseed/internal/model"
)

func RecoverPrefix(archive []byte, required int) ([]model.Event, error) {
	if required <= 0 {
		return nil, errors.New("required prefix must be positive")
	}
	reader, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, fmt.Errorf("open archive: %w", err)
	}
	result := make([]model.Event, 0, required)
	decoder := json.NewDecoder(reader)
	for len(result) < required {
		var event model.Event
		if err := decoder.Decode(&event); err != nil {
			reader.Close()
			return nil, fmt.Errorf("decode archive event: %w", err)
		}
		if err := event.Validate(); err != nil {
			reader.Close()
			return nil, err
		}
		result = append(result, event.Clone())
	}
	// Drain the remainder of the stream so the gzip trailer (length and CRC32
	// checksum) is verified. A prefix-only read stops before the trailer, so
	// Close alone cannot detect a corrupt or truncated archive; without this
	// drain a checksum-failed production trajectory would be accepted and the
	// trailing solvent-recovery event silently dropped during rebuild.
	if _, err := io.Copy(io.Discard, reader); err != nil {
		reader.Close()
		return nil, fmt.Errorf("verify archive checksum: %w", err)
	}
	if err := reader.Close(); err != nil {
		return nil, fmt.Errorf("close archive: %w", err)
	}
	if len(result) < required {
		return nil, fmt.Errorf("archive contains %d events, need %d", len(result), required)
	}
	return result, nil
}


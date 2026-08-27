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
	payload, readErr := io.ReadAll(reader)
	closeErr := reader.Close()
	if readErr != nil {
		return nil, fmt.Errorf("read archive: %w", readErr)
	}
	if closeErr != nil {
		return nil, fmt.Errorf("close archive: %w", closeErr)
	}
	decoder := json.NewDecoder(bytes.NewReader(payload))
	result := make([]model.Event, 0, required)
	for {
		var event model.Event
		err := decoder.Decode(&event)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("decode archive event: %w", err)
		}
		if err := event.Validate(); err != nil {
			return nil, err
		}
		if len(result) < required {
			result = append(result, event.Clone())
		}
	}
	if len(result) < required {
		return nil, fmt.Errorf("archive contains %d events, need %d", len(result), required)
	}
	return result, nil
}


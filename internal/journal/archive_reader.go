package journal

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"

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
	decoder := json.NewDecoder(reader)
	result := make([]model.Event, 0, required)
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
	if err := reader.Close(); err != nil {
		return nil, err
	}
	if len(result) < required {
		return nil, fmt.Errorf("archive contains %d events, need %d", len(result), required)
	}
	return result, nil
}


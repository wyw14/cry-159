package journal

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"oilseed/internal/model"
)

func (s *Store) AppendQualitySample(sample model.QualitySample) error {
	if err := sample.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	directory := filepath.Join(s.root, "quality", sample.CampaignID)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return fmt.Errorf("create quality sample directory: %w", err)
	}
	file, err := os.OpenFile(filepath.Join(directory, "samples.jsonl"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open quality sample log: %w", err)
	}
	encoder := json.NewEncoder(file)
	if err := encoder.Encode(sample.Clone()); err != nil {
		file.Close()
		return fmt.Errorf("encode quality sample: %w", err)
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return fmt.Errorf("sync quality sample log: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close quality sample log: %w", err)
	}
	return nil
}

func (r *Recorder) RecordQualitySample(sample model.QualitySample) (model.Event, error) {
	if err := r.store.AppendQualitySample(sample); err != nil {
		return model.Event{}, err
	}
	return r.Record(sample.CampaignID, "quality-sample", map[string]string{
		"sequence": fmt.Sprintf("%d", sample.Sequence),
		"acid_milli": fmt.Sprintf("%d", sample.AcidMilli),
		"moisture_ppm": fmt.Sprintf("%d", sample.MoisturePPM),
		"color_index": fmt.Sprintf("%d", sample.ColorIndex),
	})
}

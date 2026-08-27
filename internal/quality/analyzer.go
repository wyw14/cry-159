package quality

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"oilseed/internal/journal"
	"oilseed/internal/model"
)

type Analyzer struct {
	mu sync.RWMutex
	samples map[string][]model.QualitySample
	recorder *journal.Recorder
	now func() time.Time
}

func NewAnalyzer(recorder *journal.Recorder, now func() time.Time) (*Analyzer, error) {
	if recorder == nil || now == nil {
		return nil, errors.New("quality analyzer dependencies are required")
	}
	return &Analyzer{samples: map[string][]model.QualitySample{}, recorder: recorder, now: now}, nil
}

func ParseLine(line []byte) (int, int, int, error) {
	fields := strings.Split(strings.TrimSpace(string(line)), ",")
	if len(fields) != 3 {
		return 0, 0, 0, errors.New("quality line must contain acid, moisture and color")
	}
	values := make([]int, 3)
	for index, field := range fields {
		value, err := strconv.Atoi(strings.TrimSpace(field))
		if err != nil {
			return 0, 0, 0, fmt.Errorf("quality field %d: %w", index, err)
		}
		values[index] = value
	}
	return values[0], values[1], values[2], nil
}

func (a *Analyzer) Consume(campaignID string, payload []byte) ([]model.QualitySample, error) {
	lines, err := ReadAllLines(bytes.NewReader(payload), 4096)
	if err != nil {
		return nil, err
	}
	result := make([]model.QualitySample, 0, len(lines))
	for _, line := range lines {
		sample, err := a.Record(campaignID, line)
		if err != nil {
			return nil, err
		}
		result = append(result, sample)
	}
	return result, nil
}

func (a *Analyzer) Record(campaignID string, line []byte) (model.QualitySample, error) {
	acid, moisture, color, err := ParseLine(line)
	if err != nil {
		return model.QualitySample{}, err
	}
	a.mu.Lock()
	sequence := uint64(len(a.samples[campaignID]) + 1)
	sample, err := model.NewQualitySample(campaignID, sequence, acid, moisture, color, line, a.now())
	if err != nil {
		a.mu.Unlock()
		return model.QualitySample{}, err
	}
	a.samples[campaignID] = append(a.samples[campaignID], sample.Clone())
	a.mu.Unlock()
	_, err = a.recorder.RecordQualitySample(sample)
	if err != nil {
		return model.QualitySample{}, err
	}
	return sample.Clone(), nil
}

func (a *Analyzer) Samples(campaignID string) []model.QualitySample {
	a.mu.RLock()
	defer a.mu.RUnlock()
	values := a.samples[campaignID]
	result := make([]model.QualitySample, len(values))
	for index, sample := range values {
		result[index] = sample.Clone()
	}
	return result
}

func (a *Analyzer) Latest(campaignID string) (model.QualitySample, bool) {
	values := a.Samples(campaignID)
	if len(values) == 0 {
		return model.QualitySample{}, false
	}
	return values[len(values)-1], true
}

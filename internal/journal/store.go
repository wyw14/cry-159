package journal

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"oilseed/internal/model"
)

type Store struct {
	root string
	mu sync.Mutex
}

func NewStore(root string) (*Store, error) {
	if root == "" {
		return nil, errors.New("journal root is required")
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, fmt.Errorf("create journal root: %w", err)
	}
	return &Store{root: root}, nil
}

func (s *Store) Root() string {
	return s.root
}

func (s *Store) AppendEvent(event model.Event) error {
	if err := event.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	path := filepath.Join(s.root, "events.jsonl")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open event log: %w", err)
	}
	encoder := json.NewEncoder(file)
	if err := encoder.Encode(event); err != nil {
		file.Close()
		return fmt.Errorf("encode event: %w", err)
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return fmt.Errorf("sync event log: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close event log: %w", err)
	}
	return nil
}

func (s *Store) Events() ([]model.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	path := filepath.Join(s.root, "events.jsonl")
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return []model.Event{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open event log: %w", err)
	}
	defer file.Close()
	result := []model.Event{}
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for scanner.Scan() {
		var event model.Event
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return nil, fmt.Errorf("decode event %d: %w", len(result)+1, err)
		}
		if err := event.Validate(); err != nil {
			return nil, fmt.Errorf("validate event %d: %w", len(result)+1, err)
		}
		result = append(result, event.Clone())
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan event log: %w", err)
	}
	return result, nil
}

func (s *Store) SaveCampaign(campaign model.Campaign) error {
	if err := campaign.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	directory := filepath.Join(s.root, "campaigns")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return fmt.Errorf("create campaign directory: %w", err)
	}
	payload, err := json.MarshalIndent(campaign, "", "  ")
	if err != nil {
		return fmt.Errorf("encode campaign: %w", err)
	}
	finalPath := filepath.Join(directory, campaign.ID+".json")
	temporary, err := os.CreateTemp(directory, campaign.ID+"-*.tmp")
	if err != nil {
		return fmt.Errorf("create campaign temporary file: %w", err)
	}
	temporaryPath := temporary.Name()
	remove := true
	defer func() {
		if remove {
			os.Remove(temporaryPath)
		}
	}()
	if _, err := temporary.Write(payload); err != nil {
		temporary.Close()
		return fmt.Errorf("write campaign: %w", err)
	}
	if _, err := temporary.Write([]byte("\n")); err != nil {
		temporary.Close()
		return fmt.Errorf("finish campaign: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return fmt.Errorf("sync campaign: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close campaign: %w", err)
	}
	if err := os.Rename(temporaryPath, finalPath); err != nil {
		return fmt.Errorf("commit campaign: %w", err)
	}
	remove = false
	return nil
}

func (s *Store) LoadCampaign(id string) (model.Campaign, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	payload, err := os.ReadFile(filepath.Join(s.root, "campaigns", id+".json"))
	if err != nil {
		return model.Campaign{}, fmt.Errorf("read campaign: %w", err)
	}
	var campaign model.Campaign
	if err := json.Unmarshal(payload, &campaign); err != nil {
		return model.Campaign{}, fmt.Errorf("decode campaign: %w", err)
	}
	if err := campaign.Validate(); err != nil {
		return model.Campaign{}, err
	}
	return campaign, nil
}

package journal_test

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"oilseed/internal/journal"
	"oilseed/internal/model"
)

func TestRecoveryRejectsArchiveWithCorruptGzipTail(t *testing.T) {
	campaignID := uuid.NewString()
	first, err := model.NewEvent(campaignID, "campaign-created", 1, map[string]string{"value": "one"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	second, err := model.NewEvent(campaignID, "solvent-recovered", 2, map[string]string{"liters": "40"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	var buffer bytes.Buffer
	writer := gzip.NewWriter(&buffer)
	encoder := json.NewEncoder(writer)
	if err := encoder.Encode(first); err != nil {
		t.Fatal(err)
	}
	if err := encoder.Encode(second); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	archive := buffer.Bytes()
	archive[len(archive)-5] ^= 0xff
	if _, err := journal.RecoverPrefix(archive, 1); err == nil {
		t.Fatal("corrupt gzip tail was accepted")
	}
}

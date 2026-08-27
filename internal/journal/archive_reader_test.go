package journal

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"oilseed/internal/model"
)

const regressionCampaignID = "11111111-1111-1111-1111-111111111111"

func makeRecoveryEvents(n int) []model.Event {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	events := make([]model.Event, 0, n)
	for i := 0; i < n; i++ {
		ev, err := model.NewEvent(
			regressionCampaignID,
			"solvent-recovered",
			uint64(i+1),
			map[string]string{"liters": "10"},
			now.Add(time.Duration(i)*time.Second),
		)
		if err != nil {
			panic(err)
		}
		events = append(events, ev)
	}
	return events
}

func buildRecoveryArchive(events []model.Event) []byte {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	enc := json.NewEncoder(gz)
	for _, ev := range events {
		if err := enc.Encode(ev); err != nil {
			panic(err)
		}
	}
	if err := gz.Close(); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// corruptRecoveryArchiveCRC flips a bit in the gzip trailer CRC32 so that a
// fully-consumed reader reports gzip.ErrChecksum.
func corruptRecoveryArchiveCRC(data []byte) []byte {
	if len(data) < 8 {
		panic("archive too small")
	}
	out := append([]byte(nil), data...)
	out[len(out)-8] ^= 0x01
	return out
}

// TestRecoverPrefixRejectsCorruptArchive guards against a regression where a
// gzip archive that failed its checksum was silently accepted because only the
// requested prefix was read and the trailer was never inspected. The last event
// in this archive is a solvent-recovery event; accepting a corrupt archive
// would drop that trailing evidence during a campaign rebuild.
func TestRecoverPrefixRejectsCorruptArchive(t *testing.T) {
	events := makeRecoveryEvents(4)
	archive := buildRecoveryArchive(events)
	corrupt := corruptRecoveryArchiveCRC(archive)

	if _, err := RecoverPrefix(corrupt, 2); err == nil {
		t.Fatalf("RecoverPrefix accepted an archive with a bad gzip checksum; " +
			"a corrupt production trajectory must be rejected even when only a " +
			"prefix is requested")
	} else if !errors.Is(err, gzip.ErrChecksum) {
		t.Fatalf("expected a gzip.ErrChecksum, got %v", err)
	}
}

// TestRecoverPrefixAcceptsIntactPrefix confirms the happy path: an intact
// archive with more events than requested still yields the prefix.
func TestRecoverPrefixAcceptsIntactPrefix(t *testing.T) {
	events := makeRecoveryEvents(4)
	archive := buildRecoveryArchive(events)

	got, err := RecoverPrefix(archive, 2)
	if err != nil {
		t.Fatalf("expected no error for intact archive, got %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 events, got %d", len(got))
	}
}

// TestRecoverPrefixRejectsTruncatedArchive ensures a stream that ends before
// the gzip trailer (so the checksum cannot be verified) is rejected rather
// than partially accepted.
func TestRecoverPrefixRejectsTruncatedArchive(t *testing.T) {
	events := makeRecoveryEvents(4)
	full := buildRecoveryArchive(events)
	// Drop the final gzip member bytes so the trailer is missing.
	truncated := full[:len(full)-12]

	if _, err := RecoverPrefix(truncated, 2); err == nil {
		t.Fatalf("RecoverPrefix accepted a truncated archive missing its gzip trailer")
	}
}

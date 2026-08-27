package quality_test

import (
	"bytes"
	"testing"

	"oilseed/internal/quality"
)

func TestQualityLinesRemainStableAfterReaderAdvances(t *testing.T) {
	payload := []byte("100,1,1\n200,2,2\n300,3,3\n400,4,4\n")
	lines, err := quality.ReadAllLines(bytes.NewReader(payload), 16)
	if err != nil {
		t.Fatal(err)
	}
	expected := []string{"100,1,1\n", "200,2,2\n", "300,3,3\n", "400,4,4\n"}
	if len(lines) != len(expected) {
		t.Fatalf("read %d quality lines", len(lines))
	}
	for index, want := range expected {
		if string(lines[index]) != want {
			t.Fatalf("line %d changed after reader advanced: %q", index, lines[index])
		}
	}
}

package service

import (
	"bytes"
	"strings"
	"testing"
)

func TestWriteCSVLines_FlushesHeader(t *testing.T) {
	var buf bytes.Buffer
	err := WriteCSVLines(&buf, [][]string{{"ID", "Severity"}, {"c1", "high"}})
	if err != nil {
		t.Fatalf("WriteCSVLines: %v", err)
	}
	got := buf.String()
	if !strings.Contains(got, "ID") || !strings.Contains(got, "high") {
		t.Fatalf("csv empty or incomplete: %q", got)
	}
}

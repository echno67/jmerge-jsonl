package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func decodeText(t *testing.T, text string) []Record {
	t.Helper()
	records, err := DecodeRecords(strings.NewReader(text))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	return records
}

func TestDecodeRecordsSkipsBlankLines(t *testing.T) {
	records := decodeText(t, "\n{\"id\":\"run-1\",\"updated_at\":1}\n\n{\"id\":\"run-2\",\"updated_at\":2}\n")
	if len(records) != 2 {
		t.Fatalf("got %d records, want 2", len(records))
	}
}

func TestDecodeRecordsReportsLine(t *testing.T) {
	_, err := DecodeRecords(strings.NewReader("{\"id\":\"a\"}\nnot json\n"))
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("got %v, want line 2 error", err)
	}
}

func TestMergeKeepsNewestRecord(t *testing.T) {
	first := decodeText(t, "{\"id\":\"run-1\",\"updated_at\":10,\"score\":0.5}\n{\"id\":\"run-2\",\"updated_at\":5,\"score\":0.7}\n")
	second := decodeText(t, "{\"id\":\"run-1\",\"updated_at\":12,\"score\":0.9}\n")
	merged, err := MergeRecords([][]Record{first, second}, "id", "updated_at")
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if len(merged) != 2 {
		t.Fatalf("got %d records, want 2", len(merged))
	}
	if got := merged[0]["id"]; got != "run-1" {
		t.Fatalf("first key = %v, want run-1", got)
	}
	if got := merged[0]["score"]; got != json.Number("0.9") {
		t.Fatalf("score = %v, want 0.9", got)
	}
}

func TestMergeTieKeepsFirstSeen(t *testing.T) {
	first := decodeText(t, "{\"id\":\"run-1\",\"updated_at\":7,\"source\":\"a\"}\n")
	second := decodeText(t, "{\"id\":\"run-1\",\"updated_at\":7,\"source\":\"b\"}\n")
	merged, err := MergeRecords([][]Record{first, second}, "id", "updated_at")
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if len(merged) != 1 {
		t.Fatalf("got %d records, want 1", len(merged))
	}
	if got := merged[0]["source"]; got != "a" {
		t.Fatalf("source = %v, want a", got)
	}
}

func TestMergeMissingKeyFails(t *testing.T) {
	shard := decodeText(t, "{\"updated_at\":1}\n")
	if _, err := MergeRecords([][]Record{shard}, "id", "updated_at"); err == nil {
		t.Fatal("want error for missing key field")
	}
}

func TestRunMergesFiles(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "a.jsonl")
	second := filepath.Join(dir, "b.jsonl")
	if err := os.WriteFile(first, []byte("{\"id\":\"run-1\",\"updated_at\":1}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(second, []byte("{\"id\":\"run-1\",\"updated_at\":9}\n{\"id\":\"run-0\",\"updated_at\":3}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr strings.Builder
	code := run([]string{first, second}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2: %q", len(lines), stdout.String())
	}
	if !strings.HasPrefix(lines[0], "{\"id\":\"run-0\"") {
		t.Fatalf("first line = %q, want run-0", lines[0])
	}
}

func TestRunWithoutFilesShowsUsage(t *testing.T) {
	var stdout, stderr strings.Builder
	if code := run(nil, strings.NewReader(""), &stdout, &stderr); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "usage: jmerge") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

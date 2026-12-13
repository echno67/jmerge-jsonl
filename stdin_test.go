package main

import (
	"strings"
	"testing"
)

func TestRunReadsStdinShard(t *testing.T) {
	input := strings.NewReader("{\"id\":\"run-1\",\"updated_at\":2}\n")
	var stdout, stderr strings.Builder
	code := run([]string{"-"}, input, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "\"id\":\"run-1\"") {
		t.Fatalf("stdout = %q, want run-1 record", stdout.String())
	}
}

func TestRunRejectsEmptyStdin(t *testing.T) {
	var stdout, stderr strings.Builder
	code := run([]string{"-"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	if strings.TrimSpace(stdout.String()) != "" {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
}

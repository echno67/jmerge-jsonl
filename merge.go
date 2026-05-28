package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// Record is one decoded JSONL object.
type Record map[string]any

// DecodeRecords reads newline-delimited JSON objects from r.
// Blank lines are skipped and line numbers are reported on failure.
func DecodeRecords(r io.Reader) ([]Record, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	records := make([]Record, 0, 64)
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}
		decoder := json.NewDecoder(strings.NewReader(text))
		decoder.UseNumber()
		var record Record
		if err := decoder.Decode(&record); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		records = append(records, record)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return records, nil
}

// KeyOf returns the merge key for a record as a string.
func KeyOf(record Record, field string) (string, error) {
	raw, ok := record[field]
	if !ok {
		return "", fmt.Errorf("record is missing key field %q", field)
	}
	switch value := raw.(type) {
	case string:
		if value == "" {
			return "", fmt.Errorf("key field %q is empty", field)
		}
		return value, nil
	case json.Number:
		return value.String(), nil
	default:
		return "", fmt.Errorf("key field %q has unsupported type %T", field, raw)
	}
}

// VersionOf reads the numeric version field, treating anything unparsable as 0.
func VersionOf(record Record, field string) int64 {
	raw, ok := record[field]
	if !ok {
		return 0
	}
	switch value := raw.(type) {
	case json.Number:
		number, err := value.Int64()
		if err != nil {
			return 0
		}
		return number
	case float64:
		return int64(value)
	case string:
		number, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return 0
		}
		return number
	default:
		return 0
	}
}

// MergeRecords keeps the newest record for every key across all shards.
// Ties keep the record seen first, and output is sorted by key.
func MergeRecords(shards [][]Record, keyField, versionField string) ([]Record, error) {
	best := make(map[string]Record)
	versions := make(map[string]int64)
	for _, shard := range shards {
		for _, record := range shard {
			key, err := KeyOf(record, keyField)
			if err != nil {
				return nil, err
			}
			version := VersionOf(record, versionField)
			if current, seen := versions[key]; seen && version <= current {
				continue
			}
			best[key] = record
			versions[key] = version
		}
	}
	keys := make([]string, 0, len(best))
	for key := range best {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	merged := make([]Record, 0, len(keys))
	for _, key := range keys {
		merged = append(merged, best[key])
	}
	return merged, nil
}

// WriteRecords encodes records as JSONL to w.
func WriteRecords(w io.Writer, records []Record) error {
	buffered := bufio.NewWriter(w)
	encoder := json.NewEncoder(buffered)
	for _, record := range records {
		if err := encoder.Encode(record); err != nil {
			return err
		}
	}
	return buffered.Flush()
}

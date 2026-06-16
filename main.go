package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("jmerge", flag.ContinueOnError)
	flags.SetOutput(stderr)
	keyField := flags.String("key", "id", "record field used as the merge key")
	versionField := flags.String("version", "updated_at", "numeric field that decides the newest record")
	stats := flags.Bool("stats", false, "print merge counts to stderr")
	flags.Usage = func() {
		fmt.Fprintf(stderr, "usage: jmerge [flags] <file.jsonl>...\n\n")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	paths := flags.Args()
	if len(paths) == 0 {
		flags.Usage()
		return 2
	}
	shards := make([][]Record, 0, len(paths))
	total := 0
	for _, path := range paths {
		var reader io.Reader
		if path == "-" {
			reader = stdin
		} else {
			file, err := os.Open(path)
			if err != nil {
				fmt.Fprintf(stderr, "jmerge: %v\n", err)
				return 1
			}
			defer file.Close()
			reader = file
		}
		records, err := DecodeRecords(reader)
		if err != nil {
			fmt.Fprintf(stderr, "jmerge: %s: %v\n", path, err)
			return 1
		}
		total += len(records)
		shards = append(shards, records)
	}
	merged, err := MergeRecords(shards, *keyField, *versionField)
	if err != nil {
		fmt.Fprintf(stderr, "jmerge: %v\n", err)
		return 1
	}
	if err := WriteRecords(stdout, merged); err != nil {
		fmt.Fprintf(stderr, "jmerge: %v\n", err)
		return 1
	}
	if *stats {
		fmt.Fprintf(stderr, "jmerge: read %d records from %d files, kept %d\n", total, len(paths), len(merged))
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

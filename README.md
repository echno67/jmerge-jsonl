# jmerge-jsonl

Merges JSONL shards from parallel eval runs into one stream with a single newest
record per key.

## The problem

Retried or split eval jobs write the same run id into more than one shard.
Concatenating the files leaves duplicates and the winner depends on file order.
This tool keeps the newest copy of each key and writes the result sorted by key.

## Behavior

- reads one or more `.jsonl` files, or `-` for stdin
- `--key` sets the merge key (default `id`)
- `--version` sets the numeric field that decides the newest record (default `updated_at`)
- a missing or unparsable version counts as `0`
- on a key and version tie the first record seen is kept
- records without the key field stop the run with exit code 1
- blank lines are skipped
- `--stats` prints read and kept counts to stderr
- output is sorted by key so reruns produce identical files

## Usage

```sh
go run . --key id --stats parts/*.jsonl > merged.jsonl
```

```text
jmerge: read 120 records from 3 files, kept 84
```

Exit codes: `0` success, `1` read or merge error, `2` usage error.

## Caveats

- versions must be integers written as numbers or numeric strings
- every shard is held in memory, so split very large files first
- keys are matched as exact strings

## Tests

```sh
go test ./...
```

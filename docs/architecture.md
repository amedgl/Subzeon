# Architecture

Subzeon is a single Linux executable. WSL 2 runs the same Linux build.
The command reads local data and requires no running services.

```text
cmd/subzeon
    └── internal/cli
            ├── internal/records   JSONL reader and address checks
            ├── internal/report    table, JSONL, JSON and CSV output
            └── optional JSONL file
```

The Linux entry point reports command failures through Go's structured
logger. Cobra parses arguments. The CLI merges explicit flags with YAML
options, opens files and routes progress to stderr.

The records package reads one line at a time. It uses Go's net/netip
parser and checks the address family before computing remaining seconds.
It compares age to TTL before subtracting to avoid unsigned underflow.
A callback passes results to the selected writer and optional archive.

The terminal report retains three counts and up to ten examples in RAM.
Lip Gloss styles the bars on interactive terminals. Machine outputs stream
without retaining a full batch. The JSON array and CSV buffer are finalized
after a successful read. The optional JSONL archive uses exclusive file
creation and writes one result at a time.

## Development

Run from the repository root in Linux or WSL 2 with Go 1.23 or later.

```sh
go mod download
gofmt -w cmd examples internal
make vet test demo
go test -coverpkg=./internal/... -coverprofile=coverage.out ./internal/...
go tool cover -func=coverage.out
```

GitHub Actions runs formatting checks, module verification, vet, tests and
the demo on Linux. The sample data lives in `examples/records.jsonl`.
Tests use local fixtures and temporary files.

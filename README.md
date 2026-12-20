# Subzeon

Subzeon is an open-source Linux CLI for checking cached DNS address records.
It reads local JSONL data, checks A and AAAA address types, and calculates the
remaining cache lifetime. All checks run offline.

## Quick start

With Subzeon on your Linux or WSL 2 PATH, run this from any directory.

```sh
subzeon demo
```

To build and run from the repository with Go 1.23+ and GNU Make, use
`make demo`. The first build downloads Go dependencies. To install the
binary for your user, add `~/.local/bin` to your PATH and run

```sh
install -Dm755 bin/subzeon ~/.local/bin/subzeon
```

The demo uses [three embedded records](examples/records.jsonl)
with an age of 90 seconds. The first record has 210 seconds left. The second
has expired. The third contains an IPv6 address in an A record.

```text
SUBZEON  /  Cached DNS records     3 total

valid     #######-------------  1
expired   #######-------------  1
invalid   #######-------------  1

LINE  NAME                  TYPE   STATUS   REMAINING / ISSUE
1     api.lab.test          A      valid    210s
2     api.lab.test          AAAA   expired  0s
3     demo.lab.test         A      invalid  A requires IPv4
```

With Go alone, run `go run ./cmd/subzeon demo`.

## Save and export results

```sh
mkdir -p results
./bin/subzeon check examples/records.jsonl --age 90 --save results/check.jsonl
./bin/subzeon check --age 90 -f csv < examples/records.jsonl > results/check.csv
./bin/subzeon check --config configs/example.yaml -f json examples/records.jsonl
```

`--save` creates a new JSONL file and refuses to overwrite an existing path.
Shell redirection with `>` replaces existing files.

See the [CLI reference](docs/usage.md) for input fields, output formats and
exit behavior. The [architecture notes](docs/architecture.md) cover package
boundaries and development checks.

## License

[MIT](LICENSE)

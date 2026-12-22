# Subzeon

Subzeon is a lightweight Go CLI for Linux and WSL 2 with zero third-party dependencies. It automates subdomain discovery, resolves hostnames concurrently, and compares the results against a saved JSON Lines (JSONL) inventory.

Subzeon is designed for ethical hackers, bug bounty hunters, and security researchers to discover and monitor subdomains within authorized scopes. It supports responsible security testing and domain asset inventory management.

## Key features

- **Certificate Transparency discovery** — Subzeon queries `crt.sh`, splits multiline certificate entries, strips leading `*.` wildcards, and deduplicates lowercase hostnames.
- **Concurrent DNS resolution** — A bounded worker pool looks up IPv4 and IPv6 addresses and canonical names (CNAMEs). Only hosts with at least one IP address appear in the results.
- **JSONL export** — Each displayed host becomes one JSON object on its own line, in discovery order.
- **Baseline comparison** — Subzeon excludes hosts already in the baseline. Matching ignores case, surrounding whitespace, and a trailing DNS dot. A change to a known host's IP addresses or CNAME alone does not make it new.

## Installation and build

Use **Go 1.21 or later**, as specified in [go.mod](go.mod). From the project root in a Linux or WSL 2 shell, build the executable and check its help output.

```sh
go build -o subzeon .
./subzeon -h
```

Subzeon uses only the Go standard library. Scans require HTTPS access to `crt.sh` and a working DNS resolver.

## CLI flags

| Flag | Type | Description | Default |
| --- | --- | --- | --- |
| `-d` | string | domain to inventory (required) | `""` |
| `-b` | string | baseline JSONL file of hosts to exclude | `""` (no baseline) |
| `-o` | string | write displayed results to this JSONL file | `""` (terminal only) |
| `-c` | int | maximum number of hosts to resolve concurrently | `50` |
| `-t` | int | DNS timeout per host in milliseconds | `3000` |
| `-rl` | int | maximum hostname resolutions started per second | `10` |
| `-http-rl` | int | maximum HTTP requests started per second | `1` |

All four numeric flags require positive integers. Each host's IP and CNAME lookups share the timeout set by `-t`. The `crt.sh` request has a separate 15-second timeout.

Each run uses independent DNS and HTTP limits. The first operation starts immediately, and idle time does not accumulate extra permits. The DNS limit applies across all workers. At the default rate, hosts start at least 100 ms apart. Waiting for a permit does not count against `-t`. One host can generate several DNS queries.

The HTTP limit includes redirects. A typical run sends just one request to `crt.sh`, so `-http-rl` usually adds no delay.

The built-in `-h` and `-help` options print usage under the flag set name `dns-inventory`.

## Usage examples

Replace `example.com` with a domain you are authorized to inventory. The `-d` flag sets the `crt.sh` query. Because the query alone cannot guarantee scope, Subzeon also checks each returned name locally. Only the requested domain and its subdomains are passed to DNS resolution.

### Run a basic scan

```sh
./subzeon -d example.com
```

### Save a baseline

```sh
./subzeon -d example.com -o baseline.jsonl
```

### Find new subdomains

On a later run, compare resolved hosts with the saved baseline. The terminal and `new.jsonl` will contain only hosts absent from `baseline.jsonl`.

```sh
./subzeon -d example.com -b baseline.jsonl -o new.jsonl
```

**Keep the baseline and output paths separate.** The `-o` option replaces the destination file, even when the comparison returns zero hosts.

## Output format

In this illustrative comparison, three of four discovered hosts resolved. One was already in the baseline, leaving two rows.

```text
HOST              IP ADDRESSES              CNAME
api.example.com   192.0.2.10, 2001:db8::10  edge.example.net.
docs.example.com  198.51.100.20             -

example.com  |  4 discovered  |  3 resolved  |  1 excluded by baseline  |  2 shown
```

The first row produces the following line in `new.jsonl`. The field names match [`resolver.Result`](internal/resolver/dns.go).

```json
{"Host":"api.example.com","IPs":["192.0.2.10","2001:db8::10"],"CNAME":"edge.example.net."}
```

If the CNAME lookup fails, Subzeon keeps the resolved IPs, prints `-` in the table, and writes an empty string for `CNAME`.

## Project structure

```text
.
├── go.mod                     Go module and minimum Go version
├── main.go                    CLI flags, inventory workflow, and terminal table
├── main_test.go               CLI and summary tests
└── internal/
    ├── fetcher/
    │   └── http.go            crt.sh queries and hostname normalization
    ├── ratelimit/             Shared rate limiter implementation
    ├── resolver/
    │   └── dns.go             DNS worker pool and Result type
    └── store/
        ├── jsonl.go           JSONL storage and baseline filtering
        └── jsonl_test.go      Storage and comparison tests
```

## Responsible use

Subzeon is intended strictly for authorized security testing, scoped bug bounty programs, and internal domain asset inventory management. Only inventory domains you own or have explicit permission to assess, and stay within the approved scope.

For bug bounty programs, check the current scope, exclusions, and automation limits before each run. Subzeon filters names by domain, but individual subdomains may still be outside the approved scope. The tool sends the requested domain to `crt.sh` and queries DNS for matching names.

## Legal disclaimer

The MIT License grants permission to use the software. It does not grant permission to test third-party systems. You are responsible for obtaining authorization, following applicable laws and program rules, and protecting any inventory data you collect. Unauthorized use may have legal consequences.

Subzeon is provided as is, without warranty. See the [full license](LICENSE) for the warranty disclaimer and limitation of liability.

## License

Subzeon is distributed under the [MIT License](LICENSE). You may use, modify, and redistribute the software, including commercially. Include the copyright and permission notices in all copies or substantial portions of the software.

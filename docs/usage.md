# CLI reference

Run `subzeon demo` from any directory after installation. The executable
includes three sample records and uses an age of 90 seconds. Use `check`
for your own files or custom options.

```text
subzeon check [FILE] [flags]
```

Use a file path, `-` or standard input. Each nonblank line must contain one
JSON object. An input line must fit in the 1 MiB scanner buffer, including
its line terminator.

```json
{"name":"api.lab.test","type":"A","value":"192.0.2.10","ttl":300}
```

| Field | Rule |
| --- | --- |
| `name` | A nonblank string. Full DNS name syntax is outside the scope of this check. |
| `type` | Uppercase `A` or `AAAA` |
| `value` | An IPv4 literal for A or an IPv6 literal without a zone identifier for AAAA |
| `ttl` | Original lifetime in whole seconds from 0 to 4294967295 |

Extra keys are ignored. The same age applies to every record in a run.
Use separate runs for batches with different ages. No system clock or file
timestamp is used.

## Options

| CLI flag | YAML key | Default | Purpose |
| --- | --- | --- | --- |
| `--age` | `age` | `0` | Seconds elapsed since caching |
| `-f`, `--format` | `format` | `table` | Choose table, jsonl, json or csv |
| `--no-color` | `no_color` | `false` | Disable terminal colors |
| `--progress` | `progress` | `true` | Show file progress on interactive stderr |
| `--config` | | unset | Read one YAML document |
| `--save` | | unset | Also write each result to a new JSONL file |

Explicit flags override [YAML settings](../configs/example.yaml). Unknown
YAML keys cause an error. Use `--progress=false` to disable progress.
A nonempty `NO_COLOR` environment variable disables colors. Redirected
stdout and machine formats are always plain.

## Reading results

The table summarizes every record and previews the first ten. Long names
and types are shortened for display. Export formats include all results.

* `valid` means the record passed the field checks and has time remaining.
* `expired` means the fields passed but age reached or exceeded the TTL.
* `invalid` means the line failed parsing or a field check. This takes
  precedence over expiration.

JSONL emits one object per result. JSON emits a single array. CSV includes a
header and uses the same field order. Import untrusted CSV columns as text
in spreadsheet software.

```json
{"line":1,"name":"api.lab.test","type":"A","value":"192.0.2.10","ttl":300,"age":90,"remaining":210,"status":"valid"}
```

Line numbers start at one and include blank lines. Invalid records have
a `reason`. Invalid and expired records have zero remaining seconds.
Malformed JSON or a field type error produces an invalid row with empty
record fields and a null TTL.

## Exit behavior

A completed report exits with code 0 even when records are invalid or
expired. Check the individual status fields when automating validation.
Command, configuration and I/O failures exit with code 1. Oversized lines
stop processing. A failed or interrupted run may leave partial output.
Use a fresh path for each saved run.

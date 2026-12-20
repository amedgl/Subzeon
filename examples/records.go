// Package examples bundles the sample input with the CLI.
package examples

import _ "embed"

//go:embed records.jsonl
var Records string

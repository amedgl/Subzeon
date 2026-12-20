// Package report renders a stream of results. Only the terminal preview is kept in memory.
package report

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/amedgl/Subzeon/internal/records"
	"github.com/charmbracelet/lipgloss"
)

type Writer struct {
	out     io.Writer
	format  string
	color   bool
	csv     *csv.Writer
	encoder *json.Encoder
	preview []records.Result
	counts  map[records.Status]int
	total   int
}

func New(out io.Writer, format string, color bool) (*Writer, error) {
	w := &Writer{out: out, format: format, color: color, counts: make(map[records.Status]int)}
	switch format {
	case "table":
	case "jsonl", "json":
		w.encoder = json.NewEncoder(out)
	case "csv":
		w.csv = csv.NewWriter(out)
		if err := w.csv.Write([]string{"line", "name", "type", "value", "ttl", "age", "remaining", "status", "reason"}); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unknown format %q (use table, jsonl, json or csv)", format)
	}
	return w, nil
}

func seconds(n uint32) string { return strconv.FormatUint(uint64(n), 10) }

func (w *Writer) Write(r records.Result) error {
	w.total++
	switch w.format {
	case "table":
		w.counts[r.Status]++
		if len(w.preview) < 10 {
			w.preview = append(w.preview, r)
		}
		return nil
	case "csv":
		ttl := ""
		if r.TTL != nil {
			ttl = seconds(*r.TTL)
		}
		return w.csv.Write([]string{strconv.Itoa(r.Line), r.Name, r.Type, r.Value, ttl, seconds(r.Age), seconds(r.Remaining), string(r.Status), r.Reason})
	case "json":
		separator := ","
		if w.total == 1 {
			separator = "["
		}
		if _, err := io.WriteString(w.out, separator); err != nil {
			return err
		}
	}
	return w.encoder.Encode(r)
}

func (w *Writer) Finish() error {
	switch w.format {
	case "table":
		_, err := io.WriteString(w.out, w.table())
		return err
	case "csv":
		w.csv.Flush()
		return w.csv.Error()
	case "json":
		if w.total == 0 {
			_, err := io.WriteString(w.out, "[]\n")
			return err
		}
		_, err := io.WriteString(w.out, "]\n")
		return err
	}
	return nil
}

// Escape untrusted terminal text before aligning the preview columns.
func cell(s string, width int) string {
	s = strconv.QuoteToASCII(s)
	s = s[1 : len(s)-1]
	if len(s) > width {
		return s[:width-3] + "..."
	}
	return s
}

func bar(n, total int) string {
	filled := 0
	if total > 0 {
		filled = int(20*float64(n)/float64(total) + 0.5)
	}
	return strings.Repeat("#", filled) + strings.Repeat("-", 20-filled)
}

func (w *Writer) table() string {
	var b strings.Builder
	fmt.Fprintf(&b, "SUBZEON  /  Cached DNS records     %d total\n\n", w.total)
	colors := map[records.Status]lipgloss.Color{records.Valid: "42", records.Expired: "214", records.Invalid: "203"}
	for _, status := range []records.Status{records.Valid, records.Expired, records.Invalid} {
		n := w.counts[status]
		graph := bar(n, w.total)
		if w.color {
			graph = lipgloss.NewStyle().Foreground(colors[status]).Render(graph)
		}
		fmt.Fprintf(&b, "%-8s  %s  %d\n", status, graph, n)
	}
	if w.total == 0 {
		return b.String()
	}
	fmt.Fprintln(&b, "\nLINE  NAME                  TYPE   STATUS   REMAINING / ISSUE")
	for _, r := range w.preview {
		detail := r.Reason
		if detail == "" {
			detail = seconds(r.Remaining) + "s"
		}
		fmt.Fprintf(&b, "%-5d %-21s %-6s %-8s %s\n", r.Line, cell(r.Name, 21), cell(r.Type, 6), r.Status, detail)
	}
	if w.total > len(w.preview) {
		fmt.Fprintln(&b, "Showing the first 10 records. Use --format jsonl for all results.")
	}
	return b.String()
}

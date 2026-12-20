package cli

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/amedgl/Subzeon/internal/records"
)

const sample = `{"name":"lab.test","type":"A","value":"192.0.2.1","ttl":60}` + "\n"

func execute(input string, args ...string) (string, error) {
	cmd := Command()
	cmd.SetArgs(append([]string{"check"}, args...))
	cmd.SetIn(strings.NewReader(input))
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	err := cmd.Execute()
	return buf.String(), err
}

func TestDemo(t *testing.T) {
	want, err := execute("", "../../examples/records.jsonl", "--age", "90")
	if err != nil {
		t.Fatal(err)
	}
	cmd := Command()
	cmd.SetArgs([]string{"demo"})
	var out bytes.Buffer
	cmd.SetOut(&out)
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if out.String() != want {
		t.Fatalf("demo output differs from check: %s", out.String())
	}
}

func TestConfigAndArchive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "results.jsonl")
	out, err := execute("", "../../examples/records.jsonl", "--config", "../../configs/example.yaml", "--format", "json", "--save", path)
	if err != nil {
		t.Fatal(err)
	}
	var rows []records.Result
	if json.Unmarshal([]byte(out), &rows) != nil || len(rows) != 3 || rows[0].Remaining != 210 || rows[1].Status != records.Expired || rows[2].Status != records.Invalid {
		t.Fatal(out)
	}
	if _, err = execute(sample, "--save", path); !os.IsExist(err) {
		t.Fatalf("expected overwrite protection, got %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want, err := execute("", "../../examples/records.jsonl", "--age", "90", "-f", "jsonl")
	if err != nil || string(data) != want || strings.Count(want, "\n") != 3 {
		t.Fatal(err, string(data))
	}
}

func TestCSV(t *testing.T) {
	out, err := execute("\nbroken\r\n"+sample, "-", "-f", "csv", "--age", "10")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(out)).ReadAll()
	if err != nil || len(rows) != 3 || rows[1][0] != "2" || rows[1][7] != "invalid" || rows[2][6] != "50" {
		t.Fatal(err, out)
	}
}

func TestTable(t *testing.T) {
	out, err := execute(strings.Repeat(strings.Replace(sample, "lab", `\u001b[31m`, 1), 12), "--no-color")
	if err != nil || strings.Contains(out, "\x1b") || !strings.Contains(out, "12 total") || strings.Count(out, "60s") != 10 {
		t.Fatal(err, out)
	}
}

func TestEmpty(t *testing.T) {
	out, err := execute("", "-f", "json")
	if err != nil || out != "[]\n" {
		t.Fatal(err, out)
	}
}

func TestBadOptions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.yml")
	if err := os.WriteFile(path, []byte("unknown: true"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"--config", path}, {"--age", "-1"}, {"--format", "html"}, {"missing.jsonl"}, {"a", "b"}} {
		if _, err := execute("", args...); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
}

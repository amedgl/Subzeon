package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/amedgl/Subzeon/examples"
	"github.com/amedgl/Subzeon/internal/records"
	"github.com/amedgl/Subzeon/internal/report"
	"github.com/spf13/cobra"
	"golang.org/x/term"
	"gopkg.in/yaml.v3"
)

type options struct {
	Age      uint32 `yaml:"age"`
	Format   string `yaml:"format"`
	NoColor  bool   `yaml:"no_color"`
	Progress bool   `yaml:"progress"`
}

func Command() *cobra.Command {
	root := &cobra.Command{
		Use: "subzeon", Short: "Check cached DNS records offline",
		SilenceUsage: true, SilenceErrors: true,
	}
	root.CompletionOptions.DisableDefaultCmd = true
	var flags options
	var configPath, save string
	check := &cobra.Command{
		Use: "check [FILE]", Short: "Validate A and AAAA records from JSONL (default: stdin)",
		Args:    cobra.MaximumNArgs(1),
		Example: "  subzeon check examples/records.jsonl --age 90\n  subzeon check --format jsonl < records.jsonl",
		RunE: func(cmd *cobra.Command, args []string) error {
			opts := flags
			if configPath != "" {
				f, err := os.Open(configPath)
				if err != nil {
					return err
				}
				defer f.Close()
				dec := yaml.NewDecoder(f)
				dec.KnownFields(true)
				if err := dec.Decode(&opts); err != nil {
					return fmt.Errorf("config: %w", err)
				}
				if dec.Decode(new(any)) != io.EOF {
					return fmt.Errorf("expected one YAML document")
				}
				if cmd.Flags().Changed("age") {
					opts.Age = flags.Age
				}
				if cmd.Flags().Changed("format") {
					opts.Format = flags.Format
				}
				if cmd.Flags().Changed("no-color") {
					opts.NoColor = flags.NoColor
				}
				if cmd.Flags().Changed("progress") {
					opts.Progress = flags.Progress
				}
			}
			return run(cmd, args, opts, save)
		},
	}
	f := check.Flags()
	f.StringVar(&configPath, "config", "", "read options from a YAML file")
	f.Uint32Var(&flags.Age, "age", 0, "record age in seconds")
	f.StringVarP(&flags.Format, "format", "f", "table", "table, jsonl, json or csv")
	f.BoolVar(&flags.NoColor, "no-color", false, "disable terminal colors")
	f.BoolVar(&flags.Progress, "progress", true, "show progress on interactive stderr for files")
	f.StringVar(&save, "save", "", "also write results to a new JSONL file")
	demo := &cobra.Command{
		Use:   "demo",
		Short: "Show the built-in example report at 90 seconds",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SetIn(strings.NewReader(examples.Records))
			return run(cmd, args, options{Age: 90, Format: "table"}, "")
		},
	}
	root.AddCommand(check, demo)
	return root
}

func terminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

func run(cmd *cobra.Command, args []string, opts options, save string) (err error) {
	in, out, diagnostics := cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()
	var size int64
	if len(args) > 0 && args[0] != "-" {
		f, err := os.Open(args[0])
		if err != nil {
			return err
		}
		defer f.Close()
		in = f
		if info, e := f.Stat(); e == nil && info.Mode().IsRegular() {
			size = info.Size()
		}
	}
	color := !opts.NoColor && os.Getenv("NO_COLOR") == "" && terminal(out)
	writer, err := report.New(out, opts.Format, color)
	if err != nil {
		return err
	}
	var archive *json.Encoder
	if save != "" {
		f, e := os.OpenFile(save, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return e
		}
		defer func() {
			if e := f.Close(); err == nil {
				err = e
			}
		}()
		archive = json.NewEncoder(f)
	}
	progress := opts.Progress && size > 0 && terminal(diagnostics)
	last := -1
	err = records.Walk(in, opts.Age, func(r records.Result, offset int64) error {
		if progress {
			pct := min(100, int(100*float64(offset)/float64(size)))
			if pct != last {
				fmt.Fprintf(diagnostics, "\r[%s%s] %3d%%", strings.Repeat("#", pct/5), strings.Repeat("-", 20-pct/5), pct)
				last = pct
			}
		}
		if archive != nil {
			if e := archive.Encode(r); e != nil {
				return e
			}
		}
		return writer.Write(r)
	})
	if last >= 0 {
		fmt.Fprint(diagnostics, "\r                             \r")
	}
	if err != nil {
		return err
	}
	return writer.Finish()
}

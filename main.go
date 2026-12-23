package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"subzeon/internal/fetcher"
	"subzeon/internal/resolver"
	"subzeon/internal/store"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("dns-inventory", flag.ContinueOnError)
	flags.SetOutput(stderr)
	domain := flags.String("d", "", "domain to inventory (required)")
	baselinePath := flags.String("b", "", "baseline JSONL file of hosts to exclude")
	outputPath := flags.String("o", "", "write displayed results to this JSONL file")
	workers := flags.Int("c", 50, "maximum number of hosts to resolve concurrently")
	timeoutMs := flags.Int("t", 3000, "DNS timeout per host in milliseconds")
	dnsRate := flags.Int("rl", resolver.DefaultRate, "maximum hostname resolutions started per second")
	httpRate := flags.Int("http-rl", fetcher.DefaultHTTPRate, "maximum HTTP requests started per second")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	*domain = strings.TrimSpace(*domain)
	switch {
	case flags.NArg() > 0:
		fmt.Fprintf(stderr, "unexpected argument %q\n", flags.Arg(0))
		return 2
	case *domain == "":
		fmt.Fprintln(stderr, "a domain is required (-d)")
		flags.Usage()
		return 2
	case *dnsRate < 1 || *httpRate < 1:
		fmt.Fprintln(stderr, "-rl and -http-rl must be positive integers")
		return 2
	case *workers < 1 || *timeoutMs < 1:
		fmt.Fprintln(stderr, "-c and -t must be positive integers")
		return 2
	}

	var baseline []resolver.Result
	if *baselinePath != "" {
		var err error
		baseline, err = store.LoadJSONL(*baselinePath)
		if err != nil {
			fmt.Fprintln(stderr, "load baseline:", err)
			return 1
		}
	}

	hosts, err := fetcher.FetchHostnamesWithRate(*domain, *httpRate)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	results := resolver.ResolveBatchWithRate(hosts, *workers, *timeoutMs, *dnsRate)
	resolved := len(results)
	if *baselinePath != "" {
		results = store.FilterNewHosts(results, baseline)
	}
	if *outputPath != "" {
		if err := store.SaveJSONL(*outputPath, results); err != nil {
			fmt.Fprintln(stderr, "write output:", err)
			return 1
		}
	}

	if err := printSummary(stdout, *domain, len(hosts), resolved, results); err != nil {
		fmt.Fprintln(stderr, "print summary:", err)
		return 1
	}
	return 0
}

func printSummary(out io.Writer, domain string, discovered, resolved int, results []resolver.Result) error {
	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "HOST\tIP ADDRESSES\tCNAME")
	for _, result := range results {
		cname := result.CNAME
		if cname == "" {
			cname = "-"
		}
		fmt.Fprintf(table, "%s\t%s\t%s\n", result.Host, strings.Join(result.IPs, ", "), cname)
	}
	if err := table.Flush(); err != nil {
		return err
	}
	_, err := fmt.Fprintf(out, "\n%s  |  %d discovered  |  %d resolved  |  %d excluded by baseline  |  %d shown\n",
		domain, discovered, resolved, resolved-len(results), len(results))
	return err
}

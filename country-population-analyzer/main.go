package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"os"
	"strings"

	"github.com/shollaron/vntu-lab2-population-stats/analyzer"
)

const appVersion = "0.3.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printHelp(stdout)
		return 0
	}

	switch args[0] {
	case "help", "-h", "--help":
		printHelp(stdout)
		return 0
	case "version", "-v", "--version":
		fmt.Fprintf(stdout, "country-population-analyzer version %s\n", appVersion)
		return 0
	case "analyze":
		return runAnalyze(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command: %s\n\n", args[0])
		printHelp(stderr)
		return 2
	}
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var count int
	var subject string
	var seed int64
	var hasSeed bool

	fs.IntVar(&count, "count", 0, "number of population samples (5..100)")
	fs.StringVar(&subject, "subject", "", "country or region name")
	fs.Int64Var(&seed, "seed", 0, "optional random seed for reproducible generation")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	fs.Visit(func(f *flag.Flag) {
		if f.Name == "seed" {
			hasSeed = true
		}
	})

	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "unexpected positional arguments: %s\n", strings.Join(fs.Args(), " "))
		return 2
	}

	if strings.TrimSpace(subject) == "" {
		fmt.Fprintln(stderr, "error: --subject is required and must not be empty")
		return 1
	}

	if count < analyzer.MinCount || count > analyzer.MaxCount {
		fmt.Fprintf(stderr, "error: --count must be in range [%d..%d], got %d\n", analyzer.MinCount, analyzer.MaxCount, count)
		return 1
	}

	raw := generatePopulationSamples(count, seed, hasSeed)
	series, err := analyzer.NewPopulationSeries(subject, raw)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	report := series.Analyze()
	printReport(stdout, report)
	return 0
}

func generatePopulationSamples(count int, seed int64, hasSeed bool) []int {
	var rng *rand.Rand
	if hasSeed {
		rng = rand.New(rand.NewSource(seed))
	} else {
		rng = rand.New(rand.NewSource(rand.Int63()))
	}

	samples := make([]int, count)
	span := analyzer.MaxPopulation - analyzer.MinPopulation + 1
	for i := 0; i < count; i++ {
		samples[i] = analyzer.MinPopulation + rng.Intn(span)
	}
	return samples
}

func printReport(w io.Writer, r analyzer.AnalysisReport) {
	fmt.Fprintf(w, "Subject: %s\n", r.Subject)
	fmt.Fprintf(w, "Count: %d\n", r.Count)
	fmt.Fprintf(w, "Min: %d\n", r.Min)
	fmt.Fprintf(w, "Max: %d\n", r.Max)
	fmt.Fprintf(w, "Sum: %d\n", r.Sum)
	fmt.Fprintf(w, "Average: %.2f\n", r.Average)

	fmt.Fprintln(w, "Categories:")
	for _, c := range r.Categories {
		fmt.Fprintf(w, "  - %s: %d\n", c.Name, c.Count)
	}

	fmt.Fprintln(w, "Duplicates:")
	if len(r.Duplicates) == 0 {
		fmt.Fprintln(w, "  none")
		return
	}
	for _, d := range r.Duplicates {
		fmt.Fprintf(w, "  - %d (x%d)\n", d.Value, d.Count)
	}
}

func printHelp(w io.Writer) {
	fmt.Fprint(w, `Usage:
  country-population-analyzer <command> [flags]

Commands:
  analyze   Run population analysis for a country/region
  help      Show this help message
  version   Show application version

Flags for "analyze":
  --subject <name>   Country or region name (required)
  --count <n>        Number of samples in [5..100] (required)
  --seed <n>         Optional seed for reproducible generation
`)
}

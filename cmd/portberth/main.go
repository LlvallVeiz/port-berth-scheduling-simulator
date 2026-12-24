// Command portberth is the CLI for the port berth scheduling
// simulator.
//
// Usage:
//
//	portberth simulate -config scenario.json [-format json|csv|md] [-o out]
//	                   [-queue fcfs] [-alloc best-fit] [-seed 42]
//	portberth compare  -config scenario.json [-format json|csv|md] [-o out]
//	portberth validate -config scenario.json
//
// simulate runs one policy combination; compare runs all six
// (3 queue policies x 2 allocation strategies) on identical seeded
// traffic; validate runs the configured policies and then checks
// analytic invariants (Little's law, occupancy bounds, berth
// non-overlap, crane-pool feasibility), exiting non-zero on failure.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/config"
	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/model"
	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/report"
	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/sim"
	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/stats"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		usage(stdout)
		return fmt.Errorf("no subcommand given")
	}
	switch args[0] {
	case "simulate":
		return cmdSimulate(args[1:], stdout)
	case "compare":
		return cmdCompare(args[1:], stdout)
	case "validate":
		return cmdValidate(args[1:], stdout)
	case "-h", "--help", "help":
		usage(stdout)
		return nil
	default:
		usage(stdout)
		return fmt.Errorf("unknown subcommand %q", args[0])
	}
}

func usage(w io.Writer) {
	fmt.Fprint(w, `portberth — discrete-event port berth scheduling simulator

Usage:
  portberth simulate -config scenario.json [-format json|csv|md] [-o file]
                     [-queue fcfs|largest-first|earliest-deadline]
                     [-alloc first-fit|best-fit] [-seed N]
  portberth compare  -config scenario.json [-format json|csv|md] [-o file] [-seed N]
  portberth validate -config scenario.json [-seed N]

Scenarios are JSON files; see examples/scenarios/. Runs are
deterministic for a given seed. Synthetic scenarios only — this
tool does not model any real port.
`)
}

type commonFlags struct {
	configPath string
	format     string
	output     string
	seed       int64
	seedSet    bool
}

func parseCommon(name string, args []string, withFormat bool) (commonFlags, *flag.FlagSet, error) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	var cf commonFlags
	fs.StringVar(&cf.configPath, "config", "", "path to scenario JSON file (required)")
	if withFormat {
		fs.StringVar(&cf.format, "format", "md", "output format: json, csv, or md")
		fs.StringVar(&cf.output, "o", "", "write output to this file instead of stdout")
	}
	fs.Int64Var(&cf.seed, "seed", 0, "override the scenario seed")
	if err := fs.Parse(args); err != nil {
		return cf, fs, err
	}
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "seed" {
			cf.seedSet = true
		}
	})
	if cf.configPath == "" {
		return cf, fs, fmt.Errorf("-config is required")
	}
	if withFormat && cf.format != "json" && cf.format != "csv" && cf.format != "md" {
		return cf, fs, fmt.Errorf("-format must be json, csv, or md, got %q", cf.format)
	}
	return cf, fs, nil
}

func loadScenario(cf commonFlags) (model.Scenario, error) {
	s, err := config.Load(cf.configPath)
	if err != nil {
		return s, err
	}
	if cf.seedSet {
		s.Seed = cf.seed
	}
	return s, nil
}

func outputWriter(cf commonFlags, stdout io.Writer) (io.Writer, func() error, error) {
	if cf.output == "" {
		return stdout, func() error { return nil }, nil
	}
	f, err := os.Create(cf.output)
	if err != nil {
		return nil, nil, fmt.Errorf("create output file: %w", err)
	}
	return f, f.Close, nil
}

func cmdSimulate(args []string, stdout io.Writer) error {
	// Queue/allocation overrides are simulate-only flags, so parse
	// them together with the common ones here.
	fs := flag.NewFlagSet("simulate", flag.ContinueOnError)
	var cf commonFlags
	var queue, alloc string
	fs.StringVar(&cf.configPath, "config", "", "path to scenario JSON file (required)")
	fs.StringVar(&cf.format, "format", "md", "output format: json, csv, or md")
	fs.StringVar(&cf.output, "o", "", "write output to this file instead of stdout")
	fs.Int64Var(&cf.seed, "seed", 0, "override the scenario seed")
	fs.StringVar(&queue, "queue", "", "override queue policy")
	fs.StringVar(&alloc, "alloc", "", "override allocation strategy")
	if err := fs.Parse(args); err != nil {
		return err
	}
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "seed" {
			cf.seedSet = true
		}
	})
	if cf.configPath == "" {
		return fmt.Errorf("-config is required")
	}
	if cf.format != "json" && cf.format != "csv" && cf.format != "md" {
		return fmt.Errorf("-format must be json, csv, or md, got %q", cf.format)
	}

	s, err := loadScenario(cf)
	if err != nil {
		return err
	}
	if queue != "" {
		s.QueuePolicy = queue
	}
	if alloc != "" {
		s.AllocationStrategy = alloc
	}
	if errs := s.Validate(); len(errs) > 0 {
		return fmt.Errorf("invalid overrides: %v", errs[0])
	}

	result, err := sim.Run(s)
	if err != nil {
		return err
	}
	out, closeOut, err := outputWriter(cf, stdout)
	if err != nil {
		return err
	}
	defer closeOut()

	rep := report.NewRunReport(result, s.DemurrageCostPerHour)
	switch cf.format {
	case "json":
		return report.WriteJSON(out, rep)
	case "csv":
		return report.WriteCallsCSV(out, result.Calls)
	default:
		return report.WriteRunMarkdown(out, rep)
	}
}

func cmdCompare(args []string, stdout io.Writer) error {
	cf, _, err := parseCommon("compare", args, true)
	if err != nil {
		return err
	}
	s, err := loadScenario(cf)
	if err != nil {
		return err
	}
	results, err := sim.Compare(s)
	if err != nil {
		return err
	}
	out, closeOut, err := outputWriter(cf, stdout)
	if err != nil {
		return err
	}
	defer closeOut()

	rep := report.NewCompareReport(results, s.DemurrageCostPerHour)
	switch cf.format {
	case "json":
		return report.WriteJSON(out, rep)
	case "csv":
		return report.WriteCompareCSV(out, rep)
	default:
		return report.WriteCompareMarkdown(out, rep)
	}
}

func cmdValidate(args []string, stdout io.Writer) error {
	cf, _, err := parseCommon("validate", args, false)
	if err != nil {
		return err
	}
	s, err := loadScenario(cf)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Scenario %q: configuration valid (%d berths, %d cranes, queue=%s, allocation=%s, seed=%d)\n",
		s.Name, len(s.Berths), s.Cranes.Total, s.QueuePolicy, s.AllocationStrategy, s.Seed)

	result, err := sim.Run(s)
	if err != nil {
		return err
	}
	k := stats.Summarize(result, s.DemurrageCostPerHour)
	fmt.Fprintf(stdout, "Simulated %d vessels, %d TEU over %.2f h; avg wait %.2f h, berth occupancy %.1f%%, crane utilization %.1f%%\n",
		k.Vessels, k.TotalTEU, k.MakespanHours, k.AvgWaitingHours, k.BerthOccupancy*100, k.CraneUtilization*100)

	checks := stats.Validate(result, s.DemurrageCostPerHour)
	for _, c := range checks {
		status := "PASS"
		if !c.Passed {
			status = "FAIL"
		}
		fmt.Fprintf(stdout, "[%s] %s — %s\n", status, c.Name, c.Detail)
	}
	if !stats.AllPassed(checks) {
		return fmt.Errorf("analytic validation failed for scenario %q", s.Name)
	}
	fmt.Fprintln(stdout, "All analytic checks passed.")
	return nil
}

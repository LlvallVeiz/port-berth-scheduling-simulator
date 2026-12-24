package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/report"
)

func scenarioPath(name string) string {
	return filepath.Join("..", "..", "examples", "scenarios", name+".json")
}

func TestSimulateMarkdown(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"simulate", "-config", scenarioPath("small-scheduled")}, &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"small-scheduled", "MV-Aurora", "Berth occupancy"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("simulate output missing %q:\n%s", want, out.String())
		}
	}
}

func TestSimulateJSONAndOverrides(t *testing.T) {
	var out bytes.Buffer
	err := run([]string{"simulate", "-config", scenarioPath("busy-terminal"),
		"-format", "json", "-queue", "largest-first", "-alloc", "first-fit", "-seed", "123"}, &out)
	if err != nil {
		t.Fatal(err)
	}
	var rep report.RunReport
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("simulate JSON does not decode: %v", err)
	}
	if rep.QueuePolicy != "largest-first" || rep.AllocationStrategy != "first-fit" || rep.Seed != 123 {
		t.Errorf("overrides not applied: %+v", rep)
	}
	if rep.KPIs.Vessels != 60 {
		t.Errorf("vessels = %d, want 60", rep.KPIs.Vessels)
	}
}

func TestSimulateCSVToFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "calls.csv")
	var out bytes.Buffer
	if err := run([]string{"simulate", "-config", scenarioPath("small-scheduled"),
		"-format", "csv", "-o", path}, &out); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Split(strings.TrimSpace(string(data)), "\n"); len(lines) != 7 {
		t.Errorf("CSV file has %d lines, want header + 6 vessels", len(lines))
	}
}

func TestCompareCommand(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"compare", "-config", scenarioPath("busy-terminal"), "-format", "csv"}, &out); err != nil {
		t.Fatal(err)
	}
	if lines := strings.Split(strings.TrimSpace(out.String()), "\n"); len(lines) != 7 {
		t.Errorf("compare CSV has %d lines, want header + 6 combinations:\n%s", len(lines), out.String())
	}
}

func TestValidateCommand(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"validate", "-config", scenarioPath("congested-peak")}, &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"configuration valid", "little's law", "All analytic checks passed."} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("validate output missing %q:\n%s", want, out.String())
		}
	}
	if strings.Contains(out.String(), "[FAIL]") {
		t.Errorf("validate reported a failure:\n%s", out.String())
	}
}

func TestCLIRejectsBadUsage(t *testing.T) {
	cases := [][]string{
		{},
		{"frobnicate"},
		{"simulate"}, // missing -config
		{"simulate", "-config", scenarioPath("small-scheduled"), "-format", "yaml"},
		{"simulate", "-config", scenarioPath("small-scheduled"), "-queue", "bogus"},
		{"compare", "-config", "does-not-exist.json"},
		{"validate", "-config", "does-not-exist.json"},
	}
	for _, args := range cases {
		var out bytes.Buffer
		if err := run(args, &out); err == nil {
			t.Errorf("run(%v) succeeded, want error", args)
		}
	}
}

func TestHelp(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"help"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "portberth simulate") {
		t.Errorf("help output incomplete:\n%s", out.String())
	}
}

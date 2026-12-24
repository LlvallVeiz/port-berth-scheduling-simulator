// Package report renders simulation results as JSON, CSV, or
// Markdown. JSON is the machine-readable form (the preview-chart
// script consumes it); CSV suits spreadsheets; Markdown is for
// pasting into notes and pull requests.
package report

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/sim"
	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/stats"
)

// RunReport bundles one run with its KPIs for serialization.
type RunReport struct {
	ScenarioName       string     `json:"scenario_name"`
	QueuePolicy        string     `json:"queue_policy"`
	AllocationStrategy string     `json:"allocation_strategy"`
	Seed               int64      `json:"seed"`
	KPIs               stats.KPIs `json:"kpis"`
	Calls              []sim.Call `json:"calls"`
}

// NewRunReport builds a RunReport from a result and the scenario's
// demurrage rate.
func NewRunReport(r sim.Result, demurragePerHour float64) RunReport {
	return RunReport{
		ScenarioName:       r.ScenarioName,
		QueuePolicy:        r.QueuePolicy,
		AllocationStrategy: r.AllocationStrategy,
		Seed:               r.Seed,
		KPIs:               stats.Summarize(r, demurragePerHour),
		Calls:              r.Calls,
	}
}

// CompareEntry is one policy combination in a comparison report
// (KPIs only; per-call detail would bury the comparison).
type CompareEntry struct {
	QueuePolicy        string     `json:"queue_policy"`
	AllocationStrategy string     `json:"allocation_strategy"`
	KPIs               stats.KPIs `json:"kpis"`
}

// CompareReport is the full policy-comparison output.
type CompareReport struct {
	ScenarioName string         `json:"scenario_name"`
	Seed         int64          `json:"seed"`
	Entries      []CompareEntry `json:"entries"`
}

// NewCompareReport builds a CompareReport from compare results.
func NewCompareReport(results []sim.Result, demurragePerHour float64) CompareReport {
	rep := CompareReport{}
	if len(results) > 0 {
		rep.ScenarioName = results[0].ScenarioName
		rep.Seed = results[0].Seed
	}
	for _, r := range results {
		rep.Entries = append(rep.Entries, CompareEntry{
			QueuePolicy:        r.QueuePolicy,
			AllocationStrategy: r.AllocationStrategy,
			KPIs:               stats.Summarize(r, demurragePerHour),
		})
	}
	return rep
}

// WriteJSON writes v as indented JSON.
func WriteJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("encode JSON report: %w", err)
	}
	return nil
}

package report

import (
	"fmt"
	"io"
)

// WriteRunMarkdown renders a single run: KPI table, then per-call
// table.
func WriteRunMarkdown(w io.Writer, rep RunReport) error {
	k := rep.KPIs
	_, err := fmt.Fprintf(w, `# Port berth simulation: %s

Queue policy **%s**, allocation **%s**, seed %d. Synthetic scenario — not a real port.

| KPI | Value |
|---|---:|
| Vessels | %d |
| Total TEU exchange | %d |
| Makespan (h) | %.2f |
| Avg waiting at anchorage (h) | %.2f |
| P95 waiting (h) | %.2f |
| Max waiting (h) | %.2f |
| Avg turnaround (h) | %.2f |
| Berth occupancy | %.1f%% |
| Crane utilization | %.1f%% |
| Throughput (TEU/day) | %.1f |
| Late vessels | %d |
| Demurrage cost proxy | %.2f |

| Vessel | Berth | TEU | Arrival (h) | Berth start (h) | Departure (h) | Wait (h) | Service (h) | Cranes | Late (h) |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
`,
		rep.ScenarioName, rep.QueuePolicy, rep.AllocationStrategy, rep.Seed,
		k.Vessels, k.TotalTEU, k.MakespanHours, k.AvgWaitingHours,
		k.P95WaitingHours, k.MaxWaitingHours, k.AvgTurnaroundH,
		k.BerthOccupancy*100, k.CraneUtilization*100, k.ThroughputTEUDay,
		k.LateVessels, k.DemurrageCost)
	if err != nil {
		return err
	}
	for _, c := range rep.Calls {
		if _, err := fmt.Fprintf(w, "| %s | %s | %d | %.2f | %.2f | %.2f | %.2f | %.2f | %d | %.2f |\n",
			c.VesselID, c.BerthID, c.TEUExchange, c.ArrivalHour, c.BerthStart,
			c.DepartureHour, c.WaitingHours, c.ServiceHours, c.Cranes, c.LateHours); err != nil {
			return err
		}
	}
	return nil
}

// WriteCompareMarkdown renders the policy-comparison table. The
// combination with the lowest average waiting time is bolded.
func WriteCompareMarkdown(w io.Writer, rep CompareReport) error {
	best := -1
	for i, e := range rep.Entries {
		if best < 0 || e.KPIs.AvgWaitingHours < rep.Entries[best].KPIs.AvgWaitingHours {
			best = i
		}
	}
	if _, err := fmt.Fprintf(w, `# Policy comparison: %s (seed %d)

Identical seeded traffic under every policy; only the decision rules differ.
Synthetic scenario — not a real port.

| Queue policy | Allocation | Avg wait (h) | P95 wait (h) | Max wait (h) | Avg turnaround (h) | Berth occ. | Crane util. | TEU/day | Late | Demurrage proxy |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
`, rep.ScenarioName, rep.Seed); err != nil {
		return err
	}
	for i, e := range rep.Entries {
		k := e.KPIs
		mark := ""
		if i == best {
			mark = "**"
		}
		if _, err := fmt.Fprintf(w, "| %s%s%s | %s | %.2f | %.2f | %.2f | %.2f | %.1f%% | %.1f%% | %.1f | %d | %.2f |\n",
			mark, e.QueuePolicy, mark, e.AllocationStrategy, k.AvgWaitingHours,
			k.P95WaitingHours, k.MaxWaitingHours, k.AvgTurnaroundH,
			k.BerthOccupancy*100, k.CraneUtilization*100, k.ThroughputTEUDay,
			k.LateVessels, k.DemurrageCost); err != nil {
			return err
		}
	}
	return nil
}

// Package stats reduces a simulation Result to the KPIs a terminal
// operator actually watches, and provides analytic sanity checks
// (Little's law, occupancy bounds, resource-feasibility sweeps)
// that must hold for any correct run regardless of policy.
package stats

import (
	"math"
	"sort"

	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/sim"
)

// KPIs is the headline summary of one run. Times are hours unless
// stated. DemurrageCost is a proxy: total anchorage waiting hours
// multiplied by the scenario's cost-per-hour rate. It is useful for
// comparing policies, not as a charter-party invoice.
type KPIs struct {
	Vessels           int     `json:"vessels"`
	TotalTEU          int     `json:"total_teu"`
	MakespanHours     float64 `json:"makespan_hours"`
	AvgWaitingHours   float64 `json:"avg_waiting_hours"`
	P95WaitingHours   float64 `json:"p95_waiting_hours"`
	MaxWaitingHours   float64 `json:"max_waiting_hours"`
	AvgServiceHours   float64 `json:"avg_service_hours"`
	AvgTurnaroundH    float64 `json:"avg_turnaround_hours"`
	MaxTurnaroundH    float64 `json:"max_turnaround_hours"`
	BerthOccupancy    float64 `json:"berth_occupancy"`   // 0..1
	CraneUtilization  float64 `json:"crane_utilization"` // 0..1
	ThroughputTEUDay  float64 `json:"throughput_teu_per_day"`
	LateVessels       int     `json:"late_vessels"`
	TotalLateHours    float64 `json:"total_late_hours"`
	DemurrageCost     float64 `json:"demurrage_cost_proxy"`
	TotalWaitingHours float64 `json:"total_waiting_hours"`
}

// Summarize computes KPIs for a finished run. demurragePerHour is
// the scenario's waiting-cost rate (currency units per vessel-hour).
func Summarize(r sim.Result, demurragePerHour float64) KPIs {
	k := KPIs{Vessels: len(r.Calls), MakespanHours: r.MakespanHours()}
	if len(r.Calls) == 0 || k.MakespanHours <= 0 {
		return k
	}
	var sumWait, sumService, sumTurn, berthHours, craneHours float64
	waits := make([]float64, 0, len(r.Calls))
	for _, c := range r.Calls {
		k.TotalTEU += c.TEUExchange
		sumWait += c.WaitingHours
		sumService += c.ServiceHours
		sumTurn += c.TurnaroundH
		berthHours += c.ServiceHours
		craneHours += float64(c.Cranes) * c.ServiceHours
		waits = append(waits, c.WaitingHours)
		if c.WaitingHours > k.MaxWaitingHours {
			k.MaxWaitingHours = c.WaitingHours
		}
		if c.TurnaroundH > k.MaxTurnaroundH {
			k.MaxTurnaroundH = c.TurnaroundH
		}
		if c.LateHours > 0 {
			k.LateVessels++
			k.TotalLateHours += c.LateHours
		}
	}
	n := float64(len(r.Calls))
	k.TotalWaitingHours = sumWait
	k.AvgWaitingHours = sumWait / n
	k.AvgServiceHours = sumService / n
	k.AvgTurnaroundH = sumTurn / n
	k.P95WaitingHours = Percentile(waits, 95)
	if r.BerthCount > 0 {
		k.BerthOccupancy = berthHours / (float64(r.BerthCount) * k.MakespanHours)
	}
	if r.CraneTotal > 0 {
		k.CraneUtilization = craneHours / (float64(r.CraneTotal) * k.MakespanHours)
	}
	k.ThroughputTEUDay = float64(k.TotalTEU) / (k.MakespanHours / 24.0)
	k.DemurrageCost = sumWait * demurragePerHour
	return k
}

// Percentile returns the p-th percentile (0..100) of values using
// the nearest-rank method. The input slice is not modified.
func Percentile(values []float64, p float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := make([]float64, len(values))
	copy(sorted, values)
	sort.Float64s(sorted)
	if p <= 0 {
		return sorted[0]
	}
	if p >= 100 {
		return sorted[len(sorted)-1]
	}
	rank := int(math.Ceil(p / 100.0 * float64(len(sorted))))
	if rank < 1 {
		rank = 1
	}
	return sorted[rank-1]
}

// Mean is a small helper kept here so reports and tests share one
// definition.
func Mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

package stats

import (
	"fmt"
	"math"
	"sort"

	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/sim"
)

// Check is one analytic sanity check over a finished run.
type Check struct {
	Name   string
	Passed bool
	Detail string
}

// LittlesLaw verifies L = lambda * W for both the whole system
// (anchorage + berth) and the anchorage queue alone, where L is the
// time-averaged number of vessels present over the makespan,
// lambda = vessels / makespan, and W is the mean time in system
// (or mean waiting time for the queue version).
//
// For a run that starts and ends empty this is an exact accounting
// identity — the area under the N(t) curve equals the sum of
// individual times in system — so any deviation beyond floating
// point noise means the engine lost or double-counted a vessel.
// (Little, 1961, Operations Research 9(3):383-387.)
func LittlesLaw(r sim.Result) (system, queue Check) {
	span := r.MakespanHours()
	if len(r.Calls) == 0 || span <= 0 {
		fail := Check{Name: "little's law", Passed: false, Detail: "empty result"}
		return fail, fail
	}
	var sumTurn, sumWait float64
	for _, c := range r.Calls {
		sumTurn += c.TurnaroundH
		sumWait += c.WaitingHours
	}
	lambda := float64(len(r.Calls)) / span
	system = identityCheck("little's law (system L=lambda*W)",
		sumTurn/span, lambda*(sumTurn/float64(len(r.Calls))))
	queue = identityCheck("little's law (anchorage Lq=lambda*Wq)",
		sumWait/span, lambda*(sumWait/float64(len(r.Calls))))
	return system, queue
}

func identityCheck(name string, lhs, rhs float64) Check {
	diff := math.Abs(lhs - rhs)
	tol := 1e-9 * math.Max(1, math.Abs(lhs))
	return Check{
		Name:   name,
		Passed: diff <= tol,
		Detail: fmt.Sprintf("L=%.6f lambda*W=%.6f |diff|=%.3g", lhs, rhs, diff),
	}
}

// Validate runs every analytic sanity check over a result:
// Little's law (system + queue), occupancy/utilization bounds,
// per-call time ordering, berth non-overlap, and crane-pool
// feasibility over time.
func Validate(r sim.Result, demurragePerHour float64) []Check {
	k := Summarize(r, demurragePerHour)
	sys, queue := LittlesLaw(r)
	checks := []Check{sys, queue}

	checks = append(checks, Check{
		Name:   "berth occupancy within [0,1]",
		Passed: k.BerthOccupancy >= -1e-9 && k.BerthOccupancy <= 1+1e-9,
		Detail: fmt.Sprintf("occupancy=%.4f", k.BerthOccupancy),
	})
	checks = append(checks, Check{
		Name:   "crane utilization within [0,1]",
		Passed: k.CraneUtilization >= -1e-9 && k.CraneUtilization <= 1+1e-9,
		Detail: fmt.Sprintf("utilization=%.4f", k.CraneUtilization),
	})

	orderingOK, orderingDetail := true, "arrival <= berth start < departure for every call"
	for _, c := range r.Calls {
		if !(c.ArrivalHour <= c.BerthStart+1e-9 && c.BerthStart < c.DepartureHour) {
			orderingOK = false
			orderingDetail = fmt.Sprintf("vessel %s: arrival=%.3f start=%.3f departure=%.3f",
				c.VesselID, c.ArrivalHour, c.BerthStart, c.DepartureHour)
			break
		}
		if math.Abs(c.WaitingHours-(c.BerthStart-c.ArrivalHour)) > 1e-6 ||
			math.Abs(c.TurnaroundH-(c.DepartureHour-c.ArrivalHour)) > 1e-6 {
			orderingOK = false
			orderingDetail = fmt.Sprintf("vessel %s: waiting/turnaround inconsistent with timestamps", c.VesselID)
			break
		}
	}
	checks = append(checks, Check{Name: "per-call time ordering", Passed: orderingOK, Detail: orderingDetail})

	checks = append(checks, berthOverlapCheck(r))
	checks = append(checks, craneFeasibilityCheck(r))
	return checks
}

// berthOverlapCheck ensures no berth ever hosts two vessels at once.
func berthOverlapCheck(r sim.Result) Check {
	byBerth := map[string][]sim.Call{}
	for _, c := range r.Calls {
		byBerth[c.BerthID] = append(byBerth[c.BerthID], c)
	}
	for berth, calls := range byBerth {
		sort.Slice(calls, func(i, j int) bool { return calls[i].BerthStart < calls[j].BerthStart })
		for i := 1; i < len(calls); i++ {
			if calls[i].BerthStart < calls[i-1].DepartureHour-1e-9 {
				return Check{
					Name:   "no berth double-booked",
					Passed: false,
					Detail: fmt.Sprintf("berth %s: %s starts %.3f before %s departs %.3f",
						berth, calls[i].VesselID, calls[i].BerthStart, calls[i-1].VesselID, calls[i-1].DepartureHour),
				}
			}
		}
	}
	return Check{Name: "no berth double-booked", Passed: true,
		Detail: fmt.Sprintf("%d berth(s), intervals disjoint", len(byBerth))}
}

// craneFeasibilityCheck sweeps all berthing intervals and ensures
// the number of cranes in use never exceeds the pool size.
func craneFeasibilityCheck(r sim.Result) Check {
	type event struct {
		t     float64
		delta int
	}
	var events []event
	for _, c := range r.Calls {
		events = append(events, event{c.BerthStart, c.Cranes}, event{c.DepartureHour, -c.Cranes})
	}
	// Departures (negative delta) sort before berthings at the same
	// instant: cranes freed at time t can be reused at time t.
	sort.Slice(events, func(i, j int) bool {
		if events[i].t != events[j].t {
			return events[i].t < events[j].t
		}
		return events[i].delta < events[j].delta
	})
	inUse, peak := 0, 0
	for _, e := range events {
		inUse += e.delta
		if inUse > peak {
			peak = inUse
		}
		if inUse < 0 {
			return Check{Name: "crane pool feasibility", Passed: false,
				Detail: fmt.Sprintf("crane count went negative (%.3f)", e.t)}
		}
	}
	return Check{
		Name:   "crane pool feasibility",
		Passed: peak <= r.CraneTotal,
		Detail: fmt.Sprintf("peak cranes in use=%d, pool=%d", peak, r.CraneTotal),
	}
}

// AllPassed reports whether every check passed.
func AllPassed(checks []Check) bool {
	for _, c := range checks {
		if !c.Passed {
			return false
		}
	}
	return len(checks) > 0
}

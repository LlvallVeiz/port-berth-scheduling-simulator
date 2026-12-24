// Package sim is the discrete-event simulation engine.
//
// The clock never ticks in fixed steps. It jumps directly to the
// next event — a vessel arrival or a vessel departure — processes
// everything that happens at that instant, then tries to berth
// waiting vessels. Between events nothing in the system can change,
// so event-jumping is exact, not an approximation.
//
// Berthing rule (work-conserving): waiting vessels are considered in
// queue-policy order; a vessel berths if a free berth fits it
// (chosen by the allocation strategy) AND at least MinPerVessel
// cranes are free. A vessel that cannot berth stays at anchorage
// and the next vessel in line is considered — a deep-draft ship
// waiting for the deep berth does not block a feeder that fits the
// shallow one. Cranes are assigned once, at berthing, as
// min(desired, available), and held until departure.
package sim

import (
	"fmt"
	"sort"

	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/model"
	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/policy"
)

// Call is the completed record of one vessel visit.
type Call struct {
	VesselID      string  `json:"vessel_id"`
	BerthID       string  `json:"berth_id"`
	TEUExchange   int     `json:"teu_exchange"`
	ArrivalHour   float64 `json:"arrival_hour"`
	BerthStart    float64 `json:"berth_start_hour"`
	DepartureHour float64 `json:"departure_hour"`
	WaitingHours  float64 `json:"waiting_hours"`
	ServiceHours  float64 `json:"service_hours"`
	TurnaroundH   float64 `json:"turnaround_hours"`
	Cranes        int     `json:"cranes_assigned"`
	DeadlineHour  float64 `json:"deadline_hour,omitempty"`
	LateHours     float64 `json:"late_hours"`
}

// Result is the full outcome of one simulation run.
type Result struct {
	ScenarioName       string `json:"scenario_name"`
	QueuePolicy        string `json:"queue_policy"`
	AllocationStrategy string `json:"allocation_strategy"`
	Seed               int64  `json:"seed"`
	BerthCount         int    `json:"berth_count"`
	CraneTotal         int    `json:"crane_total"`
	Calls              []Call `json:"calls"`
}

// MakespanHours is the simulated span: time 0 to the last departure.
// It is the denominator for occupancy / utilization / throughput.
func (r Result) MakespanHours() float64 {
	last := 0.0
	for _, c := range r.Calls {
		if c.DepartureHour > last {
			last = c.DepartureHour
		}
	}
	return last
}

type berthed struct {
	call      Call
	berthIdx  int // index into scenario.Berths
	departure float64
}

// Run simulates one scenario under its configured policies. The
// scenario is assumed validated (see model.Scenario.Validate);
// Run still fails cleanly on unknown policy names or on a vessel
// that can never berth, rather than looping forever.
func Run(s model.Scenario) (Result, error) {
	vessels := GenerateVessels(s)
	if len(vessels) == 0 {
		return Result{}, fmt.Errorf("scenario %q has no vessels to simulate", s.Name)
	}
	// Fail fast on bad policy names before simulating anything.
	if err := policy.SortQueue(nil, s.QueuePolicy); err != nil {
		return Result{}, err
	}
	if _, err := policy.ChooseBerth(nil, model.Vessel{}, s.AllocationStrategy); err != nil {
		return Result{}, err
	}

	berthFree := make([]bool, len(s.Berths))
	for i := range berthFree {
		berthFree[i] = true
	}
	cranesFree := s.Cranes.Total

	var queue []model.Vessel // at anchorage, arrived but not berthed
	var active []berthed     // currently alongside
	var calls []Call
	nextArrival := 0
	now := 0.0

	for len(calls) < len(vessels) {
		// Advance clock to the next event (arrival or departure).
		next := -1.0
		if nextArrival < len(vessels) {
			next = vessels[nextArrival].ArrivalHour
		}
		for _, a := range active {
			if next < 0 || a.departure < next {
				next = a.departure
			}
		}
		if next < 0 {
			// Nothing berthed, nothing coming, but ships still wait:
			// they can never berth (e.g. crane pool below minimum —
			// validation normally catches this).
			return Result{}, fmt.Errorf("%d vessel(s) can never berth in scenario %q (first waiting: %s)",
				len(queue), s.Name, queue[0].ID)
		}
		if next > now {
			now = next
		}

		// Departures at this instant free their berth and cranes
		// before new berthings are attempted, so a ship arriving
		// exactly when another leaves does not wait.
		stillActive := active[:0]
		for _, a := range active {
			if a.departure <= now+1e-9 {
				berthFree[a.berthIdx] = true
				cranesFree += a.call.Cranes
				calls = append(calls, a.call)
			} else {
				stillActive = append(stillActive, a)
			}
		}
		active = stillActive

		// Arrivals at this instant join the anchorage queue.
		for nextArrival < len(vessels) && vessels[nextArrival].ArrivalHour <= now+1e-9 {
			queue = append(queue, vessels[nextArrival])
			nextArrival++
		}

		// Try to berth waiting vessels in policy order, repeating
		// until a full pass berths nobody (berthing only consumes
		// resources, so one ordered pass is actually enough; the
		// loop is kept as a cheap safety net).
		for {
			if err := policy.SortQueue(queue, s.QueuePolicy); err != nil {
				return Result{}, err
			}
			progress := false
			remaining := queue[:0]
			for _, v := range queue {
				freeIdx, freeBerths := freeBerthList(s.Berths, berthFree)
				choice, err := policy.ChooseBerth(freeBerths, v, s.AllocationStrategy)
				if err != nil {
					return Result{}, err
				}
				if choice < 0 || cranesFree < s.Cranes.MinPerVessel {
					remaining = append(remaining, v)
					continue
				}
				berthIdx := freeIdx[choice]
				cranes := s.Cranes.DesiredCranes(v)
				if cranes > cranesFree {
					cranes = cranesFree
				}
				rate := s.Cranes.EffectiveRate(cranes)
				service := s.SetupHours + float64(v.TEUExchange)/rate
				departure := now + service
				late := 0.0
				if v.DeadlineHour > 0 && departure > v.DeadlineHour {
					late = departure - v.DeadlineHour
				}
				active = append(active, berthed{
					berthIdx:  berthIdx,
					departure: departure,
					call: Call{
						VesselID:      v.ID,
						BerthID:       s.Berths[berthIdx].ID,
						TEUExchange:   v.TEUExchange,
						ArrivalHour:   v.ArrivalHour,
						BerthStart:    now,
						DepartureHour: departure,
						WaitingHours:  now - v.ArrivalHour,
						ServiceHours:  service,
						TurnaroundH:   departure - v.ArrivalHour,
						Cranes:        cranes,
						DeadlineHour:  v.DeadlineHour,
						LateHours:     late,
					},
				})
				berthFree[berthIdx] = false
				cranesFree -= cranes
				progress = true
			}
			queue = remaining
			if !progress {
				break
			}
		}
	}

	// Present calls in arrival order regardless of departure order.
	sort.SliceStable(calls, func(i, j int) bool {
		if calls[i].ArrivalHour != calls[j].ArrivalHour {
			return calls[i].ArrivalHour < calls[j].ArrivalHour
		}
		return calls[i].VesselID < calls[j].VesselID
	})

	return Result{
		ScenarioName:       s.Name,
		QueuePolicy:        s.QueuePolicy,
		AllocationStrategy: s.AllocationStrategy,
		Seed:               s.Seed,
		BerthCount:         len(s.Berths),
		CraneTotal:         s.Cranes.Total,
		Calls:              calls,
	}, nil
}

// freeBerthList returns the indices and values of currently free
// berths, preserving scenario order (first-fit depends on it).
func freeBerthList(berths []model.Berth, free []bool) ([]int, []model.Berth) {
	var idx []int
	var list []model.Berth
	for i, b := range berths {
		if free[i] {
			idx = append(idx, i)
			list = append(list, b)
		}
	}
	return idx, list
}

// Compare runs the same scenario under every queue-policy ×
// allocation-strategy combination (3 × 2 = 6 runs). Because vessel
// generation is seeded, every combination faces identical traffic;
// only the decision rules differ.
func Compare(s model.Scenario) ([]Result, error) {
	var results []Result
	for _, q := range model.QueuePolicies() {
		for _, a := range model.AllocationStrategies() {
			variant := s
			variant.QueuePolicy = q
			variant.AllocationStrategy = a
			r, err := Run(variant)
			if err != nil {
				return nil, fmt.Errorf("compare %s/%s: %w", q, a, err)
			}
			results = append(results, r)
		}
	}
	return results, nil
}

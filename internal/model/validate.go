package model

import (
	"fmt"
	"math"
	"strings"
)

// Known queue policies and allocation strategies. The policy package
// implements them; the names live here so config validation does not
// create an import cycle.
const (
	QueueFCFS             = "fcfs"
	QueueLargestFirst     = "largest-first"
	QueueEarliestDeadline = "earliest-deadline"

	AllocFirstFit = "first-fit"
	AllocBestFit  = "best-fit"
)

// QueuePolicies lists every supported queue policy name.
func QueuePolicies() []string {
	return []string{QueueFCFS, QueueLargestFirst, QueueEarliestDeadline}
}

// AllocationStrategies lists every supported allocation strategy name.
func AllocationStrategies() []string {
	return []string{AllocFirstFit, AllocBestFit}
}

func isFiniteNonNegative(x float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0) && x >= 0
}

// Validate checks a scenario for structural and physical sanity and
// returns every problem found (not just the first), so a scenario
// author can fix a file in one pass.
func (s Scenario) Validate() []error {
	var errs []error
	add := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf(format, args...))
	}

	if strings.TrimSpace(s.Name) == "" {
		add("name must not be empty")
	}
	if !isFiniteNonNegative(s.SetupHours) {
		add("setup_hours must be a finite number >= 0, got %v", s.SetupHours)
	}
	if !isFiniteNonNegative(s.DemurrageCostPerHour) {
		add("demurrage_cost_per_hour must be a finite number >= 0, got %v", s.DemurrageCostPerHour)
	}
	if !contains(QueuePolicies(), s.QueuePolicy) {
		add("queue_policy %q is not one of %v", s.QueuePolicy, QueuePolicies())
	}
	if !contains(AllocationStrategies(), s.AllocationStrategy) {
		add("allocation_strategy %q is not one of %v", s.AllocationStrategy, AllocationStrategies())
	}

	if len(s.Berths) == 0 {
		add("at least one berth is required")
	}
	seenBerth := map[string]bool{}
	for _, b := range s.Berths {
		if b.ID == "" {
			add("berth id must not be empty")
		}
		if seenBerth[b.ID] {
			add("duplicate berth id %q", b.ID)
		}
		seenBerth[b.ID] = true
		if b.LengthM <= 0 || b.DepthM <= 0 {
			add("berth %q must have positive length_m and depth_m", b.ID)
		}
	}

	c := s.Cranes
	if c.Total <= 0 {
		add("cranes.total must be > 0, got %d", c.Total)
	}
	if c.ProductivityTEUPerHour <= 0 {
		add("cranes.productivity_teu_per_hour must be > 0, got %v", c.ProductivityTEUPerHour)
	}
	if c.MinPerVessel < 1 {
		add("cranes.min_per_vessel must be >= 1, got %d", c.MinPerVessel)
	}
	if c.MaxPerVessel < c.MinPerVessel {
		add("cranes.max_per_vessel (%d) must be >= min_per_vessel (%d)", c.MaxPerVessel, c.MinPerVessel)
	}
	if c.MinPerVessel > c.Total {
		add("cranes.min_per_vessel (%d) exceeds cranes.total (%d): no vessel could ever berth", c.MinPerVessel, c.Total)
	}
	if c.InterferenceFactor < 0 || c.InterferenceFactor >= 1 {
		add("cranes.interference_factor must be in [0,1), got %v", c.InterferenceFactor)
	}

	if len(s.Vessels) == 0 && s.Generation == nil {
		add("scenario needs either an explicit vessels list or a generation block")
	}
	if len(s.Vessels) > 0 && s.Generation != nil {
		add("scenario must use either vessels or generation, not both")
	}

	seenVessel := map[string]bool{}
	for _, v := range s.Vessels {
		if v.ID == "" {
			add("vessel id must not be empty")
		}
		if seenVessel[v.ID] {
			add("duplicate vessel id %q", v.ID)
		}
		seenVessel[v.ID] = true
		if !isFiniteNonNegative(v.ArrivalHour) {
			add("vessel %q arrival_hour must be >= 0, got %v", v.ID, v.ArrivalHour)
		}
		if v.TEUExchange <= 0 {
			add("vessel %q teu_exchange must be > 0, got %d", v.ID, v.TEUExchange)
		}
		if v.LengthM <= 0 || v.DraftM <= 0 {
			add("vessel %q must have positive length_m and draft_m", v.ID)
		}
		if v.DeadlineHour > 0 && v.DeadlineHour < v.ArrivalHour {
			add("vessel %q deadline_hour (%v) is before its arrival_hour (%v)", v.ID, v.DeadlineHour, v.ArrivalHour)
		}
		// A vessel that fits no berth would wait forever; reject it
		// up front instead of hanging the simulation.
		fits := false
		for _, b := range s.Berths {
			if b.Fits(v) {
				fits = true
				break
			}
		}
		if len(s.Berths) > 0 && !fits {
			add("vessel %q (%.0fm, draft %.1fm) fits no berth in this scenario", v.ID, v.LengthM, v.DraftM)
		}
	}

	if g := s.Generation; g != nil {
		if g.Count <= 0 {
			add("generation.count must be > 0, got %d", g.Count)
		}
		if g.InterarrivalMeanHours <= 0 {
			add("generation.interarrival_mean_hours must be > 0, got %v", g.InterarrivalMeanHours)
		}
		if g.TEUMin <= 0 || g.TEUMax < g.TEUMin {
			add("generation TEU range [%d,%d] is invalid", g.TEUMin, g.TEUMax)
		}
		if g.LengthMinM <= 0 || g.LengthMaxM < g.LengthMinM {
			add("generation length range [%v,%v] is invalid", g.LengthMinM, g.LengthMaxM)
		}
		if g.DraftMinM <= 0 || g.DraftMaxM < g.DraftMinM {
			add("generation draft range [%v,%v] is invalid", g.DraftMinM, g.DraftMaxM)
		}
		if g.DeadlineSlackMinHours < 0 || g.DeadlineSlackMaxHours < g.DeadlineSlackMinHours {
			add("generation deadline slack range [%v,%v] is invalid", g.DeadlineSlackMinHours, g.DeadlineSlackMaxHours)
		}
		// Generated ships must be able to fit somewhere: check the
		// largest possible generated ship against the berths.
		biggest := Vessel{LengthM: g.LengthMaxM, DraftM: g.DraftMaxM}
		fits := false
		for _, b := range s.Berths {
			if b.Fits(biggest) {
				fits = true
				break
			}
		}
		if len(s.Berths) > 0 && !fits {
			add("largest generated vessel (%.0fm, draft %.1fm) fits no berth; shrink generation ranges or enlarge a berth", g.LengthMaxM, g.DraftMaxM)
		}
	}
	return errs
}

func contains(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}

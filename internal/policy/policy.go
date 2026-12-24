// Package policy implements the two decision rules of the simulator:
//
//   - Queue policy: in which order waiting vessels at anchorage are
//     considered for a free berth (FCFS, largest-first,
//     earliest-deadline).
//   - Allocation strategy: which free berth a chosen vessel gets
//     (first-fit or best-fit by length).
//
// Both are pure functions over slices, which keeps them trivially
// testable and lets the engine stay policy-agnostic.
package policy

import (
	"fmt"
	"math"
	"sort"

	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/model"
)

// SortQueue orders waiting vessels in place according to the named
// queue policy. Ties always fall back to arrival time, then vessel
// ID, so ordering is total and deterministic.
func SortQueue(queue []model.Vessel, name string) error {
	switch name {
	case model.QueueFCFS:
		sort.SliceStable(queue, func(i, j int) bool {
			return lessArrival(queue[i], queue[j])
		})
	case model.QueueLargestFirst:
		sort.SliceStable(queue, func(i, j int) bool {
			if queue[i].TEUExchange != queue[j].TEUExchange {
				return queue[i].TEUExchange > queue[j].TEUExchange
			}
			return lessArrival(queue[i], queue[j])
		})
	case model.QueueEarliestDeadline:
		sort.SliceStable(queue, func(i, j int) bool {
			di, dj := deadline(queue[i]), deadline(queue[j])
			if di != dj {
				return di < dj
			}
			return lessArrival(queue[i], queue[j])
		})
	default:
		return fmt.Errorf("unknown queue policy %q (want one of %v)", name, model.QueuePolicies())
	}
	return nil
}

func lessArrival(a, b model.Vessel) bool {
	if a.ArrivalHour != b.ArrivalHour {
		return a.ArrivalHour < b.ArrivalHour
	}
	return a.ID < b.ID
}

// deadline maps "no deadline" (<= 0) to +infinity so undated vessels
// are considered last by the earliest-deadline policy.
func deadline(v model.Vessel) float64 {
	if v.DeadlineHour <= 0 {
		return math.Inf(1)
	}
	return v.DeadlineHour
}

// ChooseBerth picks one berth for vessel v from the currently free
// berths using the named allocation strategy. It returns the index
// into free, or -1 if no free berth can physically take the vessel.
//
//   - first-fit: the first berth in scenario order that fits. Simple,
//     but a small feeder can occupy the only deep-water berth.
//   - best-fit: the fitting berth with the smallest length surplus
//     (ties: smallest depth surplus, then berth ID). Keeps large
//     berths free for large ships.
func ChooseBerth(free []model.Berth, v model.Vessel, strategy string) (int, error) {
	switch strategy {
	case model.AllocFirstFit:
		for i, b := range free {
			if b.Fits(v) {
				return i, nil
			}
		}
		return -1, nil
	case model.AllocBestFit:
		best := -1
		for i, b := range free {
			if !b.Fits(v) {
				continue
			}
			if best == -1 || betterFit(b, free[best], v) {
				best = i
			}
		}
		return best, nil
	default:
		return -1, fmt.Errorf("unknown allocation strategy %q (want one of %v)", strategy, model.AllocationStrategies())
	}
}

func betterFit(candidate, current model.Berth, v model.Vessel) bool {
	cLen, curLen := candidate.LengthM-v.LengthM, current.LengthM-v.LengthM
	if cLen != curLen {
		return cLen < curLen
	}
	cDep, curDep := candidate.DepthM-v.DraftM, current.DepthM-v.DraftM
	if cDep != curDep {
		return cDep < curDep
	}
	return candidate.ID < current.ID
}

package sim

import (
	"fmt"
	"math/rand"
	"sort"

	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/model"
)

// GenerateVessels expands a scenario into its concrete vessel list.
// Explicit scenarios return a sorted copy of their vessels;
// stochastic scenarios draw Count vessels from a seeded RNG:
//
//   - inter-arrival times ~ Exponential(mean = InterarrivalMeanHours)
//   - TEU exchange, length, draft, deadline slack ~ Uniform ranges
//
// The same seed always produces the same fleet, which is what makes
// policy comparisons fair: every policy sees identical traffic.
func GenerateVessels(s model.Scenario) []model.Vessel {
	if s.Generation == nil {
		vessels := make([]model.Vessel, len(s.Vessels))
		copy(vessels, s.Vessels)
		sortVessels(vessels)
		return vessels
	}
	g := s.Generation
	rng := rand.New(rand.NewSource(s.Seed))
	vessels := make([]model.Vessel, 0, g.Count)
	clock := 0.0
	for i := 0; i < g.Count; i++ {
		clock += rng.ExpFloat64() * g.InterarrivalMeanHours
		teu := g.TEUMin
		if g.TEUMax > g.TEUMin {
			teu += rng.Intn(g.TEUMax - g.TEUMin + 1)
		}
		length := uniform(rng, g.LengthMinM, g.LengthMaxM)
		draft := uniform(rng, g.DraftMinM, g.DraftMaxM)
		slack := uniform(rng, g.DeadlineSlackMinHours, g.DeadlineSlackMaxHours)
		vessels = append(vessels, model.Vessel{
			ID:           fmt.Sprintf("V%03d", i+1),
			ArrivalHour:  clock,
			TEUExchange:  teu,
			LengthM:      length,
			DraftM:       draft,
			DeadlineHour: clock + slack,
		})
	}
	sortVessels(vessels)
	return vessels
}

func uniform(rng *rand.Rand, lo, hi float64) float64 {
	if hi <= lo {
		return lo
	}
	return lo + rng.Float64()*(hi-lo)
}

// sortVessels orders by arrival, then ID, for a total deterministic
// order even when two ships arrive in the same instant.
func sortVessels(vessels []model.Vessel) {
	sort.SliceStable(vessels, func(i, j int) bool {
		if vessels[i].ArrivalHour != vessels[j].ArrivalHour {
			return vessels[i].ArrivalHour < vessels[j].ArrivalHour
		}
		return vessels[i].ID < vessels[j].ID
	})
}

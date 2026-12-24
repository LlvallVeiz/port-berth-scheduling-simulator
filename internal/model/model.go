// Package model defines the core domain types for the port berth
// scheduling simulator: vessels, berths, the quay-crane pool, and a
// complete simulation scenario.
package model

// Vessel is a single container ship calling at the port.
//
// Times are in hours from the start of the simulation horizon.
// TEUExchange is the total number of twenty-foot equivalent units to
// discharge plus load during the call. DeadlineHour is optional: a
// value <= 0 means "no deadline" and is treated as +infinity by the
// earliest-deadline queue policy.
type Vessel struct {
	ID           string  `json:"id"`
	ArrivalHour  float64 `json:"arrival_hour"`
	TEUExchange  int     `json:"teu_exchange"`
	LengthM      float64 `json:"length_m"`
	DraftM       float64 `json:"draft_m"`
	DeadlineHour float64 `json:"deadline_hour,omitempty"`
}

// Berth is one discrete berthing position along the quay. A vessel
// fits only if its length and draft do not exceed the berth limits.
type Berth struct {
	ID      string  `json:"id"`
	LengthM float64 `json:"length_m"`
	DepthM  float64 `json:"depth_m"`
}

// Fits reports whether vessel v can physically use this berth.
func (b Berth) Fits(v Vessel) bool {
	return v.LengthM <= b.LengthM && v.DraftM <= b.DepthM
}

// CranePool describes the shared pool of quay cranes (ship-to-shore
// gantry cranes) that can be assigned to berthed vessels.
//
// ProductivityTEUPerHour is the gross rate of one crane working
// alone. When several cranes work the same vessel they interfere
// with each other (they cannot all reach every bay at once), so the
// effective rate is scaled by 1 - InterferenceFactor*(cranes-1),
// floored at 0.5. This is the standard qualitative effect reported
// in the berth-allocation literature; the exact factor is a
// scenario parameter, not a measured constant.
type CranePool struct {
	Total                  int     `json:"total"`
	ProductivityTEUPerHour float64 `json:"productivity_teu_per_hour"`
	MinPerVessel           int     `json:"min_per_vessel"`
	MaxPerVessel           int     `json:"max_per_vessel"`
	InterferenceFactor     float64 `json:"interference_factor"`
}

// DesiredCranes returns how many cranes a vessel would like, before
// pool availability is considered: roughly one crane per 500 TEU of
// exchange, clamped to [MinPerVessel, MaxPerVessel].
func (p CranePool) DesiredCranes(v Vessel) int {
	n := (v.TEUExchange + 499) / 500
	if n < p.MinPerVessel {
		n = p.MinPerVessel
	}
	if n > p.MaxPerVessel {
		n = p.MaxPerVessel
	}
	return n
}

// EffectiveRate returns the combined TEU/hour achieved by the given
// number of cranes working one vessel, including interference.
func (p CranePool) EffectiveRate(cranes int) float64 {
	if cranes <= 0 {
		return 0
	}
	factor := 1.0 - p.InterferenceFactor*float64(cranes-1)
	if factor < 0.5 {
		factor = 0.5
	}
	return float64(cranes) * p.ProductivityTEUPerHour * factor
}

// Generation describes stochastic vessel generation. When a scenario
// has no explicit vessel list, Count vessels are generated with
// exponential inter-arrival times and uniform ship characteristics,
// all drawn from a seeded RNG so runs are reproducible.
type Generation struct {
	Count                 int     `json:"count"`
	InterarrivalMeanHours float64 `json:"interarrival_mean_hours"`
	TEUMin                int     `json:"teu_min"`
	TEUMax                int     `json:"teu_max"`
	LengthMinM            float64 `json:"length_min_m"`
	LengthMaxM            float64 `json:"length_max_m"`
	DraftMinM             float64 `json:"draft_min_m"`
	DraftMaxM             float64 `json:"draft_max_m"`
	DeadlineSlackMinHours float64 `json:"deadline_slack_min_hours"`
	DeadlineSlackMaxHours float64 `json:"deadline_slack_max_hours"`
}

// Scenario is a complete, self-contained simulation input.
type Scenario struct {
	Name                 string      `json:"name"`
	Description          string      `json:"description,omitempty"`
	Seed                 int64       `json:"seed"`
	SetupHours           float64     `json:"setup_hours"`
	DemurrageCostPerHour float64     `json:"demurrage_cost_per_hour"`
	QueuePolicy          string      `json:"queue_policy"`
	AllocationStrategy   string      `json:"allocation_strategy"`
	Berths               []Berth     `json:"berths"`
	Cranes               CranePool   `json:"cranes"`
	Vessels              []Vessel    `json:"vessels,omitempty"`
	Generation           *Generation `json:"generation,omitempty"`
}

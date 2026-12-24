package sim

import (
	"math"
	"reflect"
	"testing"

	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/model"
)

// oneBerth builds a minimal hand-traceable scenario: one berth, a
// generous crane pool (so cranes never bind), 25 TEU/h per crane,
// no interference, no setup time unless stated.
func oneBerth(vessels []model.Vessel) model.Scenario {
	return model.Scenario{
		Name: "one-berth", Seed: 1, SetupHours: 0, DemurrageCostPerHour: 100,
		QueuePolicy: model.QueueFCFS, AllocationStrategy: model.AllocFirstFit,
		Berths:  []model.Berth{{ID: "B1", LengthM: 320, DepthM: 15}},
		Cranes:  model.CranePool{Total: 10, ProductivityTEUPerHour: 25, MinPerVessel: 1, MaxPerVessel: 4, InterferenceFactor: 0},
		Vessels: vessels,
	}
}

func callByID(t *testing.T, r Result, id string) Call {
	t.Helper()
	for _, c := range r.Calls {
		if c.VesselID == id {
			return c
		}
	}
	t.Fatalf("no call for vessel %s", id)
	return Call{}
}

func approx(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func TestSingleVesselNoWait(t *testing.T) {
	// 1000 TEU, desired cranes = 2, rate = 50 TEU/h, service = 20 h.
	r, err := Run(oneBerth([]model.Vessel{
		{ID: "A", ArrivalHour: 5, TEUExchange: 1000, LengthM: 200, DraftM: 10},
	}))
	if err != nil {
		t.Fatal(err)
	}
	c := callByID(t, r, "A")
	approx(t, "berth start", c.BerthStart, 5)
	approx(t, "waiting", c.WaitingHours, 0)
	approx(t, "service", c.ServiceHours, 20)
	approx(t, "departure", c.DepartureHour, 25)
	approx(t, "turnaround", c.TurnaroundH, 20)
	if c.Cranes != 2 {
		t.Errorf("cranes = %d, want 2", c.Cranes)
	}
	approx(t, "makespan", r.MakespanHours(), 25)
}

func TestSecondVesselWaitsForBerth(t *testing.T) {
	r, err := Run(oneBerth([]model.Vessel{
		{ID: "A", ArrivalHour: 0, TEUExchange: 1000, LengthM: 200, DraftM: 10}, // 0-20
		{ID: "B", ArrivalHour: 3, TEUExchange: 500, LengthM: 200, DraftM: 10},  // 1 crane, 20 h
	}))
	if err != nil {
		t.Fatal(err)
	}
	b := callByID(t, r, "B")
	approx(t, "B start", b.BerthStart, 20)
	approx(t, "B waiting", b.WaitingHours, 17)
	approx(t, "B departure", b.DepartureHour, 40)
}

func TestArrivalExactlyAtDepartureDoesNotWait(t *testing.T) {
	r, err := Run(oneBerth([]model.Vessel{
		{ID: "A", ArrivalHour: 0, TEUExchange: 1000, LengthM: 200, DraftM: 10},
		{ID: "B", ArrivalHour: 20, TEUExchange: 500, LengthM: 200, DraftM: 10},
	}))
	if err != nil {
		t.Fatal(err)
	}
	approx(t, "B waiting", callByID(t, r, "B").WaitingHours, 0)
}

func TestSetupHoursIncludedInService(t *testing.T) {
	s := oneBerth([]model.Vessel{{ID: "A", ArrivalHour: 0, TEUExchange: 500, LengthM: 200, DraftM: 10}})
	s.SetupHours = 1.5
	r, err := Run(s)
	if err != nil {
		t.Fatal(err)
	}
	approx(t, "service with setup", callByID(t, r, "A").ServiceHours, 1.5+20)
}

func TestCranePoolLimitsAssignment(t *testing.T) {
	// Two berths but only 3 cranes: first vessel wants 4, gets 3;
	// second vessel must wait for cranes even though a berth is free.
	s := oneBerth([]model.Vessel{
		{ID: "big", ArrivalHour: 0, TEUExchange: 2000, LengthM: 200, DraftM: 10},
		{ID: "small", ArrivalHour: 0, TEUExchange: 500, LengthM: 200, DraftM: 10},
	})
	s.Berths = append(s.Berths, model.Berth{ID: "B2", LengthM: 320, DepthM: 15})
	s.Cranes.Total = 3
	s.Cranes.MinPerVessel = 1
	r, err := Run(s)
	if err != nil {
		t.Fatal(err)
	}
	big := callByID(t, r, "big")
	if big.Cranes != 3 {
		t.Errorf("big cranes = %d, want 3 (pool-capped)", big.Cranes)
	}
	// big: 2000/(3*25) = 26.67 h; small can only berth after that
	// because 0 cranes are free while big is alongside.
	small := callByID(t, r, "small")
	approx(t, "small start", small.BerthStart, big.DepartureHour)
}

func TestMinCranesGateBerthing(t *testing.T) {
	// Min 2 cranes per vessel, pool of 3: after the first vessel
	// takes 2, only 1 remains, so the second vessel waits despite a
	// free berth.
	s := oneBerth([]model.Vessel{
		{ID: "A", ArrivalHour: 0, TEUExchange: 500, LengthM: 200, DraftM: 10},
		{ID: "B", ArrivalHour: 0, TEUExchange: 500, LengthM: 200, DraftM: 10},
	})
	s.Berths = append(s.Berths, model.Berth{ID: "B2", LengthM: 320, DepthM: 15})
	s.Cranes.Total = 3
	s.Cranes.MinPerVessel = 2
	r, err := Run(s)
	if err != nil {
		t.Fatal(err)
	}
	a, b := callByID(t, r, "A"), callByID(t, r, "B")
	if a.Cranes != 2 {
		t.Errorf("A cranes = %d, want 2", a.Cranes)
	}
	approx(t, "B start", b.BerthStart, a.DepartureHour)
}

func TestDeepDraftVesselDoesNotBlockFeeder(t *testing.T) {
	// Work-conserving queue: a deep-draft ship waiting for the deep
	// berth must not block a feeder that fits the shallow berth.
	s := model.Scenario{
		Name: "blocking", Seed: 1, DemurrageCostPerHour: 100,
		QueuePolicy: model.QueueFCFS, AllocationStrategy: model.AllocFirstFit,
		Berths: []model.Berth{
			{ID: "deep", LengthM: 320, DepthM: 15},
			{ID: "shallow", LengthM: 200, DepthM: 11},
		},
		Cranes: model.CranePool{Total: 10, ProductivityTEUPerHour: 25, MinPerVessel: 1, MaxPerVessel: 4},
		Vessels: []model.Vessel{
			{ID: "occupier", ArrivalHour: 0, TEUExchange: 1000, LengthM: 300, DraftM: 14},
			{ID: "deep-waiter", ArrivalHour: 1, TEUExchange: 1000, LengthM: 300, DraftM: 14},
			{ID: "feeder", ArrivalHour: 2, TEUExchange: 250, LengthM: 180, DraftM: 10},
		},
	}
	r, err := Run(s)
	if err != nil {
		t.Fatal(err)
	}
	feeder := callByID(t, r, "feeder")
	if feeder.BerthID != "shallow" {
		t.Errorf("feeder berthed at %s, want shallow", feeder.BerthID)
	}
	approx(t, "feeder waiting", feeder.WaitingHours, 0)
	approx(t, "deep-waiter start", callByID(t, r, "deep-waiter").BerthStart, 20)
}

func TestQueuePoliciesChangeOrder(t *testing.T) {
	// One berth occupied until t=20; two ships wait: small arrived
	// first, big second. FCFS berths small next, largest-first
	// berths big next.
	vessels := []model.Vessel{
		{ID: "occupier", ArrivalHour: 0, TEUExchange: 1000, LengthM: 200, DraftM: 10},
		{ID: "small", ArrivalHour: 1, TEUExchange: 250, LengthM: 200, DraftM: 10},
		{ID: "big", ArrivalHour: 2, TEUExchange: 2000, LengthM: 200, DraftM: 10},
	}
	fcfs := oneBerth(vessels)
	r, err := Run(fcfs)
	if err != nil {
		t.Fatal(err)
	}
	approx(t, "fcfs small start", callByID(t, r, "small").BerthStart, 20)

	largest := oneBerth(vessels)
	largest.QueuePolicy = model.QueueLargestFirst
	r, err = Run(largest)
	if err != nil {
		t.Fatal(err)
	}
	approx(t, "largest-first big start", callByID(t, r, "big").BerthStart, 20)
	if callByID(t, r, "small").BerthStart <= 20 {
		t.Error("largest-first should make the small vessel wait behind the big one")
	}
}

func TestDeadlineLatenessRecorded(t *testing.T) {
	r, err := Run(oneBerth([]model.Vessel{
		{ID: "A", ArrivalHour: 0, TEUExchange: 1000, LengthM: 200, DraftM: 10, DeadlineHour: 15},
		{ID: "B", ArrivalHour: 0, TEUExchange: 500, LengthM: 200, DraftM: 10}, // no deadline
	}))
	if err != nil {
		t.Fatal(err)
	}
	approx(t, "A late hours", callByID(t, r, "A").LateHours, 5) // departs 20, deadline 15
	approx(t, "B late hours", callByID(t, r, "B").LateHours, 0)
}

func TestRunDeterministic(t *testing.T) {
	s := stochasticScenario(99)
	a, err := Run(s)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Run(s)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Error("same scenario + seed produced different results")
	}
	if len(a.Calls) != 30 {
		t.Errorf("calls = %d, want 30", len(a.Calls))
	}
}

func TestRunErrors(t *testing.T) {
	if _, err := Run(oneBerth(nil)); err == nil {
		t.Error("expected error for zero vessels")
	}
	s := oneBerth([]model.Vessel{{ID: "A", ArrivalHour: 0, TEUExchange: 100, LengthM: 200, DraftM: 10}})
	s.QueuePolicy = "bogus"
	if _, err := Run(s); err == nil {
		t.Error("expected error for unknown queue policy")
	}
	s.QueuePolicy = model.QueueFCFS
	s.AllocationStrategy = "bogus"
	if _, err := Run(s); err == nil {
		t.Error("expected error for unknown allocation strategy")
	}
	// Vessel that fits no berth: engine must error, not hang.
	s.AllocationStrategy = model.AllocFirstFit
	s.Vessels[0].LengthM = 999
	if _, err := Run(s); err == nil {
		t.Error("expected error for vessel that can never berth")
	}
}

func TestCompareRunsAllSixCombinations(t *testing.T) {
	results, err := Compare(stochasticScenario(42))
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 6 {
		t.Fatalf("compare produced %d results, want 6", len(results))
	}
	seen := map[string]bool{}
	for _, r := range results {
		key := r.QueuePolicy + "/" + r.AllocationStrategy
		if seen[key] {
			t.Errorf("duplicate combination %s", key)
		}
		seen[key] = true
		if len(r.Calls) != 30 {
			t.Errorf("%s: %d calls, want 30 (identical traffic)", key, len(r.Calls))
		}
		// Identical traffic: same vessel IDs and arrivals everywhere.
		for i, c := range r.Calls {
			ref := results[0].Calls[i]
			if c.VesselID != ref.VesselID || c.ArrivalHour != ref.ArrivalHour || c.TEUExchange != ref.TEUExchange {
				t.Errorf("%s call %d traffic differs from first run", key, i)
				break
			}
		}
	}
}

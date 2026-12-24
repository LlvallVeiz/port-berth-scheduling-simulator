package stats

import (
	"math"
	"testing"

	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/model"
	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/sim"
)

// handResult: 2 berths, 4 cranes, two calls over a 40 h makespan.
// A: wait 0, service 20, 2 cranes, 1000 TEU, on time.
// B: wait 10, service 20 (10-30... departure 40? see below), 1 crane.
func handResult() sim.Result {
	return sim.Result{
		ScenarioName: "hand", QueuePolicy: "fcfs", AllocationStrategy: "first-fit",
		BerthCount: 2, CraneTotal: 4,
		Calls: []sim.Call{
			{VesselID: "A", BerthID: "B1", TEUExchange: 1000, ArrivalHour: 0,
				BerthStart: 0, DepartureHour: 20, WaitingHours: 0, ServiceHours: 20,
				TurnaroundH: 20, Cranes: 2},
			{VesselID: "B", BerthID: "B2", TEUExchange: 500, ArrivalHour: 10,
				BerthStart: 20, DepartureHour: 40, WaitingHours: 10, ServiceHours: 20,
				TurnaroundH: 30, Cranes: 1, DeadlineHour: 35, LateHours: 5},
		},
	}
}

func approx(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func TestSummarizeHandComputed(t *testing.T) {
	k := Summarize(handResult(), 100)
	if k.Vessels != 2 || k.TotalTEU != 1500 {
		t.Errorf("vessels/TEU = %d/%d, want 2/1500", k.Vessels, k.TotalTEU)
	}
	approx(t, "makespan", k.MakespanHours, 40)
	approx(t, "avg wait", k.AvgWaitingHours, 5)
	approx(t, "max wait", k.MaxWaitingHours, 10)
	approx(t, "p95 wait", k.P95WaitingHours, 10)
	approx(t, "avg turnaround", k.AvgTurnaroundH, 25)
	approx(t, "max turnaround", k.MaxTurnaroundH, 30)
	// Berth-hours 40 over 2 berths * 40 h = 0.5
	approx(t, "berth occupancy", k.BerthOccupancy, 0.5)
	// Crane-hours 2*20 + 1*20 = 60 over 4 cranes * 40 h = 0.375
	approx(t, "crane utilization", k.CraneUtilization, 0.375)
	// 1500 TEU over 40 h = 900 TEU/day
	approx(t, "throughput", k.ThroughputTEUDay, 900)
	approx(t, "demurrage proxy", k.DemurrageCost, 10*100)
	if k.LateVessels != 1 {
		t.Errorf("late vessels = %d, want 1", k.LateVessels)
	}
	approx(t, "total late", k.TotalLateHours, 5)
}

func TestSummarizeEmpty(t *testing.T) {
	k := Summarize(sim.Result{}, 100)
	if k.Vessels != 0 || k.AvgWaitingHours != 0 || k.BerthOccupancy != 0 {
		t.Errorf("empty result KPIs should be zero, got %+v", k)
	}
}

func TestPercentile(t *testing.T) {
	values := []float64{10, 1, 4, 7, 3, 9, 2, 8, 5, 6} // 1..10 shuffled
	if got := Percentile(values, 50); got != 5 {
		t.Errorf("p50 = %v, want 5 (nearest-rank)", got)
	}
	if got := Percentile(values, 95); got != 10 {
		t.Errorf("p95 = %v, want 10", got)
	}
	if got := Percentile(values, 0); got != 1 {
		t.Errorf("p0 = %v, want 1", got)
	}
	if got := Percentile(values, 100); got != 10 {
		t.Errorf("p100 = %v, want 10", got)
	}
	if got := Percentile(nil, 95); got != 0 {
		t.Errorf("empty p95 = %v, want 0", got)
	}
	if values[0] != 10 {
		t.Error("Percentile must not mutate its input")
	}
}

func TestMean(t *testing.T) {
	approx(t, "mean", Mean([]float64{2, 4, 9}), 5)
	approx(t, "empty mean", Mean(nil), 0)
}

func TestLittlesLawHoldsOnHandResult(t *testing.T) {
	system, queue := LittlesLaw(handResult())
	if !system.Passed || !queue.Passed {
		t.Errorf("Little's law failed on consistent data: %+v %+v", system, queue)
	}
}

func TestValidatePassesOnRealRun(t *testing.T) {
	s := model.Scenario{
		Name: "validate-me", Seed: 42, SetupHours: 0.75, DemurrageCostPerHour: 1200,
		QueuePolicy: model.QueueFCFS, AllocationStrategy: model.AllocBestFit,
		Berths: []model.Berth{
			{ID: "B1", LengthM: 320, DepthM: 15}, {ID: "B2", LengthM: 280, DepthM: 14},
			{ID: "B3", LengthM: 220, DepthM: 12}, {ID: "B4", LengthM: 180, DepthM: 10.5},
		},
		Cranes: model.CranePool{Total: 10, ProductivityTEUPerHour: 30, MinPerVessel: 1, MaxPerVessel: 4, InterferenceFactor: 0.04},
		Generation: &model.Generation{
			Count: 60, InterarrivalMeanHours: 7, TEUMin: 400, TEUMax: 2400,
			LengthMinM: 140, LengthMaxM: 300, DraftMinM: 9, DraftMaxM: 14.5,
			DeadlineSlackMinHours: 36, DeadlineSlackMaxHours: 96,
		},
	}
	r, err := sim.Run(s)
	if err != nil {
		t.Fatal(err)
	}
	checks := Validate(r, s.DemurrageCostPerHour)
	if len(checks) != 7 {
		t.Errorf("got %d checks, want 7", len(checks))
	}
	for _, c := range checks {
		if !c.Passed {
			t.Errorf("check %q failed: %s", c.Name, c.Detail)
		}
	}
	if !AllPassed(checks) {
		t.Error("AllPassed should be true")
	}
}

func TestValidateCatchesCorruption(t *testing.T) {
	// Double-book a berth and exceed the crane pool: the sweep
	// checks must catch both even though KPIs still compute.
	r := handResult()
	r.Calls[1].BerthID = "B1"
	r.Calls[1].BerthStart = 10 // overlaps A (0-20) on B1
	r.Calls[1].WaitingHours = 0
	r.Calls[1].Cranes = 4 // 2 + 4 > pool of 4 while overlapping
	checks := Validate(r, 100)
	if AllPassed(checks) {
		t.Fatal("corrupted result passed validation")
	}
	failed := map[string]bool{}
	for _, c := range checks {
		if !c.Passed {
			failed[c.Name] = true
		}
	}
	if !failed["no berth double-booked"] {
		t.Errorf("berth overlap not caught: %+v", checks)
	}
	if !failed["crane pool feasibility"] {
		t.Errorf("crane over-allocation not caught: %+v", checks)
	}
}

func TestValidateCatchesTimeDisorder(t *testing.T) {
	r := handResult()
	r.Calls[0].BerthStart = -5 // berths before arriving
	r.Calls[0].WaitingHours = -5
	found := false
	for _, c := range Validate(r, 100) {
		if c.Name == "per-call time ordering" && !c.Passed {
			found = true
		}
	}
	if !found {
		t.Error("time-ordering check did not catch berthing before arrival")
	}
}

func TestAllPassedEmptyIsFalse(t *testing.T) {
	if AllPassed(nil) {
		t.Error("no checks must not count as all passed")
	}
}

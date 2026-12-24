package sim

import (
	"reflect"
	"testing"

	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/model"
)

func stochasticScenario(seed int64) model.Scenario {
	return model.Scenario{
		Name: "stochastic", Seed: seed, SetupHours: 0.5, DemurrageCostPerHour: 100,
		QueuePolicy: model.QueueFCFS, AllocationStrategy: model.AllocBestFit,
		Berths: []model.Berth{{ID: "B1", LengthM: 320, DepthM: 15}, {ID: "B2", LengthM: 220, DepthM: 12}},
		Cranes: model.CranePool{Total: 8, ProductivityTEUPerHour: 30, MinPerVessel: 1, MaxPerVessel: 4, InterferenceFactor: 0.04},
		Generation: &model.Generation{
			Count: 30, InterarrivalMeanHours: 6,
			TEUMin: 400, TEUMax: 2400, LengthMinM: 140, LengthMaxM: 300,
			DraftMinM: 9, DraftMaxM: 14.5,
			DeadlineSlackMinHours: 36, DeadlineSlackMaxHours: 96,
		},
	}
}

func TestGenerateDeterministicForSeed(t *testing.T) {
	a := GenerateVessels(stochasticScenario(42))
	b := GenerateVessels(stochasticScenario(42))
	if !reflect.DeepEqual(a, b) {
		t.Error("same seed produced different fleets")
	}
	c := GenerateVessels(stochasticScenario(43))
	if reflect.DeepEqual(a, c) {
		t.Error("different seeds produced identical fleets")
	}
}

func TestGenerateRespectsRanges(t *testing.T) {
	s := stochasticScenario(7)
	vessels := GenerateVessels(s)
	if len(vessels) != 30 {
		t.Fatalf("generated %d vessels, want 30", len(vessels))
	}
	prevArrival := -1.0
	for _, v := range vessels {
		if v.TEUExchange < 400 || v.TEUExchange > 2400 {
			t.Errorf("%s TEU %d outside [400,2400]", v.ID, v.TEUExchange)
		}
		if v.LengthM < 140 || v.LengthM > 300 || v.DraftM < 9 || v.DraftM > 14.5 {
			t.Errorf("%s size %.0fm/%.1fm outside ranges", v.ID, v.LengthM, v.DraftM)
		}
		if slack := v.DeadlineHour - v.ArrivalHour; slack < 36 || slack > 96 {
			t.Errorf("%s deadline slack %.2f outside [36,96]", v.ID, slack)
		}
		if v.ArrivalHour < prevArrival {
			t.Errorf("vessels not sorted by arrival at %s", v.ID)
		}
		prevArrival = v.ArrivalHour
	}
}

func TestGenerateExplicitReturnsSortedCopy(t *testing.T) {
	s := stochasticScenario(1)
	s.Generation = nil
	s.Vessels = []model.Vessel{
		{ID: "late", ArrivalHour: 10, TEUExchange: 100, LengthM: 150, DraftM: 9},
		{ID: "early", ArrivalHour: 1, TEUExchange: 100, LengthM: 150, DraftM: 9},
	}
	got := GenerateVessels(s)
	if got[0].ID != "early" || got[1].ID != "late" {
		t.Errorf("explicit vessels not sorted: %v", got)
	}
	got[0].ID = "mutated"
	if s.Vessels[1].ID == "mutated" {
		t.Error("GenerateVessels must return a copy, not alias the scenario")
	}
}

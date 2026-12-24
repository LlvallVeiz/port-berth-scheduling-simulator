package model

import (
	"math"
	"strings"
	"testing"
)

func validScenario() Scenario {
	return Scenario{
		Name: "test", Seed: 1, SetupHours: 0.5, DemurrageCostPerHour: 100,
		QueuePolicy: QueueFCFS, AllocationStrategy: AllocFirstFit,
		Berths: []Berth{{ID: "B1", LengthM: 300, DepthM: 14}, {ID: "B2", LengthM: 200, DepthM: 11}},
		Cranes: CranePool{Total: 4, ProductivityTEUPerHour: 25, MinPerVessel: 1, MaxPerVessel: 3, InterferenceFactor: 0.05},
		Vessels: []Vessel{
			{ID: "A", ArrivalHour: 0, TEUExchange: 500, LengthM: 180, DraftM: 10},
		},
	}
}

func TestBerthFits(t *testing.T) {
	b := Berth{ID: "B1", LengthM: 300, DepthM: 14}
	cases := []struct {
		v    Vessel
		want bool
	}{
		{Vessel{LengthM: 300, DraftM: 14}, true},    // exact fit counts
		{Vessel{LengthM: 301, DraftM: 10}, false},   // too long
		{Vessel{LengthM: 200, DraftM: 14.1}, false}, // too deep
		{Vessel{LengthM: 150, DraftM: 9}, true},
	}
	for _, c := range cases {
		if got := b.Fits(c.v); got != c.want {
			t.Errorf("Fits(%+v) = %v, want %v", c.v, got, c.want)
		}
	}
}

func TestDesiredCranesClamps(t *testing.T) {
	p := CranePool{Total: 10, ProductivityTEUPerHour: 30, MinPerVessel: 2, MaxPerVessel: 4}
	cases := map[int]int{100: 2, 500: 2, 501: 2, 1000: 2, 1001: 3, 1500: 3, 2000: 4, 9999: 4}
	for teu, want := range cases {
		if got := p.DesiredCranes(Vessel{TEUExchange: teu}); got != want {
			t.Errorf("DesiredCranes(%d TEU) = %d, want %d", teu, got, want)
		}
	}
}

func TestEffectiveRateInterference(t *testing.T) {
	p := CranePool{ProductivityTEUPerHour: 30, InterferenceFactor: 0.04}
	if got := p.EffectiveRate(0); got != 0 {
		t.Errorf("0 cranes rate = %v, want 0", got)
	}
	if got := p.EffectiveRate(1); got != 30 {
		t.Errorf("1 crane rate = %v, want 30 (no interference alone)", got)
	}
	// 4 cranes: 4*30*(1-0.04*3) = 120*0.88 = 105.6
	if got := p.EffectiveRate(4); math.Abs(got-105.6) > 1e-9 {
		t.Errorf("4 cranes rate = %v, want 105.6", got)
	}
	// Diminishing returns: doubling cranes less than doubles rate.
	if p.EffectiveRate(4) >= 2*p.EffectiveRate(2) {
		t.Error("expected interference to make 4 cranes less than twice 2 cranes")
	}
	// Factor floor at 0.5 for absurd crane counts.
	steep := CranePool{ProductivityTEUPerHour: 10, InterferenceFactor: 0.9}
	if got := steep.EffectiveRate(5); got != 25 {
		t.Errorf("floored rate = %v, want 25 (5*10*0.5)", got)
	}
}

func TestValidateAcceptsValidScenario(t *testing.T) {
	if errs := validScenario().Validate(); len(errs) != 0 {
		t.Fatalf("valid scenario rejected: %v", errs)
	}
}

func TestValidateRejectsBadScenarios(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Scenario)
		want   string
	}{
		{"empty name", func(s *Scenario) { s.Name = " " }, "name"},
		{"bad queue policy", func(s *Scenario) { s.QueuePolicy = "random" }, "queue_policy"},
		{"bad allocation", func(s *Scenario) { s.AllocationStrategy = "worst-fit" }, "allocation_strategy"},
		{"no berths", func(s *Scenario) { s.Berths = nil }, "at least one berth"},
		{"duplicate berth", func(s *Scenario) { s.Berths[1].ID = "B1" }, "duplicate berth"},
		{"negative setup", func(s *Scenario) { s.SetupHours = -1 }, "setup_hours"},
		{"min cranes above pool", func(s *Scenario) { s.Cranes.MinPerVessel = 9 }, "exceeds cranes.total"},
		{"max below min", func(s *Scenario) { s.Cranes.MinPerVessel, s.Cranes.MaxPerVessel = 3, 2 }, "max_per_vessel"},
		{"interference out of range", func(s *Scenario) { s.Cranes.InterferenceFactor = 1 }, "interference_factor"},
		{"no vessels no generation", func(s *Scenario) { s.Vessels = nil }, "either"},
		{"vessel fits nowhere", func(s *Scenario) { s.Vessels[0].LengthM = 400 }, "fits no berth"},
		{"duplicate vessel", func(s *Scenario) {
			s.Vessels = append(s.Vessels, s.Vessels[0])
		}, "duplicate vessel"},
		{"deadline before arrival", func(s *Scenario) {
			s.Vessels[0].ArrivalHour, s.Vessels[0].DeadlineHour = 10, 5
		}, "deadline"},
		{"both vessels and generation", func(s *Scenario) {
			s.Generation = &Generation{Count: 1, InterarrivalMeanHours: 1, TEUMin: 1, TEUMax: 2,
				LengthMinM: 100, LengthMaxM: 150, DraftMinM: 8, DraftMaxM: 10}
		}, "not both"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := validScenario()
			c.mutate(&s)
			errs := s.Validate()
			if len(errs) == 0 {
				t.Fatalf("expected validation error containing %q, got none", c.want)
			}
			joined := ""
			for _, e := range errs {
				joined += e.Error() + "\n"
			}
			if !strings.Contains(joined, c.want) {
				t.Errorf("errors %q do not contain %q", joined, c.want)
			}
		})
	}
}

func TestValidateGenerationRanges(t *testing.T) {
	s := validScenario()
	s.Vessels = nil
	s.Generation = &Generation{
		Count: 10, InterarrivalMeanHours: 5, TEUMin: 100, TEUMax: 900,
		LengthMinM: 120, LengthMaxM: 500, // largest generated ship fits no berth
		DraftMinM: 8, DraftMaxM: 12,
	}
	errs := s.Validate()
	found := false
	for _, e := range errs {
		if strings.Contains(e.Error(), "largest generated vessel") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected largest-generated-vessel error, got %v", errs)
	}
}

func TestValidateReportsAllProblems(t *testing.T) {
	s := validScenario()
	s.Name = ""
	s.QueuePolicy = "bogus"
	s.Berths = nil
	if errs := s.Validate(); len(errs) < 3 {
		t.Errorf("expected >=3 errors reported together, got %v", errs)
	}
}

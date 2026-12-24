package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/model"
)

const minimalJSON = `{
  "name": "mini",
  "seed": 3,
  "setup_hours": 0.5,
  "demurrage_cost_per_hour": 500,
  "berths": [{"id": "B1", "length_m": 300, "depth_m": 14}],
  "cranes": {"total": 3, "productivity_teu_per_hour": 25, "min_per_vessel": 1,
             "max_per_vessel": 3, "interference_factor": 0.05},
  "vessels": [{"id": "A", "arrival_hour": 0, "teu_exchange": 500,
               "length_m": 200, "draft_m": 10}]
}`

func TestParseAppliesDefaults(t *testing.T) {
	s, err := Parse([]byte(minimalJSON))
	if err != nil {
		t.Fatal(err)
	}
	if s.QueuePolicy != model.QueueFCFS || s.AllocationStrategy != model.AllocFirstFit {
		t.Errorf("defaults not applied: queue=%q alloc=%q", s.QueuePolicy, s.AllocationStrategy)
	}
	if s.Name != "mini" || len(s.Vessels) != 1 || len(s.Berths) != 1 {
		t.Errorf("parsed scenario wrong: %+v", s)
	}
}

func TestParseRejectsUnknownField(t *testing.T) {
	bad := strings.Replace(minimalJSON, `"seed": 3`, `"seed": 3, "berth_count": 9`, 1)
	if _, err := Parse([]byte(bad)); err == nil || !strings.Contains(err.Error(), "berth_count") {
		t.Errorf("expected unknown-field error mentioning berth_count, got %v", err)
	}
}

func TestParseRejectsTrailingDataAndBadJSON(t *testing.T) {
	if _, err := Parse([]byte(minimalJSON + "{}")); err == nil {
		t.Error("expected trailing-data error")
	}
	if _, err := Parse([]byte("{not json")); err == nil {
		t.Error("expected JSON syntax error")
	}
}

func TestParseReportsValidationProblems(t *testing.T) {
	bad := strings.Replace(minimalJSON, `"length_m": 200`, `"length_m": 999`, 1)
	_, err := Parse([]byte(bad))
	if err == nil || !strings.Contains(err.Error(), "fits no berth") {
		t.Errorf("expected fits-no-berth validation error, got %v", err)
	}
}

func TestLoadFromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scenario.json")
	if err := os.WriteFile(path, []byte(minimalJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.Seed != 3 {
		t.Errorf("seed = %d, want 3", s.Seed)
	}
	if _, err := Load(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Error("expected error loading missing file")
	}
}

func TestBundledExampleScenariosLoad(t *testing.T) {
	for _, name := range []string{"small-scheduled", "busy-terminal", "congested-peak"} {
		path := filepath.Join("..", "..", "examples", "scenarios", name+".json")
		if _, err := Load(path); err != nil {
			t.Errorf("example %s failed to load: %v", name, err)
		}
	}
}

// Package config loads and validates scenario JSON files.
//
// Loading is strict: unknown fields are rejected so a typo in a
// scenario file fails loudly instead of silently simulating the
// wrong port.
package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/model"
)

// Load reads a scenario from path, applies defaults, and validates
// it. All validation problems are reported together.
func Load(path string) (model.Scenario, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return model.Scenario{}, fmt.Errorf("read scenario: %w", err)
	}
	return Parse(data)
}

// Parse decodes scenario JSON from bytes (used by Load and tests).
func Parse(data []byte) (model.Scenario, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var s model.Scenario
	if err := dec.Decode(&s); err != nil {
		return model.Scenario{}, fmt.Errorf("decode scenario JSON: %w", err)
	}
	if dec.More() {
		return model.Scenario{}, fmt.Errorf("decode scenario JSON: trailing data after scenario object")
	}
	ApplyDefaults(&s)
	if errs := s.Validate(); len(errs) > 0 {
		msgs := make([]string, len(errs))
		for i, e := range errs {
			msgs[i] = "  - " + e.Error()
		}
		return model.Scenario{}, fmt.Errorf("invalid scenario %q:\n%s", s.Name, strings.Join(msgs, "\n"))
	}
	return s, nil
}

// ApplyDefaults fills in policy defaults when a scenario omits them.
// It deliberately does not invent physical parameters (berths,
// cranes, vessels): those must be stated explicitly.
func ApplyDefaults(s *model.Scenario) {
	if s.QueuePolicy == "" {
		s.QueuePolicy = model.QueueFCFS
	}
	if s.AllocationStrategy == "" {
		s.AllocationStrategy = model.AllocFirstFit
	}
}

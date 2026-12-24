package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/model"
	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/sim"
)

func sampleResult() sim.Result {
	return sim.Result{
		ScenarioName: "sample", QueuePolicy: "fcfs", AllocationStrategy: "best-fit",
		Seed: 42, BerthCount: 2, CraneTotal: 4,
		Calls: []sim.Call{
			{VesselID: "A", BerthID: "B1", TEUExchange: 1000, ArrivalHour: 0,
				BerthStart: 0, DepartureHour: 20, ServiceHours: 20, TurnaroundH: 20, Cranes: 2},
			{VesselID: "B", BerthID: "B2", TEUExchange: 500, ArrivalHour: 10,
				BerthStart: 20, DepartureHour: 40, WaitingHours: 10, ServiceHours: 20,
				TurnaroundH: 30, Cranes: 1},
		},
	}
}

func TestRunReportJSONRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteJSON(&buf, NewRunReport(sampleResult(), 100)); err != nil {
		t.Fatal(err)
	}
	var decoded RunReport
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("emitted JSON does not decode: %v", err)
	}
	if decoded.ScenarioName != "sample" || len(decoded.Calls) != 2 {
		t.Errorf("decoded report wrong: %+v", decoded)
	}
	if decoded.KPIs.TotalTEU != 1500 || decoded.KPIs.AvgWaitingHours != 5 {
		t.Errorf("decoded KPIs wrong: %+v", decoded.KPIs)
	}
}

func TestCallsCSV(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteCallsCSV(&buf, sampleResult().Calls); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("CSV has %d lines, want header + 2 calls:\n%s", len(lines), buf.String())
	}
	if !strings.HasPrefix(lines[0], "vessel_id,berth_id,teu_exchange") {
		t.Errorf("unexpected CSV header: %s", lines[0])
	}
	if !strings.Contains(lines[1], "A,B1,1000") || !strings.Contains(lines[2], "B,B2,500") {
		t.Errorf("unexpected CSV rows:\n%s", buf.String())
	}
}

func TestRunMarkdown(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteRunMarkdown(&buf, NewRunReport(sampleResult(), 100)); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"# Port berth simulation: sample", "Avg waiting",
		"Berth occupancy", "| A | B1 | 1000 |", "Synthetic scenario"} {
		if !strings.Contains(out, want) {
			t.Errorf("markdown missing %q:\n%s", want, out)
		}
	}
}

func TestCompareReports(t *testing.T) {
	s := model.Scenario{
		Name: "cmp", Seed: 5, SetupHours: 0.5, DemurrageCostPerHour: 100,
		QueuePolicy: model.QueueFCFS, AllocationStrategy: model.AllocFirstFit,
		Berths: []model.Berth{{ID: "B1", LengthM: 320, DepthM: 15}, {ID: "B2", LengthM: 220, DepthM: 12}},
		Cranes: model.CranePool{Total: 6, ProductivityTEUPerHour: 30, MinPerVessel: 1, MaxPerVessel: 4, InterferenceFactor: 0.04},
		Generation: &model.Generation{
			Count: 20, InterarrivalMeanHours: 6, TEUMin: 400, TEUMax: 2000,
			LengthMinM: 140, LengthMaxM: 300, DraftMinM: 9, DraftMaxM: 14,
			DeadlineSlackMinHours: 36, DeadlineSlackMaxHours: 96,
		},
	}
	results, err := sim.Compare(s)
	if err != nil {
		t.Fatal(err)
	}
	rep := NewCompareReport(results, s.DemurrageCostPerHour)
	if len(rep.Entries) != 6 || rep.ScenarioName != "cmp" || rep.Seed != 5 {
		t.Fatalf("compare report wrong: %+v", rep)
	}

	var csvBuf bytes.Buffer
	if err := WriteCompareCSV(&csvBuf, rep); err != nil {
		t.Fatal(err)
	}
	if lines := strings.Split(strings.TrimSpace(csvBuf.String()), "\n"); len(lines) != 7 {
		t.Errorf("compare CSV has %d lines, want header + 6", len(lines))
	}

	var mdBuf bytes.Buffer
	if err := WriteCompareMarkdown(&mdBuf, rep); err != nil {
		t.Fatal(err)
	}
	md := mdBuf.String()
	for _, q := range model.QueuePolicies() {
		if !strings.Contains(md, q) {
			t.Errorf("compare markdown missing policy %q", q)
		}
	}
	if !strings.Contains(md, "**") {
		t.Error("compare markdown should bold the lowest-wait combination")
	}

	var jsonBuf bytes.Buffer
	if err := WriteJSON(&jsonBuf, rep); err != nil {
		t.Fatal(err)
	}
	var decoded CompareReport
	if err := json.Unmarshal(jsonBuf.Bytes(), &decoded); err != nil {
		t.Fatalf("compare JSON does not decode: %v", err)
	}
	if len(decoded.Entries) != 6 {
		t.Errorf("decoded compare entries = %d, want 6", len(decoded.Entries))
	}
}

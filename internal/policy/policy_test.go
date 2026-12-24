package policy

import (
	"testing"

	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/model"
)

func ids(vessels []model.Vessel) []string {
	out := make([]string, len(vessels))
	for i, v := range vessels {
		out[i] = v.ID
	}
	return out
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func sampleQueue() []model.Vessel {
	return []model.Vessel{
		{ID: "small-early", ArrivalHour: 0, TEUExchange: 300, DeadlineHour: 50},
		{ID: "big-late", ArrivalHour: 5, TEUExchange: 2000, DeadlineHour: 20},
		{ID: "mid", ArrivalHour: 2, TEUExchange: 900, DeadlineHour: 0}, // no deadline
		{ID: "big-early", ArrivalHour: 1, TEUExchange: 2000, DeadlineHour: 90},
	}
}

func TestSortQueueFCFS(t *testing.T) {
	q := sampleQueue()
	if err := SortQueue(q, model.QueueFCFS); err != nil {
		t.Fatal(err)
	}
	want := []string{"small-early", "big-early", "mid", "big-late"}
	if !equal(ids(q), want) {
		t.Errorf("fcfs order = %v, want %v", ids(q), want)
	}
}

func TestSortQueueLargestFirst(t *testing.T) {
	q := sampleQueue()
	if err := SortQueue(q, model.QueueLargestFirst); err != nil {
		t.Fatal(err)
	}
	// 2000 TEU pair first (earlier arrival wins the tie), then 900, then 300.
	want := []string{"big-early", "big-late", "mid", "small-early"}
	if !equal(ids(q), want) {
		t.Errorf("largest-first order = %v, want %v", ids(q), want)
	}
}

func TestSortQueueEarliestDeadline(t *testing.T) {
	q := sampleQueue()
	if err := SortQueue(q, model.QueueEarliestDeadline); err != nil {
		t.Fatal(err)
	}
	// Deadlines 20, 50, 90, then no-deadline last.
	want := []string{"big-late", "small-early", "big-early", "mid"}
	if !equal(ids(q), want) {
		t.Errorf("earliest-deadline order = %v, want %v", ids(q), want)
	}
}

func TestSortQueueUnknownPolicy(t *testing.T) {
	if err := SortQueue(sampleQueue(), "shortest-job"); err == nil {
		t.Error("expected error for unknown queue policy")
	}
	if err := SortQueue(nil, model.QueueFCFS); err != nil {
		t.Errorf("empty queue should sort cleanly, got %v", err)
	}
}

func TestChooseBerthFirstFitVsBestFit(t *testing.T) {
	berths := []model.Berth{
		{ID: "deep-big", LengthM: 320, DepthM: 15},
		{ID: "mid", LengthM: 240, DepthM: 12},
		{ID: "small", LengthM: 190, DepthM: 11},
	}
	feeder := model.Vessel{ID: "F", LengthM: 180, DraftM: 10}

	idx, err := ChooseBerth(berths, feeder, model.AllocFirstFit)
	if err != nil || berths[idx].ID != "deep-big" {
		t.Errorf("first-fit picked %v (err %v), want deep-big (first listed that fits)", idx, err)
	}
	idx, err = ChooseBerth(berths, feeder, model.AllocBestFit)
	if err != nil || berths[idx].ID != "small" {
		t.Errorf("best-fit picked %v (err %v), want small (least length surplus)", idx, err)
	}
}

func TestChooseBerthNoFitAndUnknown(t *testing.T) {
	berths := []model.Berth{{ID: "small", LengthM: 190, DepthM: 11}}
	huge := model.Vessel{ID: "H", LengthM: 300, DraftM: 14}
	for _, strategy := range model.AllocationStrategies() {
		idx, err := ChooseBerth(berths, huge, strategy)
		if err != nil || idx != -1 {
			t.Errorf("%s: idx=%d err=%v, want -1, nil", strategy, idx, err)
		}
	}
	if _, err := ChooseBerth(berths, huge, "random-fit"); err == nil {
		t.Error("expected error for unknown allocation strategy")
	}
	idx, err := ChooseBerth(nil, huge, model.AllocBestFit)
	if err != nil || idx != -1 {
		t.Errorf("no free berths: idx=%d err=%v, want -1, nil", idx, err)
	}
}

func TestBestFitTieBreaksOnDepthThenID(t *testing.T) {
	berths := []model.Berth{
		{ID: "B-deep", LengthM: 250, DepthM: 15},
		{ID: "A-shallow", LengthM: 250, DepthM: 12},
	}
	v := model.Vessel{LengthM: 200, DraftM: 10}
	idx, _ := ChooseBerth(berths, v, model.AllocBestFit)
	if berths[idx].ID != "A-shallow" {
		t.Errorf("best-fit tie picked %s, want A-shallow (smaller depth surplus)", berths[idx].ID)
	}
}

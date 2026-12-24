package report

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"

	"github.com/LlvallVeiz/port-berth-scheduling-simulator/internal/sim"
)

func f3(x float64) string { return strconv.FormatFloat(x, 'f', 3, 64) }

// WriteCallsCSV writes one row per vessel call.
func WriteCallsCSV(w io.Writer, calls []sim.Call) error {
	cw := csv.NewWriter(w)
	header := []string{"vessel_id", "berth_id", "teu_exchange", "arrival_hour",
		"berth_start_hour", "departure_hour", "waiting_hours", "service_hours",
		"turnaround_hours", "cranes_assigned", "deadline_hour", "late_hours"}
	if err := cw.Write(header); err != nil {
		return err
	}
	for _, c := range calls {
		row := []string{
			c.VesselID, c.BerthID, strconv.Itoa(c.TEUExchange),
			f3(c.ArrivalHour), f3(c.BerthStart), f3(c.DepartureHour),
			f3(c.WaitingHours), f3(c.ServiceHours), f3(c.TurnaroundH),
			strconv.Itoa(c.Cranes), f3(c.DeadlineHour), f3(c.LateHours),
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// WriteCompareCSV writes one row per policy combination.
func WriteCompareCSV(w io.Writer, rep CompareReport) error {
	cw := csv.NewWriter(w)
	header := []string{"queue_policy", "allocation_strategy", "vessels", "total_teu",
		"makespan_hours", "avg_waiting_hours", "p95_waiting_hours", "max_waiting_hours",
		"avg_turnaround_hours", "berth_occupancy", "crane_utilization",
		"throughput_teu_per_day", "late_vessels", "demurrage_cost_proxy"}
	if err := cw.Write(header); err != nil {
		return err
	}
	for _, e := range rep.Entries {
		k := e.KPIs
		row := []string{
			e.QueuePolicy, e.AllocationStrategy,
			strconv.Itoa(k.Vessels), strconv.Itoa(k.TotalTEU),
			f3(k.MakespanHours), f3(k.AvgWaitingHours), f3(k.P95WaitingHours),
			f3(k.MaxWaitingHours), f3(k.AvgTurnaroundH),
			strconv.FormatFloat(k.BerthOccupancy, 'f', 4, 64),
			strconv.FormatFloat(k.CraneUtilization, 'f', 4, 64),
			f3(k.ThroughputTEUDay), strconv.Itoa(k.LateVessels),
			strconv.FormatFloat(k.DemurrageCost, 'f', 2, 64),
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		return fmt.Errorf("write compare CSV: %w", err)
	}
	return nil
}

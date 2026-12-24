# Design

## Architecture

Standard library only, layered so each piece is testable in
isolation. Dependencies point one way: `cmd → config/report/stats →
sim → policy → model`.

```
cmd/portberth/        CLI: simulate | compare | validate
internal/model/       domain types (Vessel, Berth, CranePool, Scenario) + validation
internal/config/      strict JSON loading (unknown fields rejected) + defaults
internal/policy/      pure decision rules: queue ordering, berth choice
internal/sim/         discrete-event engine + seeded vessel generation
internal/stats/       KPI reduction + analytic checks (Little's law, sweeps)
internal/report/      JSON / CSV / Markdown renderers
examples/scenarios/   three synthetic scenarios (scheduled + stochastic)
examples/outputs/     committed outputs of the commands in the README
tools/make_preview.py matplotlib chart built from the emitted JSON
```

## The event loop

The clock never ticks in fixed steps; it jumps to the next event
(vessel arrival or departure), because nothing can change between
events. At each instant, in order:

1. **Departures** free their berth and cranes (so a ship arriving in
   the same instant another leaves does not wait).
2. **Arrivals** join the anchorage queue.
3. **Berthing pass**: waiting vessels are considered in queue-policy
   order. A vessel berths iff a free berth fits its length/draft
   (chosen by first-fit or best-fit) *and* at least `min_per_vessel`
   cranes are free. It receives `min(desired, available)` cranes,
   held until departure. Vessels that cannot berth stay queued and
   the next vessel is considered (work-conserving).

Service time is fixed at berthing:
`setup_hours + teu_exchange / effective_crane_rate`, where the
effective rate includes the interference factor. That makes every
departure time known the moment a vessel berths — no mid-service
re-planning — which keeps the engine small and exactly auditable.

Termination is guaranteed for validated scenarios: every vessel
fits at least one berth (checked in `model.Validate`), the crane
pool can serve at least one vessel, and each event either berths
or departs a vessel. A defensive error path covers unvalidated
input instead of looping forever.

## Determinism

- Stochastic fleets come from `math/rand` seeded by the scenario;
  same seed ⇒ identical fleet ⇒ `compare` runs all six policy
  combinations on *identical traffic*.
- Every ordering is total: ties break by arrival time, then vessel
  ID; best-fit ties break by depth surplus, then berth ID.
- No wall-clock, map-iteration, or concurrency nondeterminism in
  results (the one map iteration, in the berth-overlap check, only
  affects which violation is reported first, never pass/fail).

## Invariants checked by `validate`

`stats.Validate` re-derives correctness from the finished result,
independently of the engine's internal state:

- Little's law for the system and for the anchorage queue
  (exact identity for a run that starts/ends empty);
- berth occupancy and crane utilization within [0, 1];
- per-call ordering `arrival ≤ berth start < departure`, with
  waiting/turnaround consistent with the timestamps;
- no berth double-booked (interval disjointness per berth);
- crane-pool feasibility (sweep line: cranes in use never exceed
  the pool; departures at time *t* free cranes for berthings at *t*).

## Decisions and trade-offs

- **Rules, not optimization.** Queue policies + allocation
  strategies answer operational what-if questions and run in
  microseconds; a MILP/CP berth planner would be a different tool
  (see RESEARCH.md for the BAP literature).
- **Cranes assigned once, at berthing.** Real terminals reassign
  cranes mid-call. Fixing assignment keeps service times exact and
  the crane-feasibility check meaningful; dynamic reassignment is
  the most natural extension.
- **Strict scenario JSON.** Unknown fields are errors, validation
  reports *all* problems at once, and a vessel that fits no berth
  is rejected up front rather than waiting forever.
- **Reports are data, not logs.** JSON carries full per-call
  records; the preview chart and any downstream analysis consume
  the same JSON a user gets from the CLI.

## Extension points

- Head-of-line blocking queue discipline (strict FCFS fairness).
- Dynamic crane reassignment and crane travel/setup between bays.
- Continuous-quay berthing (position along a wall, not discrete
  berths) — the continuous BAP variant.
- Tidal windows for deep-draft vessels; priority classes with
  pre-emption rules.
- Multi-seed replications with confidence intervals in `compare`
  (today: one seed per run, `-seed` to sweep manually).

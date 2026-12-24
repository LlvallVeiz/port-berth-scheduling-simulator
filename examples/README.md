# Examples

Three synthetic scenarios, smallest first:

| Scenario | Traffic | Terminal | Purpose |
|---|---|---|---|
| `scenarios/small-scheduled.json` | 6 named vessels, explicit schedule | 2 berths, 4 cranes | Hand-traceable walkthrough |
| `scenarios/busy-terminal.json` | 60 vessels, seeded stochastic (seed 42) | 4 berths, 10 cranes | Main policy comparison + preview chart |
| `scenarios/congested-peak.json` | 40 vessels, seeded stochastic (seed 7) | 3 berths, 9 cranes | Peak stress test; queues form |

`outputs/` contains the committed results of running the CLI on
these scenarios, so the numbers in the README can be checked
without building anything:

- `busy-terminal-compare.{md,csv,json}` — all six policy
  combinations on identical seeded traffic
- `busy-terminal-simulate.json` — per-call record behind the
  preview Gantt (`fcfs` + `best-fit`, the scenario defaults)
- `congested-peak-compare.md` — peak-season comparison
- `small-scheduled.md` — the six-vessel walkthrough report
- `validate-busy-terminal.txt` — analytic checks (Little's law etc.)

Regenerate everything from the repository root:

```sh
go build -o portberth ./cmd/portberth
./portberth compare  -config examples/scenarios/busy-terminal.json -format md   -o examples/outputs/busy-terminal-compare.md
./portberth compare  -config examples/scenarios/busy-terminal.json -format csv  -o examples/outputs/busy-terminal-compare.csv
./portberth compare  -config examples/scenarios/busy-terminal.json -format json -o examples/outputs/busy-terminal-compare.json
./portberth simulate -config examples/scenarios/busy-terminal.json -format json -o examples/outputs/busy-terminal-simulate.json
./portberth simulate -config examples/scenarios/small-scheduled.json -format md  -o examples/outputs/small-scheduled.md
./portberth compare  -config examples/scenarios/congested-peak.json -format md   -o examples/outputs/congested-peak-compare.md
./portberth validate -config examples/scenarios/busy-terminal.json > examples/outputs/validate-busy-terminal.txt
python3 tools/make_preview.py
```

All data is synthetic — no real port, vessel, or schedule is
represented.

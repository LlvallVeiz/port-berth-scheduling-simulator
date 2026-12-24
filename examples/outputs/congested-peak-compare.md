# Policy comparison: congested-peak (seed 7)

Identical seeded traffic under every policy; only the decision rules differ.
Synthetic scenario — not a real port.

| Queue policy | Allocation | Avg wait (h) | P95 wait (h) | Max wait (h) | Avg turnaround (h) | Berth occ. | Crane util. | TEU/day | Late | Demurrage proxy |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| fcfs | first-fit | 31.55 | 57.97 | 62.51 | 49.79 | 65.4% | 68.3% | 3838.0 | 16 | 1893296.39 |
| fcfs | best-fit | 31.55 | 57.97 | 62.51 | 49.79 | 65.4% | 68.3% | 3838.0 | 16 | 1893296.39 |
| largest-first | first-fit | 41.27 | 193.51 | 289.69 | 59.92 | 59.4% | 60.5% | 3412.7 | 11 | 2476156.13 |
| largest-first | best-fit | 41.27 | 193.51 | 289.69 | 59.92 | 59.4% | 60.5% | 3412.7 | 11 | 2476156.13 |
| **earliest-deadline** | first-fit | 30.96 | 61.49 | 72.01 | 49.33 | 65.5% | 67.8% | 3817.7 | 13 | 1857643.31 |
| earliest-deadline | best-fit | 30.96 | 61.49 | 72.01 | 49.33 | 65.5% | 67.8% | 3817.7 | 13 | 1857643.31 |

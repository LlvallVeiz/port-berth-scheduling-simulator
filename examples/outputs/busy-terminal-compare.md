# Policy comparison: busy-terminal (seed 42)

Identical seeded traffic under every policy; only the decision rules differ.
Synthetic scenario — not a real port.

| Queue policy | Allocation | Avg wait (h) | P95 wait (h) | Max wait (h) | Avg turnaround (h) | Berth occ. | Crane util. | TEU/day | Late | Demurrage proxy |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| fcfs | first-fit | 12.87 | 30.20 | 43.32 | 31.87 | 61.4% | 70.2% | 4422.5 | 2 | 926730.56 |
| **fcfs** | best-fit | 11.69 | 31.39 | 35.93 | 30.65 | 62.1% | 71.2% | 4478.2 | 2 | 841997.20 |
| largest-first | first-fit | 13.71 | 68.77 | 84.85 | 32.99 | 63.5% | 71.3% | 4501.9 | 5 | 986907.63 |
| largest-first | best-fit | 12.30 | 59.85 | 126.04 | 32.30 | 67.5% | 73.0% | 4617.2 | 3 | 885417.58 |
| earliest-deadline | first-fit | 14.30 | 50.83 | 54.08 | 34.41 | 65.8% | 70.9% | 4473.4 | 0 | 1029766.55 |
| earliest-deadline | best-fit | 22.57 | 84.73 | 106.77 | 42.56 | 57.7% | 62.5% | 3945.9 | 13 | 1625370.16 |

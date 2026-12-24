# Port berth simulation: small-scheduled

Queue policy **fcfs**, allocation **first-fit**, seed 1. Synthetic scenario — not a real port.

| KPI | Value |
|---|---:|
| Vessels | 6 |
| Total TEU exchange | 4650 |
| Makespan (h) | 62.50 |
| Avg waiting at anchorage (h) | 12.13 |
| P95 waiting (h) | 25.01 |
| Max waiting (h) | 25.01 |
| Avg turnaround (h) | 32.13 |
| Berth occupancy | 96.0% |
| Crane utilization | 80.5% |
| Throughput (TEU/day) | 1785.6 |
| Late vessels | 0 |
| Demurrage cost proxy | 58240.94 |

| Vessel | Berth | TEU | Arrival (h) | Berth start (h) | Departure (h) | Wait (h) | Service (h) | Cranes | Late (h) |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| MV-Aurora | B1-deep | 750 | 0.00 | 0.00 | 16.29 | 0.00 | 16.29 | 2 | 0.00 |
| MV-Bima | B2-shallow | 500 | 1.00 | 1.00 | 21.50 | 0.00 | 20.50 | 1 | 0.00 |
| MV-Cakra | B1-deep | 1500 | 2.00 | 16.29 | 39.01 | 14.29 | 22.72 | 3 | 0.00 |
| MV-Dewi | B2-shallow | 400 | 6.00 | 21.50 | 38.00 | 15.50 | 16.50 | 1 | 0.00 |
| MV-Eka | B1-deep | 900 | 14.00 | 39.01 | 58.46 | 25.01 | 19.45 | 2 | 0.00 |
| MV-Fajar | B2-shallow | 600 | 20.00 | 38.00 | 62.50 | 18.00 | 24.50 | 1 | 0.00 |

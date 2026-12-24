# Research notes

Why this simulator is shaped the way it is, and what the literature
says about the problem it models. All scenarios in this repository
are **synthetic**: parameter values are plausible for a mid-size
container terminal, but no real port's data is used and no result
here describes a real terminal.

## The problem: berth allocation + quay crane assignment

A container terminal must decide, for every arriving vessel, *where*
it berths and *how many quay cranes* work it. These two decisions
interact: berthing a small feeder on the only deep-water berth can
force a large vessel to wait at anchorage, and assigning extra
cranes to one ship speeds it up while starving its neighbours. The
combined problem is known as the Berth Allocation Problem (BAP),
often studied together with Quay Crane Assignment/Scheduling.

Bierwirth & Meisel's survey is the standard entry point: it
classifies BAP variants by berth layout (discrete vs continuous),
arrival pattern, and handling-time assumptions, and reviews the
solution methods used for each. This simulator implements the
*discrete* variant (a fixed set of berths with length/depth limits)
with handling time derived from TEU exchange and assigned cranes,
and evaluates *dispatching rules* (queue policies) rather than
solving an optimization model — the right tool for "what happens if
we run the terminal this way?" questions.

- Bierwirth, C. & Meisel, F. (2010). "A survey of berth allocation
  and quay crane scheduling problems in container terminals."
  *European Journal of Operational Research*, 202(3), 615–627.
  doi:10.1016/j.ejor.2009.05.031

## Why waiting time is the headline KPI

Imai, Nishimura & Papadimitriou study berth allocation with the
objective of minimizing total vessel waiting/service time, including
the variant where berths are treated as continuous quay space. The
framing matters for this project: shipping lines experience a
terminal largely through anchorage waiting and turnaround, and
waiting is what demurrage-style cost proxies attach to. That is why
the KPI set here leads with average / P95 / maximum waiting, reports
lateness against per-vessel deadlines separately, and only then
looks at asset utilization (berth occupancy, crane utilization) and
throughput.

- Imai, A., Nishimura, E. & Papadimitriou, S. (2005). "Berth
  allocation with service priority." *Transportation Research
  Part E: Logistics and Transportation Review*, 41(5), 437–457.
  doi:10.1016/j.tre.2004.04.002

## Analytic check: Little's law

The `validate` subcommand checks Little's law, L = λW: the
time-averaged number of vessels in the system equals the arrival
rate times the mean time in system (and the same identity for the
anchorage queue alone, Lq = λWq). For a simulation that starts and
ends empty this is an exact accounting identity, so it is a strong
engine-correctness check that needs no ground-truth data: any
deviation means a vessel was lost, duplicated, or mis-timestamped.

- Little, J. D. C. (1961). "A proof for the queuing formula:
  L = λW." *Operations Research*, 9(3), 383–387.
  doi:10.1287/opre.9.3.383

## Industry context

UNCTAD's annual *Review of Maritime Transport* is the reference
source for global port/traffic context (container throughput,
connectivity, waiting-time trends). It is cited here as background
reading for why berth productivity and vessel waiting matter
commercially; no figure from it is used as a model parameter.

- UNCTAD, *Review of Maritime Transport* (annual).
  https://unctad.org/topic/transport-and-trade-logistics/review-of-maritime-transport

## Modelling choices and their limits

- **Discrete berths, not continuous quay.** Real terminals often
  berth ships anywhere along a quay wall. Discrete berths with
  length/depth limits are the classic BAP simplification and make
  first-fit vs best-fit allocation meaningful.
- **Crane interference as a single factor.** Effective rate =
  cranes × productivity × (1 − factor·(cranes−1)), floored at half.
  Real interference depends on bay layout and crane spacing; the
  factor is a scenario knob, not a measured constant.
- **Desired cranes ≈ 1 per 500 TEU**, clamped to scenario min/max.
  A transparent rule of thumb so experiments are explainable.
- **Work-conserving queue.** A vessel that cannot berth (no fitting
  free berth, or too few free cranes) does not block later vessels
  that can. Strict head-of-line blocking would be a different —
  also defensible — operating policy; it is noted as an extension
  point in DESIGN.md.
- **No tides, weather, yard/truck constraints, or crane travel.**
  Service time is setup + TEU / effective crane rate. Anything
  landside of the quay crane is out of scope.
- **Demurrage is a proxy**: total waiting hours × a per-hour rate.
  Real demurrage depends on charter parties and laytime terms.
- **Stochastic traffic is exponential-interarrival / uniform-size**
  with a fixed seed. That gives reproducible policy comparisons on
  identical traffic; it is not a fitted arrival model for any port.

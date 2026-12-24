#!/usr/bin/env python3
"""Build assets/preview.png from real simulator output.

Reads the JSON the Go CLI emits (never hand-typed numbers):
  examples/outputs/busy-terminal-simulate.json  -> berth Gantt
  examples/outputs/busy-terminal-compare.json   -> policy comparison

Regenerate the inputs first, e.g.:
  go run ./cmd/portberth simulate -config examples/scenarios/busy-terminal.json \
      -format json -o examples/outputs/busy-terminal-simulate.json
  go run ./cmd/portberth compare -config examples/scenarios/busy-terminal.json \
      -format json -o examples/outputs/busy-terminal-compare.json
Then: python3 tools/make_preview.py
"""
import json
from pathlib import Path

import matplotlib

matplotlib.use("Agg")
import matplotlib.pyplot as plt
import numpy as np
from matplotlib.colors import Normalize

ROOT = Path(__file__).resolve().parent.parent
SIM = ROOT / "examples" / "outputs" / "busy-terminal-simulate.json"
COMPARE = ROOT / "examples" / "outputs" / "busy-terminal-compare.json"
OUT = ROOT / "assets" / "preview.png"

NAVY = "#14324f"
TEAL = "#1b9aaa"
ORANGE = "#ef6f53"


def main() -> None:
    sim = json.loads(SIM.read_text())
    compare = json.loads(COMPARE.read_text())
    calls = sim["calls"]
    kpis = sim["kpis"]
    berths = sorted({c["berth_id"] for c in calls})

    fig, (ax_gantt, ax_bars) = plt.subplots(
        1, 2, figsize=(13, 5.6), gridspec_kw={"width_ratios": [1.55, 1]}
    )
    fig.patch.set_facecolor("white")

    # --- Left: berth occupancy Gantt, coloured by anchorage wait ---
    waits = np.array([c["waiting_hours"] for c in calls])
    norm = Normalize(vmin=0, vmax=max(waits.max(), 1))
    cmap = plt.get_cmap("viridis_r")
    for row, berth in enumerate(berths):
        for c in calls:
            if c["berth_id"] != berth:
                continue
            ax_gantt.barh(
                row,
                c["departure_hour"] - c["berth_start_hour"],
                left=c["berth_start_hour"],
                height=0.58,
                color=cmap(norm(c["waiting_hours"])),
                edgecolor="white",
                linewidth=0.4,
            )
    ax_gantt.set_yticks(range(len(berths)), [f"Berth {b}" for b in berths])
    ax_gantt.invert_yaxis()
    ax_gantt.set_xlabel("Simulation time (hours)")
    ax_gantt.set_title(
        f"Berth occupancy — {sim['scenario_name']} "
        f"({sim['queue_policy']} + {sim['allocation_strategy']}, seed {sim['seed']})\n"
        f"{kpis['vessels']} vessels, {kpis['total_teu']:,} TEU, "
        f"avg wait {kpis['avg_waiting_hours']:.1f} h, "
        f"occupancy {kpis['berth_occupancy'] * 100:.0f}%",
        color=NAVY, fontsize=11, loc="left",
    )
    ax_gantt.grid(axis="x", alpha=0.25)
    ax_gantt.set_axisbelow(True)
    for spine in ("top", "right"):
        ax_gantt.spines[spine].set_visible(False)
    sm = plt.cm.ScalarMappable(norm=norm, cmap=cmap)
    cbar = fig.colorbar(sm, ax=ax_gantt, shrink=0.85, pad=0.02)
    cbar.set_label("Anchorage waiting before berthing (h)", fontsize=9)

    # --- Right: average waiting by policy combination ---
    policies = ["fcfs", "largest-first", "earliest-deadline"]
    labels = ["FCFS", "Largest\nfirst", "Earliest\ndeadline"]
    allocs = [("first-fit", TEAL), ("best-fit", ORANGE)]
    lookup = {(e["queue_policy"], e["allocation_strategy"]): e["kpis"]
              for e in compare["entries"]}
    x = np.arange(len(policies))
    width = 0.38
    for i, (alloc, colour) in enumerate(allocs):
        values = [lookup[(p, alloc)]["avg_waiting_hours"] for p in policies]
        bars = ax_bars.bar(x + (i - 0.5) * width, values, width,
                           label=alloc, color=colour, edgecolor="white")
        for bar, v in zip(bars, values):
            ax_bars.annotate(f"{v:.1f}", (bar.get_x() + bar.get_width() / 2, v),
                             ha="center", va="bottom", fontsize=9, color=NAVY)
    ax_bars.set_xticks(x, labels)
    ax_bars.set_ylabel("Average anchorage waiting (h)")
    ax_bars.set_title("Same seeded traffic, six policy combinations",
                      color=NAVY, fontsize=11, loc="left")
    ax_bars.set_ylim(0, max(e["kpis"]["avg_waiting_hours"]
                            for e in compare["entries"]) * 1.18)
    ax_bars.grid(axis="y", alpha=0.25)
    ax_bars.set_axisbelow(True)
    for spine in ("top", "right"):
        ax_bars.spines[spine].set_visible(False)
    ax_bars.legend(title="Berth allocation", frameon=False, fontsize=9)

    fig.suptitle("Port Berth Scheduling Simulator — synthetic scenario, not a real port",
                 color=NAVY, fontsize=13, fontweight="bold", x=0.015, ha="left")
    fig.tight_layout(rect=(0, 0, 1, 0.93))
    OUT.parent.mkdir(parents=True, exist_ok=True)
    fig.savefig(OUT, dpi=150)
    print(f"wrote {OUT} from {SIM.name} + {COMPARE.name}")


if __name__ == "__main__":
    main()

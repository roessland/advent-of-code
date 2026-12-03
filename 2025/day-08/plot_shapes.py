"""Plots Part 2 solve time against problem size for several spreads of boxes.

The dashed line is c * n * log2(n), with c fitted to the points of day08aiopt.
"""
import math
import os
import re
import statistics
import subprocess
import sys
from collections import defaultdict

import matplotlib.pyplot as plt

LINE = re.compile(r"^BenchmarkShapes/(\w+)/(\w+)/part2/(\d+)-\d+\s+\d+\s+([\d.]+) ns/op")
SHAPES = ["uniform", "clusters", "flat", "twoFar", "coreOutliers"]
COLOR = {"day08aisimple": "tab:orange", "day08ai": "tab:blue", "day08aisimd": "tab:green", "day08aiopt": "tab:purple"}

out = subprocess.run(
    ["go", "test", "-run", "^$", "-bench", "^BenchmarkShapes", "-benchtime", "3x", "-count", "3", "./agree"],
    check=True, capture_output=True, text=True, env={**os.environ, "GOEXPERIMENT": "simd"},
).stdout

runs = defaultdict(lambda: defaultdict(list))
for line in out.splitlines():
    m = LINE.match(line)
    if m:
        shape, impl, n, ns = m.groups()
        runs[(shape, impl)][int(n)].append(float(ns))

fig, axes = plt.subplots(2, 3, figsize=(14, 8), sharey=True)
for ax, shape in zip(axes.flat, SHAPES):
    for impl in COLOR:
        by_n = runs.get((shape, impl))
        if not by_n:
            continue
        ns = sorted(by_n)
        ms = [statistics.median(by_n[n]) / 1e6 for n in ns]
        ax.plot(ns, ms, marker="o", color=COLOR[impl], label=impl)
        if impl == "day08aiopt":
            c = statistics.median(m / (n * math.log2(n)) for n, m in zip(ns, ms))
            ax.plot(ns, [c * n * math.log2(n) for n in ns], linestyle="--", color="black", label="c n log2 n (fit)")
    ax.set_xscale("log")
    ax.set_yscale("log")
    ax.set_title(shape)
    ax.set_xlabel("boxes")
    ax.grid(True, which="both", alpha=0.3)
axes[0][0].set_ylabel("Part 2 time (ms)")
axes[1][0].set_ylabel("Part 2 time (ms)")
axes[1][2].axis("off")
handles, labels = axes[0][0].get_legend_handles_labels()
axes[1][2].legend(handles, labels, loc="center", fontsize=12)
fig.suptitle("AoC 2025 day 8, Part 2: solve time by spread of the boxes")
fig.tight_layout()
fig.savefig(sys.argv[1] if len(sys.argv) > 1 else "shapes.png", dpi=130)

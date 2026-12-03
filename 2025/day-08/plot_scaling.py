import os
import re
import statistics
import subprocess
import sys
from collections import defaultdict

import matplotlib.pyplot as plt

LINE = re.compile(r"^BenchmarkScaling/(\w+)/(part\d)/(\d+)-\d+\s+\d+\s+([\d.]+) ns/op")

out = subprocess.run(
    ["go", "test", "-run", "^$", "-bench", "^BenchmarkScaling", "-count", "3", "./agree"],
    check=True, capture_output=True, text=True, env={**os.environ, "GOEXPERIMENT": "simd"},
).stdout

runs = defaultdict(lambda: defaultdict(list))
for line in out.splitlines():
    m = LINE.match(line)
    if m:
        version, part, n, ns = m.groups()
        runs[(version, part)][int(n)].append(float(ns))

fig, ax = plt.subplots(figsize=(9, 6))
color = {"day08": "tab:red", "day08aisimple": "tab:orange", "day08ai": "tab:blue", "day08aisimd": "tab:green", "day08aiopt": "tab:purple"}
marker = {"part1": "o", "part2": "s"}
for (version, part), by_n in sorted(runs.items()):
    ns = sorted(by_n)
    ms = [statistics.median(by_n[n]) / 1e6 for n in ns]
    ax.plot(ns, ms, marker=marker[part], color=color[version], linestyle="-" if part == "part2" else "--", label=f"{version} {part}")

ax.axhline(0.5, color="gray", linestyle=":", linewidth=1)
ax.text(0.01, 0.5, "0.5 ms", va="bottom", color="gray", transform=ax.get_yaxis_transform())
ax.set_xscale("log")
ax.set_yscale("log")
ax.set_xlabel("problem size (boxes)")
ax.set_ylabel("time to solve (ms)")
ax.set_title("AoC 2025 day 8: solve time, uniform random input")
ax.grid(True, which="both", alpha=0.3)
ax.legend(ncol=2)
fig.tight_layout()
fig.savefig(sys.argv[1] if len(sys.argv) > 1 else "scaling.png", dpi=150)

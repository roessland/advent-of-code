"""Prints speedup per 1000 characters of code for every implementation.

Characters are counted in the gofmt-formatted source, without comments, blank
lines and leading indentation. An implementation that falls back to another
one is charged for the code of that one too. The reference is charged without
its input reading.
"""
import os
import re
import statistics
import subprocess

SIMPLE = "day08aisimple/day08aisimple.go"
IMPLS = {
    "day08": ["day08/day08.go"],
    "day08aisimple": [SIMPLE],
    "day08aiopt": ["day08aiopt/day08aiopt.go"],
    "day08ai": ["day08ai/day08ai.go", SIMPLE],
    "day08aisimd": ["day08aisimd/day08aisimd.go", SIMPLE],
}


def chars(path):
    src = open(path).read()
    src = re.sub(r"//go:embed.*\nvar InputFS.*\n", "", src)
    src = re.sub(r"func ReadInput.*?\n}\n", "", src, flags=re.S)
    src = re.sub(r'\t"(embed|github.com/roessland/advent-of-code/2025/aocutil)"\n', "", src)
    total = 0
    for line in src.splitlines():
        line = line.strip()
        if line and not line.startswith("//"):
            total += len(line)
    return total


def main():
    out = subprocess.run(
        ["go", "test", "-run", "^$", "-bench", "PuzzleInput", "-count", "3", "./agree"],
        capture_output=True, text=True, check=True, env={**os.environ, "GOEXPERIMENT": "simd"},
    ).stdout
    times = {}
    for m in re.finditer(r"PuzzleInput/(\w+)/(part\d)-\d+\s+\d+\s+([\d.]+) ns/op", out):
        times.setdefault((m.group(1), m.group(2)), []).append(float(m.group(3)))
    med = {k: statistics.median(v) for k, v in times.items()}

    print(f"{'impl':14s} {'chars':>6s} {'own':>6s} | {'P1 us':>9s} {'P2 us':>9s} | {'P1 x':>6s} {'P2 x':>6s} | {'P1 x/kchar':>10s} {'P2 x/kchar':>10s} {'mean':>6s}")
    for name, files in IMPLS.items():
        total = sum(chars(f) for f in files)
        own = chars(files[0])
        p1, p2 = med[(name, "part1")], med[(name, "part2")]
        s1, s2 = med[("day08", "part1")] / p1, med[("day08", "part2")] / p2
        k1, k2 = s1 / total * 1000, s2 / total * 1000
        print(f"{name:14s} {total:6d} {own:6d} | {p1/1000:9.1f} {p2/1000:9.1f} | {s1:6.0f} {s2:6.0f} | {k1:10.1f} {k2:10.1f} {(k1+k2)/2:6.1f}")


if __name__ == "__main__":
    main()

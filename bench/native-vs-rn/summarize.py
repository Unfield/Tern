#!/usr/bin/env python3
"""summarize.py ios|android reads the raw results of run-ios.sh or
run-android.sh (results/<platform>/*.jsonl) and writes:

  results/<platform>-samples.csv   every sample: app, metric, value
  results/<platform>-summary.json  per app and metric: n, median, p90, p95, min, max
  results/<platform>-tables.md     the tables for docs/native-vs-react-native.md
"""
import csv
import glob
import json
import math
import os
import re
import sys

APPS = {
    "land.tern.spike.nativetodo": "Tern Native",
    "land.tern.bench.rntodo": "React Native",
}

here = os.path.dirname(os.path.abspath(__file__))
platform = sys.argv[1]
raw = os.path.join(here, "results", platform)
samples = []  # (app, metric, value)


def add(app, metric, value):
    if value is None:
        return
    samples.append((app, metric, float(value)))


def lines(path):
    with open(path) as f:
        for line in f:
            line = line.strip()
            if line.startswith("{"):
                try:
                    yield json.loads(line)
                except json.JSONDecodeError:
                    pass


def total(status):
    m = re.search(r"(\d+) insgesamt", status or "")
    return int(m.group(1)) if m else None


def ticked(status):
    m = re.search(r"(\d+) ✓", status or "")
    return int(m.group(1)) if m else None


def chars(status):
    m = re.search(r"(\d+) Zeichen", status or "")
    return int(m.group(1)) if m else None


def classify(e):
    """The kind of step an input event was, from the status line before and after."""
    b, a = e.get("before", ""), e.get("after", "")
    if "insgesamt" in b and "Zeichen" in a:
        return "open rows"
    if "insgesamt" in b and "insgesamt" in a:
        return "delete todo" if total(a) < total(b) else "tick todo"
    if "Zeichen" in b and "Zeichen" in a:
        if chars(a) != chars(b):
            return "type"
        if ticked(a) != ticked(b):
            return "tick row"
    return None


def drawn_ms(s):
    """am's "Fully drawn" time, as +1s234ms or +345ms."""
    m = re.match(r"(?:(\d+)s)?(\d+)ms", s or "")
    return int(m.group(1) or 0) * 1000 + int(m.group(2)) if m else None


def gfxinfo(path):
    s = open(path).read()
    out = {}
    for key, pat in [
        ("frames", r"Total frames rendered: (\d+)"),
        ("janky", r"Janky frames: (\d+)"),
        ("p50", r"50th percentile: (\d+)ms"),
        ("p90", r"90th percentile: (\d+)ms"),
        ("p95", r"95th percentile: (\d+)ms"),
        ("p99", r"99th percentile: (\d+)ms"),
    ]:
        m = re.search(pat, s)
        out[key] = int(m.group(1)) if m else None
    return out


for path in glob.glob(os.path.join(raw, "cold-*.jsonl")):
    for r in lines(path):
        app, label = r["app"], r["label"]
        p = r.get("probe") or {}
        if platform.startswith("ios"):
            add(app, f"start {label}: frame since process start (ms)", p.get("frame_since_start_ms"))
            add(app, f"start {label}: launch command to frame (ms)", r.get("launch_to_frame_ms"))
            if label == "default":
                add(app, "memory idle 3 s after start (MB footprint)", r.get("footprint_mb"))
        else:
            add(app, f"start {label}: am start TotalTime (ms)", r.get("total_time_ms"))
            add(app, f"start {label}: Fully drawn (ms)", drawn_ms(r.get("fully_drawn")))
            add(app, f"start {label}: frame since process start (ms)", p.get("draw_since_start_ms"))
            if label == "default":
                add(app, "memory idle 3 s after start (MB PSS)", (r.get("meminfo") or {}).get("pss_mb"))
                add(app, "memory idle 3 s after start (MB RSS)", (r.get("meminfo") or {}).get("rss_mb"))

scroll = {}
for path in glob.glob(os.path.join(raw, "scenario-*.jsonl")):
    app = None
    typed_cpu = []
    for e in lines(path):
        app = e.get("app", app)
        ev = e.get("event")
        if ev in ("tap", "type", "key") and "result" not in e:
            kind = classify(e)
            if kind == "type" and "cpu_ms" in e:
                typed_cpu.append(e["cpu_ms"])
            if kind:
                if platform.startswith("ios"):
                    add(app, f"{kind}: input to commit (ms)", e.get("commit_ms"))
                    add(app, f"{kind}: input to frame (ms)", e.get("frame_ms"))
                else:
                    add(app, f"{kind}: input to drawn frame (ms)", e.get("draw_ms"))
        elif ev == "scroll":
            s = scroll.setdefault(app, {"frames": 0, "dropped": 0, "blank": 0, "cpu": 0.0, "wall": 0.0, "sessions": 0})
            s["frames"] += e["frames"]
            s["dropped"] += e["dropped"]
            s["blank"] += e["blank_frames"]
            s["cpu"] += e["cpu_ms"]
            s["wall"] += e["wall_ms"]
            s["sessions"] += 1
            add(app, "scroll: worst frame interval (ms)", e["worst_ms"])
            add(app, "scroll: dropped frames per flick", e["dropped"])
            add(app, "scroll: frames with rows missing per flick", e["blank_frames"])
            add(app, "scroll: CPU per flick (% of one core)", 100 * e["cpu_ms"] / e["wall_ms"])
        elif ev == "memory" and platform.startswith("ios"):
            if e["when"] == "screen rows":
                add(app, "memory 1000 rows open (MB footprint)", e["footprint_mb"])
            elif e["when"] == "after bench":
                add(app, "memory after the bench (MB footprint)", e["footprint_mb"])
        elif ev == "meminfo":
            if e["when"] == "rows open":
                add(app, "memory 1000 rows open (MB PSS)", e["pss_mb"])
                add(app, "memory 1000 rows open (MB RSS)", e["rss_mb"])
            elif e["when"] == "after bench":
                add(app, "memory after the bench (MB PSS)", e["pss_mb"])
                add(app, "memory after the bench (MB RSS)", e["rss_mb"])
        elif ev == "scroll_cpu":
            add(app, "scroll: CPU over the 10 flicks (% of one core)", 100 * e["cpu_ms"] / e["wall_ms"])
    if app and len(typed_cpu) > 1:
        add(app, "typing: CPU time per keystroke (ms)", (typed_cpu[-1] - typed_cpu[0]) / (len(typed_cpu) - 1))
    gfx = path + ".gfxinfo"
    if app and os.path.exists(gfx):
        g = gfxinfo(gfx)
        add(app, "scroll (gfxinfo): frames rendered", g["frames"])
        add(app, "scroll (gfxinfo): janky frames", g["janky"])
        if g["frames"]:
            add(app, "scroll (gfxinfo): janky frames (%)", 100 * g["janky"] / g["frames"])
        add(app, "scroll (gfxinfo): frame time p90 (ms)", g["p90"])
        add(app, "scroll (gfxinfo): frame time p99 (ms)", g["p99"])

for app, s in scroll.items():
    add(app, "scroll: frames scrolled (all flicks, all runs)", s["frames"])
    add(app, "scroll: dropped frames (all flicks, all runs)", s["dropped"])
    add(app, "scroll: frames with rows missing (all flicks, all runs)", s["blank"])

build = os.path.join(here, "results", f"{platform}-build.json")
if os.path.exists(build):
    b = json.load(open(build))
    for k, v in b.get("build_s", {}).items():
        who, what = k.split("_", 1)
        add("land.tern.spike.nativetodo" if who == "tern" else "land.tern.bench.rntodo", f"build {what.replace('_', ' ')} (s)", v)
    for who, sz in b["size"].items():
        app = "land.tern.spike.nativetodo" if who == "tern" else "land.tern.bench.rntodo"
        for k, v in sz.items():
            add(app, f"size {k.replace('_kb', '')} (MB)", v / 1024)

devloop = os.path.join(here, "results", f"{platform}-devloop.jsonl")
if os.path.exists(devloop):
    for e in lines(devloop):
        add(e["app"], "dev loop: save to visible (ms)", e["ms"])


def pct(xs, p):
    xs = sorted(xs)
    if not xs:
        return None
    k = max(0, math.ceil(p / 100 * len(xs)) - 1)
    return xs[k]


summary = {}
for app, metric, v in samples:
    summary.setdefault(metric, {}).setdefault(app, []).append(v)
out = {}
for metric, per in summary.items():
    out[metric] = {}
    for app, xs in per.items():
        out[metric][APPS.get(app, app)] = {
            "n": len(xs),
            "median": pct(xs, 50),
            "p90": pct(xs, 90),
            "p95": pct(xs, 95),
            "min": min(xs),
            "max": max(xs),
        }

with open(os.path.join(here, "results", f"{platform}-samples.csv"), "w", newline="") as f:
    w = csv.writer(f)
    w.writerow(["app", "metric", "value"])
    for app, metric, v in samples:
        w.writerow([APPS.get(app, app), metric, round(v, 3)])
with open(os.path.join(here, "results", f"{platform}-summary.json"), "w") as f:
    json.dump(out, f, indent=2, ensure_ascii=False, sort_keys=True)


def fmt(x):
    if x is None:
        return "–"
    return f"{x:.0f}" if abs(x) >= 100 else f"{x:.1f}" if abs(x) >= 10 else f"{x:.2f}"


md = []
md.append("| Metric | Tern Native median | p90 | p95 | n | React Native median | p90 | p95 | n |")
md.append("|---|---|---|---|---|---|---|---|---|")
for metric in sorted(out):
    row = [metric]
    for name in ("Tern Native", "React Native"):
        s = out[metric].get(name)
        row += [fmt(s["median"]), fmt(s["p90"]), fmt(s["p95"]), str(s["n"])] if s else ["–"] * 4
    md.append("| " + " | ".join(row) + " |")
with open(os.path.join(here, "results", f"{platform}-tables.md"), "w") as f:
    f.write("\n".join(md) + "\n")
print("\n".join(md))

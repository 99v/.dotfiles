#!/usr/bin/env python3
import json, os, subprocess

STATE_FILE = "/tmp/waybar_cpu_prev.json"

def read_stat():
    res = {}
    with open("/proc/stat") as f:
        for line in f:
            if line.startswith("cpu"):
                parts = line.split()
                name = parts[0]
                vals = list(map(int, parts[1:8]))
                idle = vals[3] + vals[4]
                total = sum(vals)
                res[name] = (idle, total)
    return res

def get_temp():
    try:
        with open("/proc/acpi/ibm/thermal") as f:
            t = f.read().split()[1]
            return f"{t}°C"
    except Exception:
        return "N/A"

def get_freq():
    freqs = []
    for p in os.listdir("/sys/devices/system/cpu"):
        if p.startswith("cpu") and p[3:].isdigit():
            fp = f"/sys/devices/system/cpu/{p}/cpufreq/scaling_cur_freq"
            if os.path.exists(fp):
                with open(fp) as f:
                    freqs.append(int(f.read().strip()))
    return f"{(sum(freqs)/len(freqs))/1e6:.2f} GHz" if freqs else ""

def get_loadavg():
    try:
        with open("/proc/loadavg") as f:
            p = f.read().split()
            return f"{p[0]} {p[1]}"
    except Exception:
        return ""

def get_top_procs(ncpu):
    try:
        out = subprocess.check_output(
            ["ps", "-eo", "pcpu,comm", "--sort=-pcpu", "--no-headers"],
            text=True
        ).splitlines()
        lines = []
        for l in out:
            p = l.strip().split(None, 1)
            if len(p) == 2 and p[1] not in ("ps", "cpu-tooltip.py"):
                pct = float(p[0]) / ncpu
                lines.append(f'<span color="#7aa2f7">{pct:>5.1f}%</span>  {p[1][:20]}')
                if len(lines) == 4:
                    break
        return "\n".join(lines)
    except Exception:
        return ""

def colorize(pct):
    if pct >= 75:
        return "#f7768e"
    if pct >= 40:
        return "#e0af68"
    return "#9ece6a"

def make_bar(pct, width=8):
    filled = max(0, min(width, round(pct * width / 100)))
    col = colorize(pct)
    return f'<span color="{col}">{"█" * filled}</span><span color="#414868">{"░" * (width - filled)}</span>'

cur = read_stat()
prev = {}
if os.path.exists(STATE_FILE):
    try:
        with open(STATE_FILE) as f:
            prev = json.load(f)
    except Exception:
        pass

with open(STATE_FILE, "w") as f:
    json.dump(cur, f)

usages = {}
for k, (idle, total) in cur.items():
    if k in prev:
        p_idle, p_total = prev[k]
        dt = total - p_total
        di = idle - p_idle
        usages[k] = round(100 * (dt - di) / dt) if dt > 0 else 0
    else:
        usages[k] = 0

total_pct = usages.get("cpu", 0)
cores = sorted([k for k in usages if k != "cpu"], key=lambda x: int(x[3:]))
ncpu = len(cores) or 1
half = (ncpu + 1) // 2

rows = [
    f'<span color="#7dcfff">ALL</span> {make_bar(total_pct, 16)} <span color="{colorize(total_pct)}">{total_pct:>3}%</span>  <span color="#bb9af7">{get_temp()}</span>  <span color="#7aa2f7">{get_freq()}</span>'
]
sep = '<span color="#414868">' + "─" * 45 + "</span>"
rows.append(sep)

for i in range(half):
    c1 = cores[i]
    u1 = usages[c1]
    left = f'<span color="#565f89">C{i:02d}</span> {make_bar(u1)} <span color="{colorize(u1)}">{u1:>3}%</span>'
    if i + half < ncpu:
        c2 = cores[i + half]
        u2 = usages[c2]
        right = f'<span color="#565f89">C{i+half:02d}</span> {make_bar(u2)} <span color="{colorize(u2)}">{u2:>3}%</span>'
        rows.append(f"{left}   {right}")
    else:
        rows.append(left)

rows.append(sep)
rows.append(f'<span color="#565f89">TOP CPU (load {get_loadavg()})</span>')
rows.append(get_top_procs(ncpu))

tooltip = "<tt>" + "\n".join(rows) + "</tt>"

cls = "critical" if total_pct >= 85 else ("warning" if total_pct >= 60 else "normal")
print(json.dumps({
    "text": f" {total_pct}%",
    "tooltip": tooltip,
    "class": cls
}, ensure_ascii=False))

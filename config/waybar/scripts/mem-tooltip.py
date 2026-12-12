#!/usr/bin/env python3
import json, subprocess

def read_meminfo():
    info = {}
    with open("/proc/meminfo") as f:
        for line in f:
            k, v = line.split(":", 1)
            info[k] = int(v.strip().split()[0]) * 1024
    return info

def fmt_bytes(b):
    gib = b / (1024 ** 3)
    if gib >= 1.0:
        return f"{gib:.1f} GiB"
    return f"{b / (1024 ** 2):.0f} MiB"

def colorize(pct):
    if pct >= 85:
        return "#f7768e"
    if pct >= 65:
        return "#e0af68"
    return "#9ece6a"

def make_bar(pct, width=16):
    filled = max(0, min(width, round(pct * width / 100)))
    col = colorize(pct)
    return f"<span color=\"{col}\">{'█' * filled}</span><span color=\"#414868\">{'░' * (width - filled)}</span>"

def get_top_procs():
    try:
        out = subprocess.check_output(
            ["ps", "-eo", "rss,comm", "--sort=-rss", "--no-headers"],
            text=True
        ).splitlines()[:4]
        lines = []
        for l in out:
            p = l.strip().split(None, 1)
            if len(p) == 2:
                rss = int(p[0]) * 1024
                lines.append(f"<span color=\"#7aa2f7\">{fmt_bytes(rss):>8}</span>  {p[1][:20]}")
        return "\n".join(lines)
    except Exception:
        return ""

m = read_meminfo()
mem_total = m.get("MemTotal", 1)
mem_avail = m.get("MemAvailable", 0)
mem_used = max(0, mem_total - mem_avail)
mem_pct = round(mem_used * 100 / mem_total)

cached = m.get("Cached", 0) + m.get("Buffers", 0) + m.get("SReclaimable", 0)

swap_total = m.get("SwapTotal", 0)
swap_free = m.get("SwapFree", 0)
swap_used = max(0, swap_total - swap_free)
swap_pct = round(swap_used * 100 / swap_total) if swap_total > 0 else 0

rows = [
    f"<span color=\"#7dcfff\">RAM </span> {make_bar(mem_pct)} <span color=\"{colorize(mem_pct)}\">{mem_pct:>3}%</span>  <span color=\"#cfc9c2\">{fmt_bytes(mem_used)} / {fmt_bytes(mem_total)}</span>",
]
if swap_total > 0:
    rows.append(
        f"<span color=\"#bb9af7\">SWAP</span> {make_bar(swap_pct)} <span color=\"{colorize(swap_pct)}\">{swap_pct:>3}%</span>  <span color=\"#cfc9c2\">{fmt_bytes(swap_used)} / {fmt_bytes(swap_total)}</span>"
    )

rows.append(f"<span color=\"#565f89\">Cache/Buffers:</span> <span color=\"#cfc9c2\">{fmt_bytes(cached)}</span>")

sep = "<span color=\"#414868\">" + "─" * 44 + "</span>"
top = get_top_procs()

tooltip = "<tt>" + "\n".join(rows) + f"\n{sep}\n<span color=\"#565f89\">TOP MEMORY (RSS)</span>\n{top}</tt>"

cls = "critical" if mem_pct >= 85 else ("warning" if mem_pct >= 70 else "normal")
print(json.dumps({
    "text": f" {mem_pct}%",
    "tooltip": tooltip,
    "class": cls
}, ensure_ascii=False))

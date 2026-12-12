#!/usr/bin/env python3
import glob, json, os

def read_int(path):
    try:
        with open(path) as f:
            return int(f.read().strip())
    except Exception:
        return None

def read_str(path):
    try:
        with open(path) as f:
            return f.read().strip()
    except Exception:
        return ""

def colorize(pct, charging=False):
    if charging:
        return "#7dcfff"
    if pct <= 15:
        return "#f7768e"
    if pct <= 35:
        return "#e0af68"
    return "#9ece6a"

def make_bar(pct, charging=False, width=16):
    filled = max(0, min(width, round(pct * width / 100)))
    col = colorize(pct, charging)
    '<span color="#414868">' + "-" * 44 + '</span>',

bats = sorted(glob.glob("/sys/class/power_supply/BAT*"))
if not bats:
    print(json.dumps({"text": " AC", "tooltip": "No battery"}))
    raise SystemExit(0)

bat = bats[0]
cap = read_int(f"{bat}/capacity") or 0
status = read_str(f"{bat}/status") or "Unknown"

power_uw = read_int(f"{bat}/power_now")
volt_uv = read_int(f"{bat}/voltage_now")
curr_ua = read_int(f"{bat}/current_now")
if power_uw is None and volt_uv and curr_ua:
    power_uw = (volt_uv * curr_ua) // 1_000_000

watts = (power_uw / 1e6) if power_uw else 0.0
volts = (volt_uv / 1e6) if volt_uv else 0.0

e_now = read_int(f"{bat}/energy_now")
e_full = read_int(f"{bat}/energy_full")
e_design = read_int(f"{bat}/energy_full_design")
if e_now is None:
    c_now = read_int(f"{bat}/charge_now")
    c_full = read_int(f"{bat}/charge_full")
    c_design = read_int(f"{bat}/charge_full_design")
    if c_now and volt_uv:
        e_now = (c_now * volt_uv) // 1_000_000
        e_full = (c_full * volt_uv) // 1_000_000 if c_full else None
        e_design = (c_design * volt_uv) // 1_000_000 if c_design else None

cycles = read_int(f"{bat}/cycle_count")
health = round(e_full * 100 / e_design) if (e_full and e_design and e_design > 0) else None

time_str = ""
if power_uw and power_uw > 100_000 and e_now is not None:
    if status == "Discharging":
        hrs = e_now / power_uw
        h, m = int(hrs), int((hrs - int(hrs)) * 60)
        time_str = f"{h}h {m:02d}m left"
    elif status == "Charging" and e_full and e_full > e_now:
        hrs = (e_full - e_now) / power_uw
        h, m = int(hrs), int((hrs - int(hrs)) * 60)
        time_str = f"{h}h {m:02d}m to full"

is_charging = status == "Charging"
icons = ["", "", "", "", ""]
icon = "" if is_charging else ("" if status in ("Full", "Not charging") else icons[min(4, cap // 20)])

rows = [
    f'<span color="#7dcfff">BAT</span> {make_bar(cap, is_charging)} <span color="{colorize(cap, is_charging)}">{cap:>3}%</span>  <span color="#bb9af7">{status}</span>',
    '<span color="#414868">' + "-" * 44 + '</span>',
    f'<span color="#565f89">Power  :</span> <span color="#e0af68">{watts:.2f} W</span>' + (f'  <span color="#7aa2f7">({time_str})</span>' if time_str else ""),
    f'<span color="#565f89">Voltage:</span> <span color="#cfc9c2">{volts:.2f} V</span>' + (f'   <span color="#565f89">Energy:</span> <span color="#cfc9c2">{e_now/1e6:.1f}/{e_full/1e6:.1f} Wh</span>' if (e_now and e_full) else ""),
]

extra = []
if health is not None:
    h_col = "#9ece6a" if health >= 80 else ("#e0af68" if health >= 65 else "#f7768e")
    extra.append(f'<span color="#565f89">Health :</span> <span color="{h_col}">{health}%</span>')
if cycles is not None and cycles > 0:
    extra.append(f'<span color="#565f89">Cycles :</span> <span color="#cfc9c2">{cycles}</span>')
if extra:
    rows.append("   ".join(extra))

cls = "charging" if is_charging else ("critical" if cap <= 15 else ("warning" if cap <= 35 else "normal"))
print(json.dumps({
    "text": f"{icon} {cap}%",
    "tooltip": "<tt>" + "\n".join(rows) + "</tt>",
    "class": cls
}, ensure_ascii=False))

#!/usr/bin/env python3
import json, re, subprocess

def run(cmd):
    try:
        return subprocess.check_output(cmd, text=True, stderr=subprocess.DEVNULL)
    except Exception:
        return ""

def get_vol(target):
    out = run(["wpctl", "get-volume", target])
    m = re.search(r"Volume:\s*([\d.]+)", out)
    vol = round(float(m.group(1)) * 100) if m else 0
    muted = "[MUTED]" in out
    return vol, muted

def get_name(target):
    out = run(["wpctl", "inspect", target])
    for key in ("node.nick", "node.description", "device.description"):
        m = re.search(rf'{key}\s*=\s*"([^"]+)"', out)
        if m:
            return m.group(1)
    return "Default Audio"

def colorize(vol, muted):
    if muted:
        return "#565f89"
    if vol > 100:
        return "#f7768e"
    if vol >= 70:
        return "#e0af68"
    return "#9ece6a"

def make_bar(vol, muted, width=16):
    capped = min(100, vol)
    filled = max(0, min(width, round(capped * width / 100)))
    col = colorize(vol, muted)
    b_on = "\u2588" * filled
    b_off = "\u2591" * (width - filled)
    return f'<span color="{col}">{b_on}</span><span color="#414868">{b_off}</span>'

s_vol, s_mute = get_vol("@DEFAULT_AUDIO_SINK@")
m_vol, m_mute = get_vol("@DEFAULT_AUDIO_SOURCE@")
s_name = get_name("@DEFAULT_AUDIO_SINK@")
m_name = get_name("@DEFAULT_AUDIO_SOURCE@")

sep = '<span color="#414868">' + "-" * 44 + '</span>'

if s_mute:
    icon = "\uf026"
    text = f"{icon} mute"
    cls = "muted"
    s_status = '<span color="#f7768e">MUTED</span>'
else:
    icons = ["\uf026", "\uf027", "\uf028"]
    icon = icons[0] if s_vol == 0 else (icons[1] if s_vol < 50 else icons[2])
    text = f"{icon} {s_vol}%"
    cls = "boost" if s_vol > 100 else "normal"
    s_status = f'<span color="{colorize(s_vol, False)}">{s_vol:>3}%</span>'

m_status = '<span color="#f7768e">MUTED</span>' if m_mute else f'<span color="#9ece6a">{m_vol}% (LIVE)</span>'

rows = [
    f'<span color="#7dcfff">OUT</span> {make_bar(s_vol, s_mute)} {s_status}',
    f'<span color="#565f89">Dev:</span> <span color="#bb9af7">{s_name[:38]}</span>',
    sep,
    f'<span color="#565f89">MIC:</span> {m_status}  <span color="#cfc9c2">{m_name[:24]}</span>'
]

print(json.dumps({
    "text": text,
    "tooltip": "<tt>" + "\n".join(rows) + "</tt>",
    "class": cls
}, ensure_ascii=False))

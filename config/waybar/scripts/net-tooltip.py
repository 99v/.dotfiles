#!/usr/bin/env python3
import json, re, subprocess

def run(cmd):
    try:
        return subprocess.check_output(cmd, text=True, stderr=subprocess.DEVNULL)
    except Exception:
        return ""

def colorize_sig(pct):
    if pct >= 70:
        return "#9ece6a"
    if pct >= 40:
        return "#e0af68"
    return "#f7768e"

def make_bar(pct, width=14):
    filled = max(0, min(width, round(pct * width / 100)))
    col = colorize_sig(pct)
    b_on = "\u2588" * filled
    b_off = "\u2591" * (width - filled)
    return f'<span color="{col}">{b_on}</span><span color="#414868">{b_off}</span>'

route_out = run(["ip", "-4", "route", "show", "default"])
m_dev = re.search(r"dev\s+(\S+)", route_out)
m_gw = re.search(r"via\s+(\S+)", route_out)

iface = m_dev.group(1) if m_dev else ""
gw = m_gw.group(1) if m_gw else "none"

ip_addr = "none"
if iface:
    addr_out = run(["ip", "-4", "-o", "addr", "show", "dev", iface])
    m_ip = re.search(r"inet\s+(\S+)", addr_out)
    if m_ip:
        ip_addr = m_ip.group(1)

vpns = []
all_ifaces = run(["ip", "-4", "-o", "addr", "show"]).splitlines()
for line in all_ifaces:
    parts = line.split()
    if len(parts) >= 4:
        name = parts[1]
        if name.startswith(("wg", "tun", "tap", "ppp", "tailscale", "vortix")):
            vpns.append(f"{name} ({parts[3]})")

sep = '<span color="#414868">' + "-" * 42 + '</span>'

if not iface:
    print(json.dumps({
        "text": "\uf071",
        "tooltip": f'<tt><span color="#f7768e"><b>OFFLINE</b></span>\n{sep}\n<span color="#565f89">No default route</span></tt>',
        "class": "disconnected"
    }, ensure_ascii=False))
    raise SystemExit(0)

iw_out = run(["iw", "dev", iface, "link"])
is_wifi = "Connected to" in iw_out

rows = []
if is_wifi:
    m_ssid = re.search(r"SSID:\s*(.+)", iw_out)
    m_sig = re.search(r"signal:\s*(-?\d+)\s*dBm", iw_out)
    m_freq = re.search(r"freq:\s*(\d+)", iw_out)
    m_rx = re.search(r"rx bitrate:\s*([\d.]+\s*\S+)", iw_out)

    ssid = m_ssid.group(1).strip() if m_ssid else "Wi-Fi"
    dbm = int(m_sig.group(1)) if m_sig else -70
    pct = max(0, min(100, 2 * (dbm + 100)))
    freq_mhz = int(m_freq.group(1)) if m_freq else 0
    band = "5 GHz" if freq_mhz >= 4900 else ("2.4 GHz" if freq_mhz > 0 else "")
    rate = m_rx.group(1) if m_rx else ""

    rows.append(f'<span color="#7dcfff">WIFI</span> {make_bar(pct)} <span color="{colorize_sig(pct)}">{pct:>3}%</span>  <span color="#bb9af7">{ssid}</span>')
    rows.append(sep)
    rows.append(f'<span color="#565f89">Signal :</span> <span color="#cfc9c2">{dbm} dBm</span>  <span color="#7aa2f7">{band}</span>  <span color="#565f89">{rate}</span>')
    icon = "\uf1eb"
    cls = "wifi"
else:
    rows.append(f'<span color="#7dcfff">ETH </span> <span color="#9ece6a"><b>CONNECTED</b></span>  <span color="#bb9af7">{iface}</span>')
    rows.append(sep)
    icon = "\uf0c1"
    cls = "ethernet"

rows.append(f'<span color="#565f89">Iface  :</span> <span color="#cfc9c2">{iface}</span>  <span color="#7aa2f7">{ip_addr}</span>')
rows.append(f'<span color="#565f89">Gateway:</span> <span color="#cfc9c2">{gw}</span>')

if vpns:
    rows.append(f'<span color="#565f89">Tunnel :</span> <span color="#9ece6a">{", ".join(vpns)}</span>')

print(json.dumps({
    "text": icon,
    "tooltip": "<tt>" + "\n".join(rows) + "</tt>",
    "class": cls
}, ensure_ascii=False))

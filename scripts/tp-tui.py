#!/usr/bin/env python3
import curses, os, re, subprocess, time
from pathlib import Path

REPO = Path(__file__).resolve().parent.parent
C_SRC = REPO / "nixos/hosts/scripts/trackpoint-smooth.c"
THIN_NIX = REPO / "nixos/hosts/thin/default.nix"
SWAY_CFG = REPO / "config/sway/config"
TMP_BIN = "/tmp/tp-tui-bin"

COMMON_TAIL = [
    ("deadzone",   "Deadzone",        0.00,  0.00,  3.00,  0.10,  0.50, False),
    ("y-ratio",    "Y-Axis Ratio",    1.00,  0.50,  2.00,  0.05,  0.20, False),
    ("sway-accel", "Sway Libinput",  -0.50, -1.00,  1.00,  0.05,  0.20, False),
]

PARAMS_V1 = [
    ("hz",       "Frequency (Hz)",  250,   60,  500,   10,   50, True),
    ("alpha",    "EMA Smoothing",  0.30, 0.05, 1.00, 0.02, 0.10, False),
    ("base",     "Base Speed",     3.15, 0.50, 6.00, 0.10, 0.50, False),
    ("slope",    "Accel Slope",    0.45, 0.00, 3.00, 0.05, 0.25, False),
    ("power",    "Curve Power",    0.98, 0.30, 2.50, 0.05, 0.20, False),
    ("max-gain", "Max Gain Clamp",  9.1,  2.0, 25.0,  0.5,  2.0, False),
] + COMMON_TAIL

PARAMS_V2 = [
    ("hz",         "Frequency (Hz)",    250,    60,   500,    10,    50, True),
    ("sens",       "Sensitivity",  175,    40,   255,     5,    20, True),
    ("speed",      "Speed",        135,    30,   255,     5,    20, True),
    ("min-cutoff", "1E Min Cutoff",    1.10,  0.20,  6.00,  0.10,  0.50, False),
    ("beta",       "1E Speed Beta",   0.008, 0.000, 0.050, 0.002, 0.010, False),
    ("curve",      "Response Curve",     1.30,  0.50,  2.50,  0.05,  0.20, False),
] + COMMON_TAIL

PRESETS_V1 = {
    "1": ("v1 Active",    dict(hz=250, alpha=0.30, base=3.15, slope=0.45, power=0.98, **{"max-gain":9.1, "deadzone":0.0, "y-ratio":1.00, "sway-accel":-0.50})),
    "2": ("v1 Balanced",  dict(hz=250, alpha=0.41, base=2.50, slope=0.98, power=0.88, **{"max-gain":12.0, "deadzone":0.0, "y-ratio":1.15, "sway-accel":-0.65})),
    "3": ("v1 Flat",      dict(hz=250, alpha=0.40, base=2.40, slope=0.08, power=1.00, **{"max-gain":4.0, "deadzone":0.0, "y-ratio":1.15, "sway-accel":-0.75})),
    "4": ("v1 Precision", dict(hz=250, alpha=0.30, base=1.80, slope=0.35, power=0.75, **{"max-gain":6.2, "deadzone":0.0, "y-ratio":1.15, "sway-accel":-0.75})),
}

PRESETS_V2 = {
    "1": ("1E Balanced",   dict(hz=250, sens=175, speed=135, **{"min-cutoff":1.10, "beta":0.008}, curve=1.30, deadzone=0.0, **{"y-ratio":1.12, "sway-accel":-0.60})),
    "2": ("1E Anti-Stair", dict(hz=250, sens=190, speed=145, **{"min-cutoff":0.65, "beta":0.012}, curve=1.25, deadzone=0.0, **{"y-ratio":1.12, "sway-accel":-0.70})),
    "3": ("1E Snappy",     dict(hz=250, sens=180, speed=140, **{"min-cutoff":1.80, "beta":0.015}, curve=1.35, deadzone=0.0, **{"y-ratio":1.12, "sway-accel":-0.55})),
    "4": ("1E Sniper",     dict(hz=250, sens=145, speed=115, **{"min-cutoff":0.55, "beta":0.005}, curve=1.45, deadzone=0.0, **{"y-ratio":1.10, "sway-accel":-0.70})),
}

def load_current():
    vals = {k: d for k, _, d, *_ in (PARAMS_V1 + PARAMS_V2)}
    engine = "v1"
    if THIN_NIX.exists():
        txt = THIN_NIX.read_text()
        if "--engine v2" in txt: engine = "v2"
        for k in vals:
            if k == "sway-accel": continue
            m = re.search(rf"--{k}\s+([0-9.]+)", txt)
            if m: vals[k] = int(float(m.group(1))) if k in ("hz", "sens", "speed") else float(m.group(1))
    if SWAY_CFG.exists():
        m = re.search(r'input "6127:24585:Elan_TrackPoint_Smooth"\s*\{[^}]*pointer_accel\s+([-0-9.]+)', SWAY_CFG.read_text())
        if m: vals["sway-accel"] = float(m.group(1))
    return engine, vals

def build_flags(engine, vals):
    if engine == "v1":
        return (f"--engine v1 --hz {int(vals['hz'])} --alpha {vals['alpha']:.2f} --base {vals['base']:.2f} "
                f"--slope {vals['slope']:.2f} --power {vals['power']:.2f} --max-gain {vals['max-gain']:.1f} "
                f"--deadzone {vals['deadzone']:.2f} --y-ratio {vals['y-ratio']:.2f}")
    return (f"--engine v2 --hz {int(vals['hz'])} --sens {int(vals['sens'])} --speed {int(vals['speed'])} "
            f"--min-cutoff {vals['min-cutoff']:.2f} --beta {vals['beta']:.4f} --curve {vals['curve']:.2f} "
            f"--deadzone {vals['deadzone']:.2f} --y-ratio {vals['y-ratio']:.2f}")

def apply_live(engine, vals):
    subprocess.run(["sudo", "systemctl", "stop", "trackpoint-smooth"], stderr=subprocess.DEVNULL)
    subprocess.run(["sudo", "pkill", "-9", "-x", "tp-tui-bin"], stderr=subprocess.DEVNULL)
    cmd = ["sudo", TMP_BIN] + build_flags(engine, vals).split()
    subprocess.Popen(cmd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    time.sleep(0.20)
    subprocess.run([
        "swaymsg", "-q",
        f'input "6127:24585:Elan_TrackPoint_Smooth" pointer_accel {vals["sway-accel"]:.2f}; input "6127:24585:Elan_TrackPoint_Smooth" accel_profile flat'
    ], stderr=subprocess.DEVNULL)

def save_to_repo(engine, vals):
    flags = build_flags(engine, vals)
    if THIN_NIX.exists():
        t = THIN_NIX.read_text()
        t = re.sub(r'(--(?:engine\s+v[12]\s+)?--hz\s+\d+[^";]*)', flags, t, count=1)
        THIN_NIX.write_text(t)
    if SWAY_CFG.exists():
        s = SWAY_CFG.read_text()
        s = re.sub(r'(input "6127:24585:Elan_TrackPoint_Smooth"\s*\{[^}]*pointer_accel\s+)([-0-9.]+)', rf"\g<1>{vals['sway-accel']:.2f}", s, count=1)
        SWAY_CFG.write_text(s)

def safe_addstr(win, y, x, text, attr=0):
    h, w = win.getmaxyx()
    if 0 <= y < h and x < w:
        try: win.addstr(y, x, text[:max(0, w - x - 1)], attr)
        except curses.error: pass

def prompt_value(stdscr, label, current, vmin, vmax, is_int):
    h, w = stdscr.getmaxyx()
    safe_addstr(stdscr, h - 2, 2, " " * max(0, w - 4), 0)
    prompt = f"Enter {label} [{vmin}..{vmax}] (cur {current}): "
    safe_addstr(stdscr, h - 2, 2, prompt, curses.A_BOLD)
    curses.echo(); curses.curs_set(1); stdscr.refresh()
    try:
        raw = stdscr.getstr(h - 2, min(w - 12, 2 + len(prompt)), 16).decode("utf-8", errors="ignore").strip()
        if not raw: return None
        val = max(vmin, min(vmax, int(float(raw)) if is_int else float(raw.replace(",", "."))))
        return val if is_int else round(val, 4)
    except Exception: return None
    finally: curses.noecho(); curses.curs_set(0)

def main(stdscr):
    curses.curs_set(0); stdscr.keypad(True)
    if hasattr(curses, "set_escdelay"): curses.set_escdelay(25)
    curses.use_default_colors()
    curses.init_pair(1, curses.COLOR_CYAN, -1); curses.init_pair(2, curses.COLOR_GREEN, -1); curses.init_pair(3, curses.COLOR_YELLOW, -1)
    subprocess.run(["gcc", "-O2", str(C_SRC), "-lm", "-o", TMP_BIN], check=True)
    saved_eng, saved = load_current()
    engine, vals = saved_eng, dict(saved)
    idx, dirty = 0, False
    status = f"Active engine: {engine.upper()} (press 'a' to switch v1/v2)"
    apply_live(engine, vals)
    try:
        while True:
            params = PARAMS_V1 if engine == "v1" else PARAMS_V2
            presets = PRESETS_V1 if engine == "v1" else PRESETS_V2
            idx %= len(params)
            eng_title = "v1: Impulse EMA" if engine == "v1" else "v2: Velocity + 1-Euro"
            stdscr.erase()
            safe_addstr(stdscr, 1, 2, f"Elan TrackPoint Unified Tuner  [{eng_title}]", curses.A_BOLD | curses.color_pair(1))
            safe_addstr(stdscr, 2, 2, "a: switch v1/v2 | j/k: select | h/l: step (H/L: fast) | e: type | Bksp: reset item", curses.A_DIM)
            safe_addstr(stdscr, 3, 2, "Enter: apply | 1-4: presets | r: reset | s: save to nix/sway | q: quit", curses.A_DIM)
            for i, (key, label, _, vmin, vmax, step, big, is_int) in enumerate(params):
                v = vals[key]; ratio = max(0.0, min(1.0, (v - vmin) / (vmax - vmin)))
                bar = "#" * int(round(ratio * 24)) + "-" * (24 - int(round(ratio * 24)))
                v_str = f"{int(v):4d}" if is_int else (f"{v:6.3f}" if key == "beta" else f"{v:6.2f}")
                safe_addstr(stdscr, 5 + i, 2, f" {label:<18} [{bar}] {v_str} ", curses.A_REVERSE | curses.A_BOLD if i == idx else 0)
            p_bar = "  ".join(f"[{k}] {v[0]}" for k, v in presets.items())
            safe_addstr(stdscr, 16, 2, f"Presets: {p_bar}", curses.color_pair(3))
            safe_addstr(stdscr, 18, 2, f"Status: {status}", curses.color_pair(3 if dirty else 2))
            stdscr.refresh()
            ch = stdscr.getch()
            if ch in (-1, curses.KEY_RESIZE): continue
            key, label, _, vmin, vmax, step, big, is_int = params[idx]
            if ch in (ord("q"), ord("Q"), 27): break
            elif ch in (ord("a"), ord("A")):
                engine = "v2" if engine == "v1" else "v1"
                apply_live(engine, vals); dirty = False
                status = f"Switched architecture -> {engine.upper()}!"
            elif ch in (curses.KEY_UP, ord("k"), ord("K")): idx = (idx - 1) % len(params)
            elif ch in (curses.KEY_DOWN, ord("j"), ord("J")): idx = (idx + 1) % len(params)
            elif ch in (curses.KEY_LEFT, ord("h"), curses.KEY_SLEFT, ord("H")):
                nv = max(vmin, vals[key] - (big if ch in (curses.KEY_SLEFT, ord("H")) else step))
                vals[key] = int(round(nv)) if is_int else round(nv, 4); dirty = True; status = f"Pending: {label} = {vals[key]}"
            elif ch in (curses.KEY_RIGHT, ord("l"), curses.KEY_SRIGHT, ord("L")):
                nv = min(vmax, vals[key] + (big if ch in (curses.KEY_SRIGHT, ord("L")) else step))
                vals[key] = int(round(nv)) if is_int else round(nv, 4); dirty = True; status = f"Pending: {label} = {vals[key]}"
            elif ch in (ord("e"), ord("E")):
                nv = prompt_value(stdscr, label, vals[key], vmin, vmax, is_int)
                if nv is not None: vals[key] = nv; dirty = True; status = f"Pending: {label} = {vals[key]}"
            elif ch in (10, 13, curses.KEY_ENTER): apply_live(engine, vals); dirty = False; status = f"Applied {engine.upper()} live!"
            elif 49 <= ch <= 52 and chr(ch) in presets:
                pname, pvals = presets[chr(ch)]; vals.update(pvals); apply_live(engine, vals); dirty = False; status = f"Preset: {pname}"
            elif ch in (curses.KEY_BACKSPACE, 127, 8): vals[key] = saved[key]; dirty = True; status = f"Reset {label} -> {vals[key]}"
            elif ch in (ord("r"), ord("R")): engine = saved_eng; vals = dict(saved); apply_live(engine, vals); dirty = False; status = "Reset to saved"
            elif ch in (ord("s"), ord("S")):
                if dirty: apply_live(engine, vals); dirty = False
                save_to_repo(engine, vals); saved_eng = engine; saved = dict(vals); status = f"Saved {engine.upper()} to thin/default.nix & sway!"
    finally:
        subprocess.run(["sudo", "pkill", "-9", "-x", "tp-tui-bin"], stderr=subprocess.DEVNULL)
        if os.path.exists(TMP_BIN): os.remove(TMP_BIN)
        subprocess.run(["sudo", "systemctl", "start", "trackpoint-smooth"], stderr=subprocess.DEVNULL)

if __name__ == "__main__":
    curses.wrapper(main)

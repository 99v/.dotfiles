#!/usr/bin/env python3
import curses, os, re, subprocess, time
from pathlib import Path

REPO = Path(__file__).resolve().parent.parent
C_SRC = REPO / "nixos/hosts/scripts/trackpoint-smooth.c"
THIN_NIX = REPO / "nixos/hosts/thin/default.nix"
SWAY_CFG = REPO / "config/sway/config"
TMP_BIN = "/tmp/tp-smooth-tui"

PARAMS = [
    ("hz",         "Frequency (Hz)",    250,   30, 1000,   10,   50, True),
    ("alpha",      "EMA Smoothing",    0.42, 0.01, 1.00, 0.02, 0.10, False),
    ("base",       "Base Speed",       3.10, 0.05, 10.0, 0.10, 0.50, False),
    ("slope",      "Accel Slope",      0.45, 0.00, 5.00, 0.05, 0.25, False),
    ("power",      "Curve Power",      1.00, 0.10, 3.00, 0.05, 0.20, False),
    ("max-gain",   "Max Gain Clamp",   9.50, 1.00, 50.0, 0.50, 2.50, False),
    ("deadzone",   "Deadzone",         0.00, 0.00, 5.00, 0.10, 0.50, False),
    ("y-ratio",    "Y-Axis Ratio",     1.15, 0.20, 3.00, 0.05, 0.20, False),
    ("sway-accel", "Sway Libinput",   -0.55,-1.00, 1.00, 0.05, 0.20, False),
]

PRESETS = {
    "1": ("Active (Default)",   dict(hz=250, alpha=0.42, base=3.10, slope=0.45, power=1.00, **{"max-gain":9.5},  deadzone=0.0, **{"y-ratio":1.15, "sway-accel":-0.55})),
    "2": ("Balanced (Gold)",    dict(hz=250, alpha=0.41, base=2.50, slope=0.98, power=0.88, **{"max-gain":12.0}, deadzone=0.0, **{"y-ratio":1.15, "sway-accel":-0.65})),
    "3": ("Nearly Flat",        dict(hz=250, alpha=0.40, base=2.40, slope=0.08, power=1.00, **{"max-gain":4.0},  deadzone=0.0, **{"y-ratio":1.15, "sway-accel":-0.75})),
    "4": ("High Responsive",    dict(hz=250, alpha=0.48, base=2.80, slope=1.15, power=0.90, **{"max-gain":14.0}, deadzone=0.0, **{"y-ratio":1.15, "sway-accel":-0.55})),
    "5": ("Pixel Precision",    dict(hz=250, alpha=0.30, base=1.80, slope=0.35, power=0.75, **{"max-gain":6.2},  deadzone=0.0, **{"y-ratio":1.15, "sway-accel":-0.75})),
}

def load_current():
    vals = {k: d for k, _, d, *_ in PARAMS}
    if THIN_NIX.exists():
        txt = THIN_NIX.read_text()
        for k in vals:
            if k == "sway-accel": continue
            m = re.search(rf"--{k}\s+([0-9.]+)", txt)
            if m: vals[k] = int(float(m.group(1))) if k == "hz" else float(m.group(1))
    if SWAY_CFG.exists():
        m = re.search(r'input "6127:24585:Elan_TrackPoint_Smooth"\s*\{[^}]*pointer_accel\s+([-0-9.]+)', SWAY_CFG.read_text())
        if m: vals["sway-accel"] = float(m.group(1))
    return vals

def apply_live(vals):
    subprocess.run(["sudo", "pkill", "-9", "-x", "tp-smooth-tui"], stderr=subprocess.DEVNULL)
    cmd = [
        "sudo", TMP_BIN,
        "--hz", str(int(vals["hz"])),
        "--alpha", f"{vals['alpha']:.2f}",
        "--base", f"{vals['base']:.2f}",
        "--slope", f"{vals['slope']:.2f}",
        "--power", f"{vals['power']:.2f}",
        "--max-gain", f"{vals['max-gain']:.1f}",
        "--deadzone", f"{vals['deadzone']:.2f}",
        "--y-ratio", f"{vals['y-ratio']:.2f}",
    ]
    subprocess.Popen(cmd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    time.sleep(0.20)
    subprocess.run([
        "swaymsg", "-q",
        f'input "6127:24585:Elan_TrackPoint_Smooth" pointer_accel {vals["sway-accel"]:.2f}; input "6127:24585:Elan_TrackPoint_Smooth" accel_profile flat'
    ], stderr=subprocess.DEVNULL)

def save_to_repo(vals):
    flags = (f"--hz {int(vals['hz'])} --alpha {vals['alpha']:.2f} --base {vals['base']:.2f} "
             f"--slope {vals['slope']:.2f} --power {vals['power']:.2f} --max-gain {vals['max-gain']:.1f} "
             f"--deadzone {vals['deadzone']:.2f} --y-ratio {vals['y-ratio']:.2f}")
    if THIN_NIX.exists():
        t = THIN_NIX.read_text()
        t = re.sub(r'(--hz\s+\d+[^";]*)', flags, t, count=1)
        THIN_NIX.write_text(t)
    if SWAY_CFG.exists():
        s = SWAY_CFG.read_text()
        s = re.sub(
            r'(input "6127:24585:Elan_TrackPoint_Smooth"\s*\{[^}]*pointer_accel\s+)([-0-9.]+)',
            rf"\g<1>{vals['sway-accel']:.2f}", s, count=1
        )
        SWAY_CFG.write_text(s)


PARAM_HELP = {
    "hz": [
        "Частота вывода (uinput):",
        "Сколько раз в секунду микрошаги",
        "отправляются в Wayland.",
        "240-250 Гц = тик каждые 4 мс",
        "(кратно 60 Гц экрану X390).",
        "Выше = плавнее, но лишний",
        "оверхед; ниже 120 = лесенка.",
    ],
    "alpha": [
        "Инерция / сглаживание (EMA):",
        "Доля пути за 1 тик (0.01..1.0).",
        "< 0.25: тягучий, мягкий ход,",
        "  гасит дрожание пальца.",
        "0.38-0.48: баланс плавности",
        "  и мгновенной остановки.",
        "1.00: ноль инерции (сухой ход).",
    ],
    "base": [
        "Нижняя граница скорости:",
        "Множитель на слабом старте.",
        "Выше = легче страгивать",
        "курсор легким касанием.",
        "ВНИМАНИЕ: выше ~3.8-4.2 (при",
        "Sway -0.55) вернется проскок",
        "через 1 пиксель на наводке!",
    ],
    "slope": [
        "Линейный разгон от усилия:",
        "gain = base + slope * mag^power.",
        "0.00: полностью плоская",
        "  скорость (не зависит от силы).",
        "0.30-0.50: мягкий подхват.",
        "> 1.00: резкий разгон на",
        "  сильном давлении пальцем.",
    ],
    "power": [
        "Форма кривой разгона:",
        "Степень в формуле ускорения.",
        "1.00: строго линейный рост.",
        "< 1.00 (0.75): быстрый старт",
        "  и пологий спокойный верх.",
        "> 1.00 (1.30): медленный старт",
        "  и резкий рывок в конце.",
    ],
    "max-gain": [
        "Потолок множителя (Clamp):",
        "Жесткий ограничитель сверху.",
        "Не дает курсору улетать за",
        "край экрана при резком ударе",
        "или сильном нажатии.",
        "4-6: жесткий контроль.",
        "12-25: свободный размах.",
    ],
    "deadzone": [
        "Мертвая зона датчика:",
        "Отсекает тики с магнитудой",
        "меньше порога (mag <= dz).",
        "0.00: реагирует на все (1 пкс).",
        "1.10: убирает фантомный",
        "  дрейф курсора в покое, но",
        "  съедает самые слабые касания.",
    ],
    "y-ratio": [
        "Баланс вертикальной оси Y:",
        "Множитель для движения вверх-",
        "вниз относительно влево-вправо.",
        "1.00: 1:1 как отдает датчик.",
        "1.15-1.25: компенсирует",
        "  широкий экран 16:9 (тянуть",
        "  вверх-вниз становится легче).",
    ],
    "sway-accel": [
        "Множитель libinput в Sway:",
        "Диапазон [-1.00 .. 1.00] (flat).",
        "В common-laptop.nix задан +1,",
        "поэтому здесь нужен минус.",
        "-0.75: 1 тик = строго 1 пкс.",
        "-0.55: быстрее на ~35%.",
        "Выше 0: грубые скачки пкс.",
    ],
}

def draw_help_panel(win, key, val):
    h, w = win.getmaxyx()
    start_x = 56
    if w <= start_x + 18:
        return
    box_w = min(40, w - start_x - 2)
    lines = PARAM_HELP.get(key, [])
    safe_addstr(win, 4, start_x, "+" + "-" * (box_w - 2) + "+", curses.color_pair(1))
    title = f" Info: {key} ({val}) "
    safe_addstr(win, 4, start_x + 2, title[:box_w - 4], curses.A_BOLD | curses.color_pair(1))
    for row in range(11):
        y = 5 + row
        text = lines[row] if row < len(lines) else ""
        padded = f" {text:<{box_w - 3}}"[:box_w - 2]
        safe_addstr(win, y, start_x, "|", curses.color_pair(1))
        safe_addstr(win, y, start_x + 1, padded, curses.A_BOLD if row == 0 else 0)
        safe_addstr(win, y, start_x + box_w - 1, "|", curses.color_pair(1))
    safe_addstr(win, 16, start_x, "+" + "-" * (box_w - 2) + "+", curses.color_pair(1))

def safe_addstr(win, y, x, text, attr=0):
    h, w = win.getmaxyx()
    if 0 <= y < h and x < w:
        try:
            win.addstr(y, x, text[:max(0, w - x - 1)], attr)
        except curses.error:
            pass

def prompt_value(stdscr, label, current, vmin, vmax, is_int):
    h, w = stdscr.getmaxyx()
    safe_addstr(stdscr, h - 2, 2, " " * max(0, w - 4), 0)
    prompt = f"Enter {label} [{vmin}..{vmax}] (cur {current}): "
    safe_addstr(stdscr, h - 2, 2, prompt, curses.A_BOLD)
    curses.echo()
    curses.curs_set(1)
    stdscr.refresh()
    try:
        raw = stdscr.getstr(h - 2, min(w - 12, 2 + len(prompt)), 16).decode("utf-8", errors="ignore").strip()
        if not raw:
            return None
        val = int(float(raw)) if is_int else float(raw.replace(",", "."))
        val = max(vmin, min(vmax, val))
        return val if is_int else round(val, 2)
    except Exception:
        return None
    finally:
        curses.noecho()
        curses.curs_set(0)

def main(stdscr):
    curses.curs_set(0)
    stdscr.keypad(True)
    if hasattr(curses, "set_escdelay"):
        curses.set_escdelay(25)
    curses.use_default_colors()
    curses.init_pair(1, curses.COLOR_CYAN, -1)
    curses.init_pair(2, curses.COLOR_GREEN, -1)
    curses.init_pair(3, curses.COLOR_YELLOW, -1)

    subprocess.run(["gcc", "-O2", str(C_SRC), "-lm", "-o", TMP_BIN], check=True)
    subprocess.run(["sudo", "systemctl", "stop", "trackpoint-smooth"], stderr=subprocess.DEVNULL)

    vals = load_current()
    idx = 0
    dirty = False
    status = "Live mode active (systemd service paused)"
    apply_live(vals)

    try:
        while True:
            stdscr.erase()
            safe_addstr(stdscr, 1, 2, "Elan TrackPoint Live Tuner (thin)", curses.A_BOLD | curses.color_pair(1))
            safe_addstr(stdscr, 2, 2, "j/k or Up/Down: select | h/l or Left/Right: adjust (H/L: fast) | e: type | Bksp: reset item", curses.A_DIM)
            safe_addstr(stdscr, 3, 2, "Enter: apply live | 1-5: presets | r: reset | s: save to repo | q: quit", curses.A_DIM)

            for i, (key, label, _, vmin, vmax, step, big, is_int) in enumerate(PARAMS):
                y = 5 + i
                sel = (i == idx)
                v = vals[key]
                ratio = max(0.0, min(1.0, (v - vmin) / (vmax - vmin)))
                bar_w = 24
                filled = int(round(ratio * bar_w))
                bar = "#" * filled + "-" * (bar_w - filled)
                v_str = f"{int(v):4d}" if is_int else f"{v:6.2f}"
                attr = curses.A_REVERSE | curses.A_BOLD if sel else 0
                safe_addstr(stdscr, y, 2, f" {label:<18} [{bar}] {v_str} ", attr)

            cur_key = PARAMS[idx][0]
            draw_help_panel(stdscr, cur_key, vals[cur_key])
            safe_addstr(stdscr, 17, 2, "Presets: [1] Active  [2] Balanced  [3] Flat  [4] HighResp  [5] Precision", curses.color_pair(3))
            st_color = curses.color_pair(3) | curses.A_BOLD if dirty else curses.color_pair(2)
            safe_addstr(stdscr, 19, 2, f"Status: {status}", st_color)
            stdscr.refresh()

            try:
                ch = stdscr.getch()
            except KeyboardInterrupt:
                break
            if ch == -1 or ch == curses.KEY_RESIZE:
                continue

            key, label, _, vmin, vmax, step, big, is_int = PARAMS[idx]

            if ch in (ord("q"), ord("Q"), 27):
                break
            elif ch in (curses.KEY_UP, ord("k"), ord("K")):
                idx = (idx - 1) % len(PARAMS)
            elif ch in (curses.KEY_DOWN, ord("j"), ord("J")):
                idx = (idx + 1) % len(PARAMS)
            elif ch in (curses.KEY_LEFT, ord("h"), curses.KEY_SLEFT, ord("H")):
                delta = big if ch in (curses.KEY_SLEFT, ord("H")) else step
                nv = max(vmin, vals[key] - delta)
                vals[key] = int(round(nv)) if is_int else round(nv, 2)
                dirty = True
                status = f"Pending: {label} = {vals[key]} (press Enter to apply)"
            elif ch in (curses.KEY_RIGHT, ord("l"), curses.KEY_SRIGHT, ord("L")):
                delta = big if ch in (curses.KEY_SRIGHT, ord("L")) else step
                nv = min(vmax, vals[key] + delta)
                vals[key] = int(round(nv)) if is_int else round(nv, 2)
                dirty = True
                status = f"Pending: {label} = {vals[key]} (press Enter to apply)"
            elif ch in (ord("e"), ord("E")):
                nv = prompt_value(stdscr, label, vals[key], vmin, vmax, is_int)
                if nv is not None:
                    vals[key] = nv
                    dirty = True
                    status = f"Pending: {label} = {vals[key]} (press Enter to apply)"
            elif ch in (10, 13, curses.KEY_ENTER):
                apply_live(vals)
                dirty = False
                status = "Applied live! Test TrackPoint now."
            elif 49 <= ch <= 53 and chr(ch) in PRESETS:
                pname, pvals = PRESETS[chr(ch)]
                vals.update(pvals)
                apply_live(vals)
                dirty = False
                status = f"Applied preset: {pname}"
            elif ch in (curses.KEY_BACKSPACE, 127, 8):
                saved = load_current()
                vals[key] = saved[key]
                dirty = True
                status = f"Reset {label} -> {vals[key]} (press Enter to apply)"
            elif ch in (ord("r"), ord("R")):
                vals = load_current()
                apply_live(vals)
                dirty = False
                status = "Reset & applied saved nix/sway values"
            elif ch in (ord("s"), ord("S")):
                if dirty:
                    apply_live(vals)
                    dirty = False
                save_to_repo(vals)
                status = "Saved to nixos/hosts/thin/default.nix & config/sway/config!"
    finally:
        subprocess.run(["sudo", "pkill", "-9", "-x", "tp-smooth-tui"], stderr=subprocess.DEVNULL)
        if os.path.exists(TMP_BIN):
            os.remove(TMP_BIN)
        subprocess.run(["sudo", "systemctl", "start", "trackpoint-smooth"], stderr=subprocess.DEVNULL)

if __name__ == "__main__":
    curses.wrapper(main)

def safe_addstr(win, y, x, text, attr=0):
    h, w = win.getmaxyx()
    if 0 <= y < h and x < w:
        try:
            win.addstr(y, x, text[:max(0, w - x - 1)], attr)
        except curses.error:
            pass

def prompt_value(stdscr, label, current, vmin, vmax, is_int):
    h, w = stdscr.getmaxyx()
    safe_addstr(stdscr, h - 2, 2, " " * max(0, w - 4), 0)
    prompt = f"Enter {label} [{vmin}..{vmax}] (cur {current}): "
    safe_addstr(stdscr, h - 2, 2, prompt, curses.A_BOLD)
    curses.echo()
    curses.curs_set(1)
    stdscr.refresh()
    try:
        raw = stdscr.getstr(h - 2, min(w - 12, 2 + len(prompt)), 16).decode("utf-8", errors="ignore").strip()
        if not raw:
            return None
        val = int(float(raw)) if is_int else float(raw.replace(",", "."))
        val = max(vmin, min(vmax, val))
        return val if is_int else round(val, 2)
    except Exception:
        return None
    finally:
        curses.noecho()
        curses.curs_set(0)

def main(stdscr):
    curses.curs_set(0)
    stdscr.keypad(True)
    if hasattr(curses, "set_escdelay"):
        curses.set_escdelay(25)
    curses.use_default_colors()
    curses.init_pair(1, curses.COLOR_CYAN, -1)
    curses.init_pair(2, curses.COLOR_GREEN, -1)
    curses.init_pair(3, curses.COLOR_YELLOW, -1)

    subprocess.run(["gcc", "-O2", str(C_SRC), "-lm", "-o", TMP_BIN], check=True)
    subprocess.run(["sudo", "systemctl", "stop", "trackpoint-smooth"], stderr=subprocess.DEVNULL)

    vals = load_current()
    idx = 0
    dirty = False
    status = "Live mode active (systemd service paused)"
    apply_live(vals)

    try:
        while True:
            stdscr.erase()
            safe_addstr(stdscr, 1, 2, "Elan TrackPoint Live Tuner (thin)", curses.A_BOLD | curses.color_pair(1))
            safe_addstr(stdscr, 2, 2, "j/k or Up/Down: select | h/l or Left/Right: adjust (H/L: fast) | e: type | Bksp: reset item", curses.A_DIM)
            safe_addstr(stdscr, 3, 2, "Enter: apply live | 1-5: presets | r: reset | s: save to repo | q: quit", curses.A_DIM)

            for i, (key, label, _, vmin, vmax, step, big, is_int) in enumerate(PARAMS):
                y = 5 + i
                sel = (i == idx)
                v = vals[key]
                ratio = max(0.0, min(1.0, (v - vmin) / (vmax - vmin)))
                bar_w = 24
                filled = int(round(ratio * bar_w))
                bar = "#" * filled + "-" * (bar_w - filled)
                v_str = f"{int(v):4d}" if is_int else f"{v:6.2f}"
                attr = curses.A_REVERSE | curses.A_BOLD if sel else 0
                safe_addstr(stdscr, y, 2, f" {label:<18} [{bar}] {v_str} ", attr)

            safe_addstr(stdscr, 15, 2, "Presets: [1] Active  [2] Balanced  [3] Flat  [4] HighResp  [5] Precision", curses.color_pair(3))
            st_color = curses.color_pair(3) | curses.A_BOLD if dirty else curses.color_pair(2)
            safe_addstr(stdscr, 19, 2, f"Status: {status}", st_color)
            stdscr.refresh()

            try:
                ch = stdscr.getch()
            except KeyboardInterrupt:
                break
            if ch == -1 or ch == curses.KEY_RESIZE:
                continue

            key, label, _, vmin, vmax, step, big, is_int = PARAMS[idx]

            if ch in (ord("q"), ord("Q"), 27):
                break
            elif ch in (curses.KEY_UP, ord("k"), ord("K")):
                idx = (idx - 1) % len(PARAMS)
            elif ch in (curses.KEY_DOWN, ord("j"), ord("J")):
                idx = (idx + 1) % len(PARAMS)
            elif ch in (curses.KEY_LEFT, ord("h"), curses.KEY_SLEFT, ord("H")):
                delta = big if ch in (curses.KEY_SLEFT, ord("H")) else step
                nv = max(vmin, vals[key] - delta)
                vals[key] = int(round(nv)) if is_int else round(nv, 2)
                dirty = True
                status = f"Pending: {label} = {vals[key]} (press Enter to apply)"
            elif ch in (curses.KEY_RIGHT, ord("l"), curses.KEY_SRIGHT, ord("L")):
                delta = big if ch in (curses.KEY_SRIGHT, ord("L")) else step
                nv = min(vmax, vals[key] + delta)
                vals[key] = int(round(nv)) if is_int else round(nv, 2)
                dirty = True
                status = f"Pending: {label} = {vals[key]} (press Enter to apply)"
            elif ch in (ord("e"), ord("E")):
                nv = prompt_value(stdscr, label, vals[key], vmin, vmax, is_int)
                if nv is not None:
                    vals[key] = nv
                    dirty = True
                    status = f"Pending: {label} = {vals[key]} (press Enter to apply)"
            elif ch in (10, 13, curses.KEY_ENTER):
                apply_live(vals)
                dirty = False
                status = "Applied live! Test TrackPoint now."
            elif 49 <= ch <= 53 and chr(ch) in PRESETS:
                pname, pvals = PRESETS[chr(ch)]
                vals.update(pvals)
                apply_live(vals)
                dirty = False
                status = f"Applied preset: {pname}"
            elif ch in (ord("r"), ord("R")):
                vals = load_current()
                apply_live(vals)
                dirty = False
                status = "Reset & applied saved nix/sway values"
            elif ch in (ord("s"), ord("S")):
                if dirty:
                    apply_live(vals)
                    dirty = False
                save_to_repo(vals)
                status = "Saved to nixos/hosts/thin/default.nix & config/sway/config!"
    finally:
        subprocess.run(["sudo", "pkill", "-9", "-x", "tp-smooth-tui"], stderr=subprocess.DEVNULL)
        if os.path.exists(TMP_BIN):
            os.remove(TMP_BIN)
        subprocess.run(["sudo", "systemctl", "start", "trackpoint-smooth"], stderr=subprocess.DEVNULL)

if __name__ == "__main__":
    curses.wrapper(main)

def safe_addstr(win, y, x, text, attr=0):
    h, w = win.getmaxyx()
    if 0 <= y < h and x < w:
        try:
            win.addstr(y, x, text[:max(0, w - x - 1)], attr)
        except curses.error:
            pass

def prompt_value(stdscr, label, current, vmin, vmax, is_int):
    h, w = stdscr.getmaxyx()
    safe_addstr(stdscr, h - 2, 2, " " * max(0, w - 4), 0)
    prompt = f"Enter {label} [{vmin}..{vmax}] (cur {current}): "
    safe_addstr(stdscr, h - 2, 2, prompt, curses.A_BOLD)
    curses.echo()
    curses.curs_set(1)
    stdscr.refresh()
    try:
        raw = stdscr.getstr(h - 2, min(w - 12, 2 + len(prompt)), 16).decode("utf-8", errors="ignore").strip()
        if not raw:
            return None
        val = int(float(raw)) if is_int else float(raw.replace(",", "."))
        val = max(vmin, min(vmax, val))
        return val if is_int else round(val, 2)
    except Exception:
        return None
    finally:
        curses.noecho()
        curses.curs_set(0)

def main(stdscr):
    curses.curs_set(0)
    stdscr.keypad(True)
    if hasattr(curses, "set_escdelay"):
        curses.set_escdelay(25)
    curses.use_default_colors()
    curses.init_pair(1, curses.COLOR_CYAN, -1)
    curses.init_pair(2, curses.COLOR_GREEN, -1)
    curses.init_pair(3, curses.COLOR_YELLOW, -1)

    subprocess.run(["gcc", "-O2", str(C_SRC), "-lm", "-o", TMP_BIN], check=True)
    subprocess.run(["sudo", "systemctl", "stop", "trackpoint-smooth"], stderr=subprocess.DEVNULL)

    vals = load_current()
    idx = 0
    dirty = False
    status = "Live mode active (systemd service paused)"
    apply_live(vals)

    try:
        while True:
            stdscr.erase()
            safe_addstr(stdscr, 1, 2, "Elan TrackPoint Live Tuner (thin)", curses.A_BOLD | curses.color_pair(1))
            safe_addstr(stdscr, 2, 2, "j/k or Up/Down: select | h/l or Left/Right: adjust (H/L: fast) | e: type | Bksp: reset item", curses.A_DIM)
            safe_addstr(stdscr, 3, 2, "Enter: apply live | 1-5: presets | r: reset | s: save to repo | q: quit", curses.A_DIM)

            for i, (key, label, _, vmin, vmax, step, big, is_int) in enumerate(PARAMS):
                y = 5 + i
                sel = (i == idx)
                v = vals[key]
                ratio = max(0.0, min(1.0, (v - vmin) / (vmax - vmin)))
                bar_w = 24
                filled = int(round(ratio * bar_w))
                bar = "#" * filled + "-" * (bar_w - filled)
                v_str = f"{int(v):4d}" if is_int else f"{v:6.2f}"
                attr = curses.A_REVERSE | curses.A_BOLD if sel else 0
                safe_addstr(stdscr, y, 2, f" {label:<18} [{bar}] {v_str} ", attr)

            safe_addstr(stdscr, 15, 2, "Presets: [1] Active  [2] Balanced  [3] Flat  [4] HighResp  [5] Precision", curses.color_pair(3))
            st_color = curses.color_pair(3) | curses.A_BOLD if dirty else curses.color_pair(2)
            safe_addstr(stdscr, 19, 2, f"Status: {status}", st_color)
            stdscr.refresh()

            try:
                ch = stdscr.getch()
            except KeyboardInterrupt:
                break
            if ch == -1 or ch == curses.KEY_RESIZE:
                continue

            key, label, _, vmin, vmax, step, big, is_int = PARAMS[idx]

            if ch in (ord("q"), ord("Q"), 27):
                break
            elif ch in (curses.KEY_UP, ord("k"), ord("K")):
                idx = (idx - 1) % len(PARAMS)
            elif ch in (curses.KEY_DOWN, ord("j"), ord("J")):
                idx = (idx + 1) % len(PARAMS)
            elif ch in (curses.KEY_LEFT, ord("h"), curses.KEY_SLEFT, ord("H")):
                delta = big if ch in (curses.KEY_SLEFT, ord("H")) else step
                nv = max(vmin, vals[key] - delta)
                vals[key] = int(round(nv)) if is_int else round(nv, 2)
                dirty = True
                status = f"Pending: {label} = {vals[key]} (press Enter to apply)"
            elif ch in (curses.KEY_RIGHT, ord("l"), curses.KEY_SRIGHT, ord("L")):
                delta = big if ch in (curses.KEY_SRIGHT, ord("L")) else step
                nv = min(vmax, vals[key] + delta)
                vals[key] = int(round(nv)) if is_int else round(nv, 2)
                dirty = True
                status = f"Pending: {label} = {vals[key]} (press Enter to apply)"
            elif ch in (ord("e"), ord("E")):
                nv = prompt_value(stdscr, label, vals[key], vmin, vmax, is_int)
                if nv is not None:
                    vals[key] = nv
                    dirty = True
                    status = f"Pending: {label} = {vals[key]} (press Enter to apply)"
            elif ch in (10, 13, curses.KEY_ENTER):
                apply_live(vals)
                dirty = False
                status = "Applied live! Test TrackPoint now."
            elif 49 <= ch <= 53 and chr(ch) in PRESETS:
                pname, pvals = PRESETS[chr(ch)]
                vals.update(pvals)
                apply_live(vals)
                dirty = False
                status = f"Applied preset: {pname}"
            elif ch in (ord("r"), ord("R")):
                vals = load_current()
                apply_live(vals)
                dirty = False
                status = "Reset & applied saved nix/sway values"
            elif ch in (ord("s"), ord("S")):
                if dirty:
                    apply_live(vals)
                    dirty = False
                save_to_repo(vals)
                status = "Saved to nixos/hosts/thin/default.nix & config/sway/config!"
    finally:
        subprocess.run(["sudo", "pkill", "-9", "-x", "tp-smooth-tui"], stderr=subprocess.DEVNULL)
        if os.path.exists(TMP_BIN):
            os.remove(TMP_BIN)
        subprocess.run(["sudo", "systemctl", "start", "trackpoint-smooth"], stderr=subprocess.DEVNULL)

if __name__ == "__main__":
    curses.wrapper(main)

#!/usr/bin/env python3
import curses, json, os, re, subprocess, time
from pathlib import Path

REPO = Path(__file__).resolve().parent.parent
C_SRC = REPO / "nixos/hosts/scripts/trackpoint-smooth.c"
THIN_NIX = REPO / "nixos/hosts/thin/default.nix"
TMP_BIN = "/tmp/tp-tui-bin"

COMMON_TAIL = [
    ("knee",       "Knee Threshold",  0.00,  0.00,  5.00,  0.05,  0.25, False),
    ("deadzone",   "Deadzone",        0.00,  0.00,  3.00,  0.05,  0.25, False),
    ("y-ratio",     "Y-Axis Ratio",    1.00,  0.50,  2.00,  0.05,  0.25, False),
    ("up-boost",    "Up Boost",        1.00,  0.60,  1.40,  0.02,  0.10, False),
    ("right-boost", "Right Boost",     1.00,  0.60,  1.40,  0.02,  0.10, False),
    ("scale",        "Output Scale",    0.50,  0.10,  2.00,  0.05,  0.25, False),
    ("scroll-speed", "Hi-Res Scroll",   1.00,  0.00,  3.00,  0.01,  0.10, False),
    ("snapback-ms",  "Snapback (ms)",     35,     0,    80,     5,    15, True),
    ("vec-smooth",   "Vector Angle",    0.65,  0.00,  1.00,  0.05,  0.20, False),
    ("spline-up",    "Spline Upscale",  0.50,  0.00,  1.00,  0.05,  0.20, False),
    ("ortho-damp",   "Ortho Corridor",  0.35,  0.00,  1.00,  0.05,  0.20, False),
    ("phase-lead",    "Phase Lead",      0.25,  0.00,  1.00,  0.05,  0.20, False),
    ("release-brake", "Release Brake",   0.00,  0.00,  1.00,  0.05,  0.20, False),
    ("dt-weight",     "dt Weighting",    0.00,  0.00,  1.00,  0.05,  0.20, False),
    ("trend-lead",    "Trend Lead",      0.00,  0.00,  1.00,  0.05,  0.20, False),
]

PARAMS_V1 = [
    ("hz",       "Frequency (Hz)",  250,   60,  500,   10,   50, True),
    ("alpha",    "EMA Smoothing",  0.30, 0.05, 1.00, 0.05, 0.25, False),
    ("base",     "Base Speed",     3.15, 0.50, 6.00, 0.05, 0.25, False),
    ("slope",    "Accel Slope",    0.45, 0.00, 3.00, 0.05, 0.25, False),
    ("power",    "Curve Power",    0.98, 0.30, 2.50, 0.05, 0.25, False),
    ("max-gain", "Max Gain Clamp",  9.1,  2.0, 25.0,  0.5,  2.0, False),
] + COMMON_TAIL

PARAMS_V2 = [
    ("hz",         "Frequency (Hz)",    250,    60,   500,    10,    50, True),
    ("sens",       "Sensitivity",       175,    40,   255,     5,    20, True),
    ("speed",      "Speed",             135,    30,   255,     5,    20, True),
    ("min-cutoff", "1E Min Cutoff",    1.10,  0.20,  6.00,  0.05,  0.25, False),
    ("beta",       "1E Speed Beta",   0.008, 0.000, 0.050, 0.002, 0.010, False),
    ("curve",      "Response Curve",    1.30,  0.50,  2.50,  0.05,  0.25, False),
] + COMMON_TAIL

PRESETS_V1 = {
    "1": ("v1 Active",    dict(hz=250, alpha=0.30, base=3.15, slope=0.45, power=0.98, **{"max-gain":9.1, "deadzone":0.0, "y-ratio":1.00, "scale":0.50})),
    "2": ("v1 Balanced",  dict(hz=250, alpha=0.41, base=2.50, slope=0.98, power=0.88, **{"max-gain":12.0, "deadzone":0.0, "y-ratio":1.15, "scale":0.35})),
    "3": ("v1 Flat",      dict(hz=250, alpha=0.40, base=2.40, slope=0.08, power=1.00, **{"max-gain":4.0, "deadzone":0.0, "y-ratio":1.15, "scale":0.25})),
    "4": ("v1 Precision", dict(hz=250, alpha=0.30, base=1.80, slope=0.35, power=0.75, **{"max-gain":6.2, "deadzone":0.0, "y-ratio":1.15, "scale":0.25})),
}

PRESETS_V2 = {
    "1": ("1E Balanced",   dict(hz=250, sens=175, speed=135, **{"min-cutoff":1.10, "beta":0.008}, curve=1.30, deadzone=0.0, **{"y-ratio":1.12, "scale":0.40})),
    "2": ("1E Anti-Stair", dict(hz=250, sens=190, speed=145, **{"min-cutoff":0.65, "beta":0.012}, curve=1.25, deadzone=0.0, **{"y-ratio":1.12, "scale":0.30})),
    "3": ("1E Snappy",     dict(hz=250, sens=180, speed=140, **{"min-cutoff":1.80, "beta":0.015}, curve=1.35, deadzone=0.0, **{"y-ratio":1.12, "scale":0.45})),
    "4": ("1E Sniper",     dict(hz=250, sens=145, speed=115, **{"min-cutoff":0.55, "beta":0.005}, curve=1.45, deadzone=0.0, **{"y-ratio":1.10, "scale":0.30})),
}


MORPH_MODES = [
    ("Balanced", [
        (0,   dict(alpha=0.25, base=1.90, slope=0.35, power=0.80, **{"max-gain":6.5},  **{"scale":0.25})),
        (50,  dict(alpha=0.60, base=2.40, slope=1.10, power=1.25, **{"max-gain":15.0}, **{"scale":0.40})),
        (100, dict(alpha=0.80, base=3.40, slope=1.65, power=1.55, **{"max-gain":22.0}, **{"scale":0.50})),
    ]),
    ("Heavy-Sniper", [
        (0,   dict(knee=2.20, alpha=0.20, base=1.70, slope=0.20, power=0.85, **{"max-gain":5.0},  **{"scale":0.20})),
        (50,  dict(knee=1.50, alpha=0.26, base=2.50, slope=0.35, power=0.95, **{"max-gain":7.5},  **{"scale":0.35})),
        (100, dict(knee=0.80, alpha=0.32, base=3.50, slope=0.50, power=1.00, **{"max-gain":10.0}, **{"scale":0.45})),
    ]),
    ("Feather-Flick", [
        (0,   dict(alpha=0.45, base=1.80, slope=0.50, power=1.10, **{"max-gain":8.0},  **{"scale":0.25})),
        (50,  dict(alpha=0.65, base=2.15, slope=1.35, power=1.55, **{"max-gain":18.0}, **{"scale":0.35})),
        (100, dict(alpha=0.85, base=2.45, slope=2.40, power=2.05, **{"max-gain":30.0}, **{"scale":0.45})),
    ]),
    ("Plateau-Cruise", [
        (0,   dict(alpha=0.45, base=2.40, slope=0.06, power=0.70, **{"max-gain":4.0},  **{"scale":0.30})),
        (50,  dict(alpha=0.55, base=3.10, slope=0.10, power=0.65, **{"max-gain":5.5},  **{"scale":0.40})),
        (100, dict(alpha=0.65, base=3.80, slope=0.15, power=0.60, **{"max-gain":7.0},  **{"scale":0.50})),
    ]),
]

MORPH_MODES_V2 = [
    ("Balanced", [
        (0,   dict(sens=145, speed=110, **{"min-cutoff":0.75, "beta":0.005}, curve=1.20, **{"scale":0.30})),
        (50,  dict(sens=175, speed=135, **{"min-cutoff":1.10, "beta":0.008}, curve=1.30, **{"scale":0.40})),
        (100, dict(sens=215, speed=165, **{"min-cutoff":1.65, "beta":0.014}, curve=1.45, **{"scale":0.50})),
    ]),
    ("Anti-Stair", [
        (0,   dict(sens=155, speed=120, **{"min-cutoff":0.45, "beta":0.006}, curve=1.15, **{"scale":0.25})),
        (50,  dict(sens=190, speed=145, **{"min-cutoff":0.65, "beta":0.012}, curve=1.25, **{"scale":0.30})),
        (100, dict(sens=230, speed=175, **{"min-cutoff":0.95, "beta":0.020}, curve=1.35, **{"scale":0.40})),
    ]),
    ("Snappy-Flick", [
        (0,   dict(sens=150, speed=115, **{"min-cutoff":1.20, "beta":0.008}, curve=1.25, **{"scale":0.35})),
        (50,  dict(sens=180, speed=140, **{"min-cutoff":1.80, "beta":0.015}, curve=1.35, **{"scale":0.45})),
        (100, dict(sens=220, speed=180, **{"min-cutoff":2.60, "beta":0.026}, curve=1.55, **{"scale":0.55})),
    ]),
    ("Sniper-Lock", [
        (0,   dict(knee=2.20, sens=120, speed=95,  **{"min-cutoff":0.40, "beta":0.003}, curve=1.35, **{"scale":0.25})),
        (50,  dict(knee=1.50, sens=145, speed=115, **{"min-cutoff":0.55, "beta":0.005}, curve=1.45, **{"scale":0.30})),
        (100, dict(knee=0.80, sens=175, speed=140, **{"min-cutoff":0.85, "beta":0.009}, curve=1.55, **{"scale":0.40})),
    ]),
]

def apply_morph(vals, pct, mode_idx=0, engine="v1"):
    pct = max(0, min(100, int(pct)))
    modes = MORPH_MODES if engine == "v1" else MORPH_MODES_V2
    _, nodes = modes[mode_idx % len(modes)]
    p0, n0 = nodes[0] if pct <= 50 else nodes[1]
    p1, n1 = nodes[1] if pct <= 50 else nodes[2]
    t = (pct - p0) / float(p1 - p0)
    t = t * t * (3.0 - 2.0 * t)
    for k in n0:
        v = n0[k] + (n1[k] - n0[k]) * t
        if k in ("sens", "speed"):
            vals[k] = int(round(v))
        elif k == "beta":
            vals[k] = round(v, 4)
        elif k == "max-gain":
            vals[k] = round(v, 1)
        else:
            vals[k] = round(v, 2)

def load_current():
    vals = {k: d for k, _, d, *_ in (PARAMS_V1 + PARAMS_V2)}
    vals["feel"] = 50
    engine, morph_mode = "v1", 0
    env_file = Path("/var/lib/trackpoint-smooth/profile.env")
    if env_file.exists():
        raw = env_file.read_text()
        m_state = re.search(r"^TP_TUI_STATE='([^']+)'", raw, re.MULTILINE)
        if m_state:
            try:
                st = json.loads(m_state.group(1))
                engine = st.get("engine", engine)
                morph_mode = int(st.get("morph_mode", morph_mode))
                vals["feel"] = int(st.get("feel", 50))
                vals.update(st.get("vals", {}))
                return engine, morph_mode, vals
            except Exception:
                pass
    sources = ([env_file.read_text()] if env_file.exists() else []) + ([THIN_NIX.read_text()] if THIN_NIX.exists() else [])
    if sources:
        txt = sources[0]
        if "--engine v2" in txt: engine = "v2"
        for k in vals:
            m = re.search(rf"--{k}\s+([0-9.]+)", txt)
            if m: vals[k] = int(float(m.group(1))) if k in ("hz", "sens", "speed", "snapback-ms") else float(m.group(1))
    return engine, morph_mode, vals

def build_flags(engine, vals):
    if engine == "v1":
        return (f"--engine v1 --hz {int(vals['hz'])} --alpha {vals['alpha']:.2f} --base {vals['base']:.2f} "
                f"--slope {vals['slope']:.2f} --power {vals['power']:.2f} --max-gain {vals['max-gain']:.1f} --knee {vals['knee']:.2f} "
                f"--deadzone {vals['deadzone']:.2f} --y-ratio {vals['y-ratio']:.2f} --up-boost {vals['up-boost']:.2f} --right-boost {vals['right-boost']:.2f} --scale {vals['scale']:.2f} --scroll-speed {vals['scroll-speed']:.2f} --snapback-ms {int(vals['snapback-ms'])} --vec-smooth {vals['vec-smooth']:.2f} --spline-up {vals['spline-up']:.2f} --ortho-damp {vals['ortho-damp']:.2f} --phase-lead {vals['phase-lead']:.2f} --release-brake {vals['release-brake']:.2f} --dt-weight {vals['dt-weight']:.2f} --trend-lead {vals['trend-lead']:.2f}")
    return (f"--engine v2 --hz {int(vals['hz'])} --sens {int(vals['sens'])} --speed {int(vals['speed'])} "
            f"--min-cutoff {vals['min-cutoff']:.2f} --beta {vals['beta']:.4f} --curve {vals['curve']:.2f} --knee {vals['knee']:.2f} "
            f"--deadzone {vals['deadzone']:.2f} --y-ratio {vals['y-ratio']:.2f} --up-boost {vals['up-boost']:.2f} --right-boost {vals['right-boost']:.2f} --scale {vals['scale']:.2f} --scroll-speed {vals['scroll-speed']:.2f} --snapback-ms {int(vals['snapback-ms'])} --vec-smooth {vals['vec-smooth']:.2f} --spline-up {vals['spline-up']:.2f} --ortho-damp {vals['ortho-damp']:.2f} --phase-lead {vals['phase-lead']:.2f} --release-brake {vals['release-brake']:.2f} --dt-weight {vals['dt-weight']:.2f} --trend-lead {vals['trend-lead']:.2f}")

def apply_live(engine, vals):
    subprocess.run(["sudo", "systemctl", "stop", "trackpoint-smooth"], stderr=subprocess.DEVNULL)
    subprocess.run(["sudo", "pkill", "-9", "-x", "tp-tui-bin"], stderr=subprocess.DEVNULL)
    cmd = ["sudo", TMP_BIN] + build_flags(engine, vals).split()
    subprocess.Popen(cmd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    time.sleep(0.20)

def save_to_repo(engine, morph_mode, vals):
    flags = build_flags(engine, vals)
    state_json = json.dumps({"engine": engine, "morph_mode": morph_mode, "feel": int(vals.get("feel", 50)), "vals": vals}, separators=(",", ":"))
    env_payload = f'TP_ARGS="{flags}"\nTP_TUI_STATE=\'{state_json}\'\n'
    subprocess.run(["sudo", "mkdir", "-p", "/var/lib/trackpoint-smooth"], stderr=subprocess.DEVNULL)
    subprocess.run(["sudo", "install", "-m", "0755", TMP_BIN, "/var/lib/trackpoint-smooth/trackpoint-smooth"], stderr=subprocess.DEVNULL)
    subprocess.run(
        ["sudo", "tee", "/var/lib/trackpoint-smooth/profile.env"],
        input=env_payload.encode(),
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )
    if THIN_NIX.exists():
        t = THIN_NIX.read_text()
        t = re.sub(r'(?:--engine\s+v[12]\s+)?--hz\s+\d+[^"\';]*', flags, t, count=1)
        THIN_NIX.write_text(t)

def safe_addstr(win, y, x, text, attr=0):
    h, w = win.getmaxyx()
    if 0 <= y < h and x < w:
        try: win.addstr(y, x, text[:max(0, w - x - 1)], attr)
        except curses.error: pass


PARAM_HELP = {
    "feel": [
        "Мета-морф (клавиша m = режим):",
        "1. Balanced: общий баланс.",
        "2. Heavy-Sniper: вязкий контроль.",
        "3. Feather-Flick: точный старт",
        "   + резкий бросок на размахе.",
        "4. Plateau-Cruise: ровная полка",
        "   скорости без пинков сверху.",
    ],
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
        "0.30-0.45: баланс плавности",
        "  и мгновенной остановки.",
        "1.00: ноль инерции (сухой ход).",
    ],
    "base": [
        "Нижняя граница скорости:",
        "Множитель на слабом старте.",
        "Выше = легче страгивать",
        "курсор легким касанием.",
        "ВНИМАНИЕ: выше ~3.8-4.2 (при",
        "Scale 0.45) вернется проскок",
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
        "Форма кривой (mag / 1.5)^p:",
        "Нормирована под шаг Elan.",
        "1.00: линейный рост от усилия.",
        "< 1.00 (0.60): легче старт на",
        "  mag=1 и спокойнее верх.",
        "> 1.00 (1.60): точнее старт,",
        "  но резкий рывок при нажиме.",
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
    "sens": [
        "Чувствительность датчика:",
        "Масштабирует входной вектор",
        "до кривой разгона (128 = 1.0x).",
        "Выше = легче тронуть курсор",
        "слабым давлением пальца.",
        "140-165: точный контроль.",
        "180-210: легкий отклик.",
    ],
    "speed": [
        "Общий множитель скорости:",
        "Масштабирует итоговую скорость",
        "интегратора (100 = 1.0x).",
        "Работает равномерно по всему",
        "диапазону усилия пальца без",
        "искажения формы кривой.",
    ],
    "min-cutoff": [
        "1-Euro Min Cutoff (Гц):",
        "Сглаживание на малой скорости.",
        "0.55-0.80: сильно выравнивает",
        "  лесенку на медленных углах.",
        "1.10-1.80: более живой старт",
        "  с минимальной фильтрацией.",
    ],
    "beta": [
        "1-Euro Speed Beta:",
        "Отключение фильтра на рывках.",
        "0.000: обычный статичный фильтр.",
        "0.008-0.015: при резком броске",
        "  сглаживание отключается,",
        "  убирая эффект киселя.",
    ],
    "curve": [
        "Нелинейность (Response Curve):",
        "1.00: линейный отклик.",
        "1.25-1.50: широкое плато",
        "  точности на малом нажатии",
        "  + прогрессивный разгон.",
        "< 1.00: резкий старт.",
    ],
    "knee": [
        "Порог двухзонной кривой (Knee):",
        "0.00: плавный разгон с нуля.",
        "> 0.00 (1.5-2.5): зона плато",
        "  для ювелирной микронаводки",
        "  (скорость не растет от силы).",
        "Выше порога: резкий турбо-бросок.",
    ],
    "deadzone": [
        "Мертвая зона датчика:",
        "Отсекает тики с магнитудой",
        "меньше порога (mag <= dz).",
        "0.00: реагирует на все (1 пкс).",
        "1.10: убирает фантомный",
        "  дрейф курсора в покое.",
    ],
    "y-ratio": [
        "Баланс вертикальной оси Y:",
        "Множитель для движения вверх-",
        "вниз относительно влево-вправо.",
        "1.00: 1:1 как отдает датчик.",
        "1.12-1.20: компенсирует",
        "  широкий экран 16:9.",
    ],
    "up-boost": [
        "Компенсация движения вверх:",
        "Усиливает ход только при dy < 0",
        "(разгибание пальца дается тяжелее,",
        "чем тяга шляпки вниз).",
        "1.00: выкл | 1.12-1.25: баланс.",
    ],
    "right-boost": [
        "Компенсация движения вправо:",
        "Усиливает ход только при dx > 0",
        "(отведение указательного пальца",
        "вправо слабее, чем сгибание влево).",
        "1.00: выкл | 1.08-1.18: баланс.",
    ],
    "ortho-damp": [
        "Коридор доводки (Ortho Damp):",
        "Гасит поперечное рыскание",
        "перпендикулярно курсу движения,",
        "не трогая продольную скорость.",
        "0.00: выкл | 0.35-0.60: доводка.",
    ],
    "phase-lead": [
        "Упреждение фазы (Phase Lead):",
        "Компенсирует задержку фильтров",
        "(1-2 тика) прогнозом по дельте,",
        "делая подруливание острее.",
        "0.00: выкл | 0.25-0.45: оптимум.",
    ],
    "release-brake": [
        "Тормоз отпускания (Attack/Release):",
        "Гасит остаточную инерцию EMA,",
        "как только палец снят (>14 мс),",
        "убирая проскок мимо мелких целей.",
        "0.00: симметр. | 0.50-0.85: стоп.",
    ],
    "dt-weight": [
        "Вес интервала тиков (dt Weight):",
        "Ослабляет редкие одиночные тики",
        "при медленном ведении (dt > 12мс),",
        "делая микронаводку шелковой.",
        "0.00: выкл | 0.40-0.80: плавно.",
    ],
    "trend-lead": [
        "Предиктор тренда (Holt alpha-beta):",
        "Прогнозирует ускорение импульса,",
        "снимая резиновый хвост низкого",
        "EMA Smoothing без потери плавности.",
        "0.00: выкл | 0.25-0.60: остро.",
    ],
    "spline-up": [
        "Сплайн-апскейл (Catmull-Rom):",
        "Достраивает гладкую дугу 250 Гц",
        "между дискретными точками Elan",
        "без срезания углов и вязкости.",
        "0.00: ломаная | 0.50: гладкая дуга.",
    ],
    "vec-smooth": [
        "Радиальное сглаживание угла:",
        "Выравнивает вектор диагонали",
        "между дискретными тиками Elan,",
        "убирая лесенку на малых углах.",
        "0.00: поканальный X/Y.",
        "0.60-0.85: гладкие диагонали.",
    ],
    "snapback-ms": [
        "Защита от отскока (Anti-Snapback):",
        "Окно (мс) после броска, когда",
        "игнорируется обратный тик от",
        "распрямления резинки шляпки.",
        "0: выкл | 35 мс: оптимум.",
    ],
    "scroll-speed": [
        "Плавный Hi-Res скролл (СКМ):",
        "120 ед. = 1 шаг колеса (попикс.).",
        "Встроена жесткая фиксация оси",
        "X/Y (не уводит вбок при чтении).",
        "0.00: выкл (отдать СКМ в DE).",
        "0.80-1.50: плавный ход 250 Гц.",
    ],
    "scale": [
        "Общий масштаб вывода (Scale):",
        "Независим от DE / композитора.",
        "Работает одинаково в Sway,",
        "Niri, Hyprland, GNOME и KDE.",
        "0.30: 1 тик = строго 1 пкс.",
        "0.50: сбалансированный ход.",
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
    v_txt = f"{val:.3f}" if key == "beta" else f"{val}"
    title = f" Info: {key} ({v_txt}) "
    safe_addstr(win, 4, start_x + 2, title[:box_w - 4], curses.A_BOLD | curses.color_pair(1))
    for row in range(11):
        y = 5 + row
        text = lines[row] if row < len(lines) else ""
        padded = f" {text:<{box_w - 3}}"[:box_w - 2]
        safe_addstr(win, y, start_x, "|", curses.color_pair(1))
        safe_addstr(win, y, start_x + 1, padded, curses.A_BOLD if row == 0 else 0)
        safe_addstr(win, y, start_x + box_w - 1, "|", curses.color_pair(1))
    safe_addstr(win, 15, start_x, "+" + "-" * (box_w - 2) + "+", curses.color_pair(1))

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
    saved_eng, saved_morph, saved = load_current()
    engine, vals = saved_eng, dict(saved)
    idx, morph_mode, dirty = 0, saved_morph, False
    status = f"Active engine: {engine.upper()} (press 'a' to switch v1/v2)"
    apply_live(engine, vals)
    try:
        while True:
            params = [("feel", "Feel Morph (%)", 50, 0, 100, 1, 10, True)] + (PARAMS_V1 if engine == "v1" else PARAMS_V2)
            presets = PRESETS_V1 if engine == "v1" else PRESETS_V2
            idx %= len(params)
            eng_title = "v1: Impulse EMA" if engine == "v1" else "v2: Velocity + 1-Euro"
            stdscr.erase()
            safe_addstr(stdscr, 1, 2, f"Elan TrackPoint Unified Tuner  [{eng_title}]", curses.A_BOLD | curses.color_pair(1))
            safe_addstr(stdscr, 2, 2, "a: switch v1/v2 | m: morph mode | j/k: select | h/l: step (H/L: fast) | e: type", curses.A_DIM)
            safe_addstr(stdscr, 3, 2, "Enter: apply | 1-4: presets | r: reset | s: save to nix | q: quit", curses.A_DIM)
            scr_h, _ = stdscr.getmaxyx()
            max_rows = max(8, scr_h - 10)
            win_start = max(0, min(idx - max_rows // 2, len(params) - max_rows))
            vis_params = params[win_start:win_start + max_rows]
            for row_i, (key, label, _, vmin, vmax, step, big, is_int) in enumerate(vis_params):
                real_i = win_start + row_i
                v = vals[key]; ratio = max(0.0, min(1.0, (v - vmin) / (vmax - vmin)))
                bar = "#" * int(round(ratio * 24)) + "-" * (24 - int(round(ratio * 24)))
                v_str = f"{int(v):4d}" if is_int else (f"{v:6.3f}" if key == "beta" else f"{v:6.2f}")
                if key == "feel": label = f"Feel [{(MORPH_MODES if engine == 'v1' else MORPH_MODES_V2)[morph_mode % 4][0]}]"
                safe_addstr(stdscr, 5 + row_i, 2, f" {label:<18} [{bar}] {v_str} ", curses.A_REVERSE | curses.A_BOLD if real_i == idx else 0)
            cur_key = params[idx][0]
            draw_help_panel(stdscr, cur_key, vals[cur_key])
            footer_y = 5 + len(vis_params) + 1
            p_bar = "  ".join(f"[{k}] {v[0]}" for k, v in presets.items())
            safe_addstr(stdscr, footer_y, 2, f"Presets: {p_bar}", curses.color_pair(3))
            safe_addstr(stdscr, footer_y + 1, 2, f"Status: {status}", curses.color_pair(3 if dirty else 2))
            stdscr.refresh()
            ch = stdscr.getch()
            if ch in (-1, curses.KEY_RESIZE): continue
            key, label, _, vmin, vmax, step, big, is_int = params[idx]
            if ch in (ord("q"), ord("Q"), 27): break
            elif ch in (ord("m"), ord("M")):
                morph_mode = (morph_mode + 1) % len(MORPH_MODES)
                apply_morph(vals, vals["feel"], morph_mode, engine)
                dirty = True
                status = f"Morph ({engine}): {(MORPH_MODES if engine == 'v1' else MORPH_MODES_V2)[morph_mode % 4][0]} ({vals['feel']}%)"
            elif ch in (ord("a"), ord("A")):
                engine = "v2" if engine == "v1" else "v1"
                apply_live(engine, vals); dirty = False
                status = f"Switched architecture -> {engine.upper()}!"
            elif ch in (curses.KEY_UP, ord("k"), ord("K")): idx = (idx - 1) % len(params)
            elif ch in (curses.KEY_DOWN, ord("j"), ord("J")): idx = (idx + 1) % len(params)
            elif ch in (curses.KEY_LEFT, ord("h"), curses.KEY_SLEFT, ord("H")):
                nv = max(vmin, vals[key] - (big if ch in (curses.KEY_SLEFT, ord("H")) else step))
                vals[key] = int(round(nv)) if is_int else round(nv, 4)
                if key == "feel": apply_morph(vals, vals["feel"], morph_mode, engine)
                dirty = True; status = f"Pending: {label} = {vals[key]}"
            elif ch in (curses.KEY_RIGHT, ord("l"), curses.KEY_SRIGHT, ord("L")):
                nv = min(vmax, vals[key] + (big if ch in (curses.KEY_SRIGHT, ord("L")) else step))
                vals[key] = int(round(nv)) if is_int else round(nv, 4)
                if key == "feel": apply_morph(vals, vals["feel"], morph_mode, engine)
                dirty = True; status = f"Pending: {label} = {vals[key]}"
            elif ch in (ord("e"), ord("E")):
                nv = prompt_value(stdscr, label, vals[key], vmin, vmax, is_int)
                if nv is not None:
                    vals[key] = nv
                    if key == "feel": apply_morph(vals, vals["feel"], morph_mode, engine)
                    dirty = True; status = f"Pending: {label} = {vals[key]}"
            elif ch in (10, 13, curses.KEY_ENTER): apply_live(engine, vals); dirty = False; status = f"Applied {engine.upper()} live!"
            elif 49 <= ch <= 52 and chr(ch) in presets:
                pname, pvals = presets[chr(ch)]; vals.update(pvals); apply_live(engine, vals); dirty = False; status = f"Preset: {pname}"
            elif ch in (curses.KEY_BACKSPACE, 127, 8): vals[key] = saved[key]; dirty = True; status = f"Reset {label} -> {vals[key]}"
            elif ch in (ord("r"), ord("R")): engine = saved_eng; morph_mode = saved_morph; vals = dict(saved); apply_live(engine, vals); dirty = False; status = "Reset to saved"
            elif ch in (ord("s"), ord("S")):
                if dirty: apply_live(engine, vals); dirty = False
                save_to_repo(engine, morph_mode, vals); saved_eng = engine; saved_morph = morph_mode; saved = dict(vals); status = f"Saved {engine.upper()} to thin/default.nix!"
    finally:
        subprocess.run(["sudo", "pkill", "-9", "-x", "tp-tui-bin"], stderr=subprocess.DEVNULL)
        if os.path.exists(TMP_BIN): os.remove(TMP_BIN)
        subprocess.run(["sudo", "systemctl", "start", "trackpoint-smooth"], stderr=subprocess.DEVNULL)

if __name__ == "__main__":
    curses.wrapper(main)

#!/usr/bin/env python3
import curses, json, os, re, subprocess, time
from pathlib import Path

REPO = Path(__file__).resolve().parent.parent
C_SRC = REPO / "nixos/hosts/scripts/trackpoint-smooth.c"
THIN_NIX = REPO / "nixos/hosts/thin/default.nix"
TMP_BIN = "/tmp/tp-tui-bin"

TABS = [
    ("Speed", [
        ("base",            "Base Speed",     3.48, 0.50, 6.00, 0.05, 0.25, False),
        ("slope",           "Accel Slope",    0.93, 0.00, 3.00, 0.05, 0.25, False),
        ("power",           "Curve Power",    1.10, 0.30, 2.50, 0.05, 0.25, False),
        ("knee",            "Knee Threshold", 0.00, 0.00, 5.00, 0.05, 0.25, False),
        ("max-gain",        "Max Gain Clamp",  15.6,  2.0, 25.0,  0.5,  2.0, False),
        ("scale",           "Output Scale",   0.10, 0.10, 2.00, 0.05, 0.25, False),
    ]),
    ("Inertia", [
        ("alpha",           "EMA Smoothing",  0.30, 0.05, 1.00, 0.05, 0.25, False),
        ("dyn-alpha",       "Dynamic Alpha",  0.25, 0.00, 1.00, 0.05, 0.20, False),
        ("release-brake",   "Release Brake",  0.55, 0.00, 1.00, 0.05, 0.20, False),
        ("phase-lead",      "Phase Lead",     0.25, 0.00, 1.00, 0.05, 0.20, False),
        ("trend-lead",      "Trend Lead",     0.20, 0.00, 1.00, 0.05, 0.20, False),
        ("dt-weight",       "dt Weighting",   0.40, 0.00, 1.00, 0.05, 0.20, False),
    ]),
    ("Vector", [
        ("deadzone",        "Deadzone",       0.00, 0.00, 3.00, 0.05, 0.25, False),
        ("micro-step",      "Micro-Step Lock",0.73, 0.00, 1.00, 0.05, 0.20, False),
        ("vec-smooth",      "Vector Angle",   0.73, 0.00, 1.00, 0.05, 0.20, False),
        ("ortho-damp",      "Ortho Corridor", 0.49, 0.00, 1.00, 0.05, 0.20, False),
        ("spline-up",       "Spline Upscale", 0.60, 0.00, 1.00, 0.05, 0.20, False),
        ("snapback-ms",     "Snapback (ms)",    35,    0,   80,    5,   15, True),
    ]),
    ("Hardware", [
        ("y-ratio",         "Y-Axis Ratio",   0.50, 0.50, 2.00, 0.05, 0.25, False),
        ("up-boost",        "Up Boost",       1.00, 0.60, 1.40, 0.02, 0.10, False),
        ("right-boost",     "Right Boost",    1.00, 0.60, 1.40, 0.02, 0.10, False),
        ("scroll-speed",    "Hi-Res Scroll",  0.25, 0.00, 3.00, 0.01, 0.10, False),
        ("mid-debounce-ms", "Mid Debounce ms",  40,    0,  150,    5,   20, True),
        ("mid-max-ms",      "Mid Click Max",   260,  100,  600,   20,   60, True),
        ("hz",              "Frequency (Hz)",  240,   60,  500,   10,   50, True),
    ]),
]

ALL_PARAMS = [item for _, items in TABS for item in items]
INT_KEYS = {k for k, _, _, _, _, _, _, is_int in ALL_PARAMS if is_int}

PRESETS = {
    "1": ("Active",    {"base": 3.48, "slope": 0.93, "power": 1.10, "knee": 0.00, "max-gain": 15.6, "scale": 0.10, "alpha": 0.30, "dyn-alpha": 0.25, "release-brake": 0.55, "phase-lead": 0.25, "trend-lead": 0.20, "dt-weight": 0.40, "deadzone": 0.00, "micro-step": 0.73, "vec-smooth": 0.73, "ortho-damp": 0.49, "spline-up": 0.60, "snapback-ms": 35, "y-ratio": 0.50, "up-boost": 1.00, "right-boost": 1.00, "scroll-speed": 0.25, "mid-debounce-ms": 40, "mid-max-ms": 260, "hz": 240}),
    "2": ("Balanced",  dict(hz=250, alpha=0.41, **{"dyn-alpha":0.20}, base=2.50, slope=0.98, power=0.88, **{"max-gain":12.0, "deadzone":0.0, "y-ratio":1.15, "scale":0.35})),
    "3": ("Flat",      dict(hz=250, alpha=0.40, **{"dyn-alpha":0.10}, base=2.40, slope=0.08, power=1.00, **{"max-gain":4.0, "deadzone":0.0, "y-ratio":1.15, "scale":0.25})),
    "4": ("Precision", dict(hz=250, alpha=0.26, **{"dyn-alpha":0.35}, base=1.80, slope=0.35, power=0.75, **{"max-gain":6.2, "deadzone":0.0, "y-ratio":1.15, "scale":0.25})),
}

TAB_MORPHS = {
    0: [
        ("Linear-Gain", [
            (0,   dict(knee=0.00, base=2.10, slope=0.25, power=0.85, **{"max-gain":6.5,  "scale":0.30})),
            (50,  dict(knee=0.00, base=3.15, slope=0.45, power=0.98, **{"max-gain":9.1,  "scale":0.50})),
            (100, dict(knee=0.00, base=3.60, slope=1.10, power=1.15, **{"max-gain":18.0, "scale":0.55})),
        ]),
        ("Sniper-Knee", [
            (0,   dict(knee=2.20, base=1.80, slope=0.20, power=0.85, **{"max-gain":5.5,  "scale":0.25})),
            (50,  dict(knee=1.40, base=2.60, slope=0.40, power=0.95, **{"max-gain":8.5,  "scale":0.40})),
            (100, dict(knee=0.70, base=3.40, slope=0.65, power=1.05, **{"max-gain":12.0, "scale":0.50})),
        ]),
        ("Exponential", [
            (0,   dict(knee=0.00, base=1.85, slope=0.45, power=1.15, **{"max-gain":8.0,  "scale":0.30})),
            (50,  dict(knee=0.00, base=2.25, slope=1.30, power=1.55, **{"max-gain":18.0, "scale":0.40})),
            (100, dict(knee=0.00, base=2.55, slope=2.30, power=2.00, **{"max-gain":28.0, "scale":0.50})),
        ]),
    ],
    1: [
        ("Silky-Clamp", [
            (0,   dict(alpha=0.20, **{"dyn-alpha":0.10, "release-brake":0.30, "phase-lead":0.10, "trend-lead":0.05, "dt-weight":0.70})),
            (50,  dict(alpha=0.30, **{"dyn-alpha":0.25, "release-brake":0.55, "phase-lead":0.25, "trend-lead":0.20, "dt-weight":0.40})),
            (100, dict(alpha=0.45, **{"dyn-alpha":0.45, "release-brake":0.80, "phase-lead":0.40, "trend-lead":0.35, "dt-weight":0.15})),
        ]),
        ("Zero-Lag", [
            (0,   dict(alpha=0.28, **{"dyn-alpha":0.25, "release-brake":0.50, "phase-lead":0.25, "trend-lead":0.20, "dt-weight":0.30})),
            (50,  dict(alpha=0.42, **{"dyn-alpha":0.45, "release-brake":0.75, "phase-lead":0.50, "trend-lead":0.45, "dt-weight":0.10})),
            (100, dict(alpha=0.65, **{"dyn-alpha":0.70, "release-brake":0.95, "phase-lead":0.75, "trend-lead":0.65, "dt-weight":0.00})),
        ]),
    ],
    2: [
        ("Rail-Assist", [
            (0,   dict(**{"micro-step":0.00, "vec-smooth":0.20, "ortho-damp":0.00, "spline-up":0.20})),
            (50,  dict(**{"micro-step":0.55, "vec-smooth":0.65, "ortho-damp":0.35, "spline-up":0.50})),
            (100, dict(**{"micro-step":1.00, "vec-smooth":0.85, "ortho-damp":0.70, "spline-up":0.75})),
        ]),
    ],
}

def get_morph_name(tab_idx, mode_idx):
    modes = TAB_MORPHS.get(tab_idx, ())
    if not modes:
        return ""
    entry = modes[mode_idx % len(modes)]
    return entry[0]

def apply_tab_morph(vals, tab_idx, pct, mode_idx):
    modes = TAB_MORPHS.get(tab_idx, ())
    if not modes:
        return
    pct = max(0, min(100, int(pct)))
    entry = modes[mode_idx % len(modes)]
    nodes = entry[1]
    p0, n0 = nodes[0] if pct <= 50 else nodes[1]
    p1, n1 = nodes[1] if pct <= 50 else nodes[2]
    t = (pct - p0) / float(p1 - p0)
    t = t * t * (3.0 - 2.0 * t)
    for k in n0:
        v = n0[k] + (n1[k] - n0[k]) * t
        vals[k] = round(v, 1) if k == "max-gain" else round(v, 2)

def load_current():
    vals = {k: d for k, _, d, *_ in ALL_PARAMS}
    tm_pct = {0: 50, 1: 50, 2: 50}
    tm_mode = {0: 0, 1: 0, 2: 0}
    env_file = Path("/var/lib/trackpoint-smooth/profile.env")
    if env_file.exists():
        raw = env_file.read_text()
        m_state = re.search(r"^TP_TUI_STATE='([^']+)'", raw, re.MULTILINE)
        if m_state:
            try:
                st = json.loads(m_state.group(1))
                st_pct = st.get("tm_pct", {})
                st_mode = st.get("tm_mode", {})
                for ti in (0, 1, 2):
                    if str(ti) in st_pct: tm_pct[ti] = int(st_pct[str(ti)])
                    if str(ti) in st_mode: tm_mode[ti] = int(st_mode[str(ti)])
                for k, v in st.get("vals", {}).items():
                    if k in vals:
                        vals[k] = int(v) if k in INT_KEYS else float(v)
                return tm_pct, tm_mode, vals
            except Exception:
                pass
    sources = ([env_file.read_text()] if env_file.exists() else []) + ([THIN_NIX.read_text()] if THIN_NIX.exists() else [])
    if sources:
        txt = sources[0]
        for k in vals:
            m = re.search(rf"--{k}\s+([0-9.]+)", txt)
            if m:
                vals[k] = int(float(m.group(1))) if k in INT_KEYS else float(m.group(1))
    return tm_pct, tm_mode, vals

def build_flags(vals):
    parts = []
    for k, _, _, _, _, _, _, is_int in ALL_PARAMS:
        if is_int:
            parts.append(f"--{k} {int(vals[k])}")
        elif k == "max-gain":
            parts.append(f"--{k} {vals[k]:.1f}")
        else:
            parts.append(f"--{k} {vals[k]:.2f}")
    return " ".join(parts)

def apply_live(vals):
    subprocess.run(["sudo", "systemctl", "stop", "trackpoint-smooth"], stderr=subprocess.DEVNULL)
    subprocess.run(["sudo", "pkill", "-9", "-x", "tp-tui-bin"], stderr=subprocess.DEVNULL)
    cmd = ["sudo", TMP_BIN] + build_flags(vals).split()
    subprocess.Popen(cmd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    time.sleep(0.20)

def save_to_repo(tm_pct, tm_mode, vals):
    flags = build_flags(vals)
    state_json = json.dumps({"tm_pct": tm_pct, "tm_mode": tm_mode, "vals": vals}, separators=(",", ":"))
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
        t_nix = THIN_NIX.read_text()
        t_nix = re.sub(r'(?:--engine\s+v[12]\s+)?--hz\s+\d+[^"\';]*', flags, t_nix, count=1)
        THIN_NIX.write_text(t_nix)

def safe_addstr(win, y, x, text, attr=0):
    h, w = win.getmaxyx()
    if 0 <= y < h and x < w:
        try: win.addstr(y, x, text[:max(0, w - x - 1)], attr)
        except curses.error: pass


PARAM_HELP = {
    "morph": [
        "Локальный морф вкладки (0..100%):",
        "0% [мягко/точно] --- 100% [остро]",
        "Меняет только параметры текущей",
        "вкладки, не сбивая остальные.",
        "Клавиша m: профиль кривой:",
        "1:Speed -> Linear / Sniper / Exp",
        "2:Inertia -> Silky / Zero-Lag",
        "3:Vector -> Rail-Assist",
    ],
    "base": [
        "Стартовая полка (Base Speed):",
        "gain = BASE + slope * mag^power",
        "Определяет ход при легком касании:",
        "2.0-2.6: ювелирный старт (1-2 пкс)",
        "3.0-3.5: быстрый подхват с места",
        "> 4.0 (при Scale 0.45): риск",
        "  перепрыгнуть 1 пкс при наводке.",
    ],
    "slope": [
        "Наклон разгона (Accel Slope):",
        "  ^ gain   / (высокий slope)",
        "  |      /  __ (низкий slope)",
        "  +----------> сила нажатия",
        "0.00: плоская скорость без разгона",
        "0.35-0.65: мягкий подхват на ходе",
        "> 1.20: мощный флик при нажиме.",
    ],
    "power": [
        "Форма кривой (mag / 1.5)^power:",
        "  p<1: выпуклая  |  p>1: вогнутая",
        "  (быстрый старт)  (спокойный низ)",
        "0.65-0.85: легко страгивать,",
        "  спокойно сверху.",
        "1.00: строго линейный рост.",
        "1.40-2.00: точный низ + резкий верх.",
    ],
    "knee": [
        "Порог двухзонной кривой (Knee):",
        "  gain |        / (турбо-зона)",
        "       |_______/  <-- Knee",
        "       +-------------> усилие",
        "0.00: разгон начинается с нуля.",
        "1.2-2.2: до порога скорость равна",
        "  ровно Base (плато для наводки).",
    ],
    "max-gain": [
        "Потолок множителя (Max Clamp):",
        "       |    _______ <-- Max Gain",
        "  gain |   /",
        "       +--/-----------> усилие",
        "Срезает пики при резком ударе.",
        "5.0-7.5: жесткий контроль в окне.",
        "12.0-25.0: свободный перелет.",
    ],
    "scale": [
        "Финишный масштаб (Output Scale):",
        "Умножает итог перед Wayland.",
        "Независим от Sway / Niri / DE.",
        "0.25-0.30: 1 тик = строго 1 пкс.",
        "0.40-0.50: сбалансированный ход.",
        "Совет: сначала настрой Scale,",
        "затем подгоняй Base Speed.",
    ],
    "alpha": [
        "Базовая инерция (EMA Smoothing):",
        "Доля пути, проходимая за 1 тик:",
        "0.18-0.25: бархатный, вязкий ход,",
        "  гасит микро-дрожание пальца.",
        "0.30-0.42: золотая середина.",
        "0.60-1.00: сухой отклик без",
        "  остаточного доезда.",
    ],
    "dyn-alpha": [
        "Динамическая Alpha (на бросках):",
        "  медленно -> alpha (мягко)",
        "  бросок   -> до 0.86 (без киселя)",
        "Снимает вязкость на фликах,",
        "сохраняя плавность на наводке.",
        "0.00: статичная alpha.",
        "0.25-0.45: оптимум под X390.",
    ],
    "release-brake": [
        "Тормоз отпускания (Attack/Release):",
        "Палец снят (>14 мс) -> alpha",
        "резко растет до 0.92:",
        "  движение: ~~~~> (плавно)",
        "  стоп:     ~~~~| (как вкопанный)",
        "0.00: обычный выбег EMA.",
        "0.55-0.85: убирает проскок цели.",
    ],
    "phase-lead": [
        "Упреждение фазы (Phase Lead):",
        "  палец:  ----->",
        "  фильтр: --->   (+lead => ----->)",
        "Компенсирует задержку сглаживания",
        "на 1-2 тика по дельте импульса.",
        "0.00: выкл | 0.25-0.45: острый",
        "  отклик без резинового хвоста.",
    ],
    "trend-lead": [
        "Предиктор тренда (Holt alpha-beta):",
        "Оценивает ускорение потока и",
        "прогнозирует следующий шаг с",
        "автозатуханием при остановке.",
        "Позволяет снизить EMA до 0.20",
        "без ощущения тяжести курсора.",
        "0.00: выкл | 0.25-0.50: оптимум.",
    ],
    "dt-weight": [
        "Вес интервала тиков (dt Weight):",
        "Ослабляет редкие одиночные тики",
        "на медленной доводке (dt > 12мс):",
        "  плотно (8мс): 100% импульса",
        "  редко (35мс): мягкий микрошаг",
        "0.00: выкл | 0.40-0.75: шелковая",
        "  плавность на малых скоростях.",
    ],
    "deadzone": [
        "Мертвая зона датчика (Deadzone):",
        "Отсекает тики с mag <= dz.",
        "0.00: ловит каждый 1-пкс импульс.",
        "0.50-1.10: убирает фантомное",
        "  ползание курсора в покое,",
        "  если шляпка уставшая.",
    ],
    "micro-step": [
        "Попиксельный старт (Micro-Step):",
        "После паузы (>110 мс) первый",
        "слабый тик зажимается в 1 пкс:",
        "  [пауза] -> касание -> ровно 1 пкс",
        "  далее   -> полная кривая скорости",
        "0.00: выкл | 0.75-1.00: ювелирное",
        "  попадание в рамки и чекбоксы.",
    ],
    "vec-smooth": [
        "Радиальное сглаживание угла:",
        "  без: _/- (лесенка 1:0, 1:1)",
        "  с:   --- (ровная диагональ)",
        "Выравнивает вектор на пологих",
        "углах, автоматически отключаясь",
        "на резких поворотах и фликах.",
        "0.00: выкл | 0.60-0.80: оптимум.",
    ],
    "ortho-damp": [
        "Коридор доводки (Ortho Corridor):",
        "  курс:  ================>",
        "  дрожь:  ^v (гасится поперек)",
        "Подавляет боковое рыскание",
        "перпендикулярно курсу движения,",
        "не трогая продольную скорость.",
        "0.00: выкл | 0.35-0.65: рельсы.",
    ],
    "spline-up": [
        "Сплайн-апскейл (Catmull-Rom):",
        "Достраивает гладкую дугу по 3",
        "последним точкам датчика Elan,",
        "превращая ломаную в плавную",
        "кривую без срезания углов.",
        "0.00: ломаная | 0.45-0.65: дуга.",
    ],
    "snapback-ms": [
        "Защита от отскока (Anti-Snapback):",
        "После резкого броска резинка",
        "шляпки пружинит назад на 1 тик:",
        "  бросок ======> | <-- отскок",
        "Окно (мс) игнорирует этот тик.",
        "0: выкл | 30-45 мс: чистый стоп.",
    ],
    "y-ratio": [
        "Пропорция осей (Y-Axis Ratio):",
        "Множитель вертикали Y к X.",
        "1.00: 1:1 как отдает датчик.",
        "1.12-1.18: компенсирует широкий",
        "  экран 16:9 (круг пальцем =",
        "  ровный круг на мониторе).",
    ],
    "up-boost": [
        "Баланс вверх/вниз (Up Boost):",
        "Действует только при dy < 0.",
        "< 1.00 (0.85): ослабить толчок",
        "  от себя (на низкопрофильном).",
        "1.00: нейтрально (центр шкалы).",
        "> 1.00 (1.15): усилить ход вверх.",
    ],
    "right-boost": [
        "Баланс право/лево (Right Boost):",
        "Действует только при dx > 0.",
        "< 1.00 (0.90): приглушить право.",
        "1.00: нейтрально (центр шкалы).",
        "> 1.00 (1.12): компенсировать",
        "  отведение указательного пальца.",
    ],
    "scroll-speed": [
        "Плавный Hi-Res скролл (СКМ):",
        "120 ед. = 1 щелчок колеса.",
        "Встроена жесткая фиксация оси",
        "X или Y (не уводит вбок).",
        "0.00: выкл (отдать СКМ в DE).",
        "0.80-1.40: попиксельный ход.",
    ],
    "mid-debounce-ms": [
        "Антидребезг кнопки СКМ (мс):",
        "  контакт: [===_===] -> [=======]",
        "Склеивает микро-разрывы микрика",
        "под пробелом при ослаблении",
        "нажима во время скролла.",
        "55-75 мс: нет ложных вставок.",
    ],
    "mid-max-ms": [
        "Макс. время среднего клика (мс):",
        "  тап < 260 мс  -> средний клик",
        "  удержание > 260 мс -> отмена",
        "Защищает от случайной вставки",
        "PRIMARY-буфера, если зажал СКМ",
        "и передумал скроллить.",
    ],
    "hz": [
        "Частота опроса/вывода (Hz):",
        "Частота отправки микрошагов в",
        "Wayland (шаг EMA нормирован).",
        "240-250 Гц: кратно 60 Гц экрану",
        "  X390 (оптимум по CPU/плавности).",
        "480 Гц: ультра-дробление шага.",
    ],
}

def draw_help_panel(win, key, val):
    _, w = win.getmaxyx()
    start_x = 59
    if w <= start_x + 18:
        return
    box_w = min(42, w - start_x - 2)
    lines = PARAM_HELP.get(key, [])
    safe_addstr(win, 4, start_x, "+" + "-" * (box_w - 2) + "+", curses.color_pair(1))
    title = f" Info: {key} ({val}) "
    safe_addstr(win, 4, start_x + 2, title[:box_w - 4], curses.A_BOLD | curses.color_pair(1))
    for row in range(10):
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
    saved_pct, saved_mode, saved = load_current()
    tm_pct, tm_mode, vals = dict(saved_pct), dict(saved_mode), dict(saved)
    tab_idx, idx, dirty = 0, 0, False
    status = "Ready (4 tabs + local morph)"
    apply_live(vals)
    try:
        while True:
            _, base_params = TABS[tab_idx]
            has_morph = tab_idx in TAB_MORPHS
            params = ([("morph", "Morph (%)", 50, 0, 100, 1, 10, True)] + base_params) if has_morph else base_params
            idx %= len(params)
            stdscr.erase()
            safe_addstr(stdscr, 1, 2, "Elan TrackPoint Unified Tuner", curses.A_BOLD | curses.color_pair(1))
            safe_addstr(stdscr, 2, 2, "Tab: tab | m: morph mode | j/k: select | h/l: step | e: type", curses.A_DIM)
            safe_addstr(stdscr, 3, 2, "Enter: apply | 1-4: presets | r: reset | s: save to nix | q: quit", curses.A_DIM)
            safe_addstr(stdscr, 4, 2, "Tabs:", curses.color_pair(3))
            tx = 8
            for ti, (tname, _) in enumerate(TABS):
                tag = " " + tname + " "
                attr = (curses.A_REVERSE | curses.A_BOLD | curses.color_pair(1)) if ti == tab_idx else curses.A_DIM
                safe_addstr(stdscr, 4, tx, tag, attr)
                tx += len(tag) + 1
            for row_i, (key, label, _, vmin, vmax, step, big, is_int) in enumerate(params):
                v = tm_pct[tab_idx] if key == "morph" else vals[key]
                ratio = max(0.0, min(1.0, (v - vmin) / (vmax - vmin)))
                filled = int(round(ratio * 24))
                bar = "#" * filled + "-" * (24 - filled)
                v_str = f"{int(v):4d}" if is_int else f"{v:6.2f}"
                if key == "morph":
                    mname = get_morph_name(tab_idx, tm_mode[tab_idx])
                    label = f"Morph ({mname})"
                safe_addstr(stdscr, 6 + row_i, 2, f" {label:<18} [{bar}] {v_str} ", curses.A_REVERSE | curses.A_BOLD if row_i == idx else 0)
            cur_row = params[idx]
            cur_key = cur_row[0]
            cur_val = tm_pct[tab_idx] if cur_key == "morph" else vals[cur_key]
            draw_help_panel(stdscr, cur_key, cur_val)
            footer_y = 14
            p_bar = "  ".join("[" + k + "] " + v[0] for k, v in PRESETS.items())
            safe_addstr(stdscr, footer_y, 2, f"Presets: {p_bar}"[:55], curses.color_pair(3))
            safe_addstr(stdscr, footer_y + 1, 2, f"Status: {status}"[:55], curses.color_pair(3 if dirty else 2))
            stdscr.refresh()
            ch = stdscr.getch()
            if ch in (-1, curses.KEY_RESIZE): continue
            key, label, _, vmin, vmax, step, big, is_int = params[idx]
            if ch in (ord("q"), ord("Q"), 27): break
            elif ch in (9, ord("]")):
                tab_idx = (tab_idx + 1) % len(TABS); idx = 0
            elif ch in (curses.KEY_BTAB, ord("[")):
                tab_idx = (tab_idx - 1) % len(TABS); idx = 0
            elif ch in (ord("m"), ord("M")) and has_morph:
                m_idx = tm_mode[tab_idx] + 1
                tm_mode[tab_idx] = m_idx
                m_pct = tm_pct[tab_idx]
                apply_tab_morph(vals, tab_idx, m_pct, m_idx)
                mname = get_morph_name(tab_idx, m_idx)
                dirty = True; status = f"Morph: {mname} ({m_pct}%)"
            elif ch in (curses.KEY_UP, ord("k"), ord("K")): idx = (idx - 1) % len(params)
            elif ch in (curses.KEY_DOWN, ord("j"), ord("J")): idx = (idx + 1) % len(params)
            elif ch in (curses.KEY_LEFT, ord("h"), curses.KEY_SLEFT, ord("H")):
                cur = tm_pct[tab_idx] if key == "morph" else vals[key]
                nv = max(vmin, cur - (big if ch in (curses.KEY_SLEFT, ord("H")) else step))
                nv = int(round(nv)) if is_int else round(nv, 4)
                if key == "morph":
                    tm_pct[tab_idx] = nv
                    apply_tab_morph(vals, tab_idx, nv, tm_mode[tab_idx])
                else:
                    vals[key] = nv
                dirty = True; status = f"Pending: {label} = {nv}"
            elif ch in (curses.KEY_RIGHT, ord("l"), curses.KEY_SRIGHT, ord("L")):
                cur = tm_pct[tab_idx] if key == "morph" else vals[key]
                nv = min(vmax, cur + (big if ch in (curses.KEY_SRIGHT, ord("L")) else step))
                nv = int(round(nv)) if is_int else round(nv, 4)
                if key == "morph":
                    tm_pct[tab_idx] = nv
                    apply_tab_morph(vals, tab_idx, nv, tm_mode[tab_idx])
                else:
                    vals[key] = nv
                dirty = True; status = f"Pending: {label} = {nv}"
            elif ch in (ord("e"), ord("E")):
                cur = tm_pct[tab_idx] if key == "morph" else vals[key]
                nv = prompt_value(stdscr, label, cur, vmin, vmax, is_int)
                if nv is not None:
                    if key == "morph":
                        tm_pct[tab_idx] = nv
                        apply_tab_morph(vals, tab_idx, nv, tm_mode[tab_idx])
                    else:
                        vals[key] = nv
                    dirty = True; status = f"Pending: {label} = {nv}"
            elif ch in (10, 13, curses.KEY_ENTER): apply_live(vals); dirty = False; status = "Applied live!"
            elif 49 <= ch <= 52 and chr(ch) in PRESETS:
                pname, pvals = PRESETS[chr(ch)]; vals.update(pvals); apply_live(vals); dirty = False; status = f"Preset: {pname}"
            elif ch in (curses.KEY_BACKSPACE, 127, 8):
                if key == "morph":
                    tm_pct[tab_idx] = saved_pct[tab_idx]
                    tm_mode[tab_idx] = saved_mode[tab_idx]
                    apply_tab_morph(vals, tab_idx, tm_pct[tab_idx], tm_mode[tab_idx])
                else:
                    vals[key] = saved[key]
                dirty = True; status = f"Reset {label}"
            elif ch in (ord("r"), ord("R")):
                tm_pct, tm_mode, vals = dict(saved_pct), dict(saved_mode), dict(saved)
                apply_live(vals); dirty = False; status = "Reset to saved"
            elif ch in (ord("s"), ord("S")):
                if dirty: apply_live(vals); dirty = False
                save_to_repo(tm_pct, tm_mode, vals)
                saved_pct, saved_mode, saved = dict(tm_pct), dict(tm_mode), dict(vals)
                status = "Saved to thin/default.nix!"
    finally:
        subprocess.run(["sudo", "pkill", "-9", "-x", "tp-tui-bin"], stderr=subprocess.DEVNULL)
        if os.path.exists(TMP_BIN): os.remove(TMP_BIN)
        subprocess.run(["sudo", "systemctl", "start", "trackpoint-smooth"], stderr=subprocess.DEVNULL)

if __name__ == "__main__":
    curses.wrapper(main)

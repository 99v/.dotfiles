# ThinkPad Hardware, Power & LED Daemon

## Power & Thermals (`nixos/hosts/common-laptop.nix` + `{thin,fat}/default.nix`)
- **TLP:** Battery charge thresholds `72%`–`82%`; `CPU_BOOST_ON_BAT = 0`, `CPU_MAX_PERF_ON_BAT = 80`, `PCIE_ASPM_ON_BAT = "powersupersave"`.
- **Undervolt (`services.undervolt`):** `coreOffset = -70`, `uncoreOffset = -70`, `gpuOffset = -35`, `p1 = 20W (28s)`, `p2 = 30W (2.0s)`, thermal trip point `temp = 85` °C.
- **Cooling (`services.thinkfan`):** Custom fan curve reading `/proc/acpi/ibm/thermal` (`0` up to 58°C, max `7` above 74°C).
- **Memory & OOM (`boot.nix`):** `zramSwap` (zstd, 50%, priority 100) + 16GB `/var/lib/swapfile`, `vm.swappiness = 150`. `earlyoom` kills heavy compilers/nix-daemon before Sway/terminals.

## Power Button LED Daemon (`nixos/hosts/scripts/thinkpad-daemon.go`)
- `/proc/acpi/ibm/led` permissions set to `0664 root:users` via `tmpfiles` and restored on resume by `thinkpad-led-resume.service`.
- User systemd service `thinkpad-daemon` listens to Sway IPC (`i3ipc` `INPUT` events):
  - **Russian layout active:** LED `0 on`.
  - **US layout active:** LED `0 off`.
  - **Battery < 15% (Discharging):** pulses `0 blink` for 1.5s every 15s.
  - **`SIGUSR1`:** forces immediate layout resync (used by `ai.nix` and `CodeCompanion` after LLM streaming finishes).
## Elan TrackPoint Smoother (`nixos/hosts/scripts/trackpoint-smooth.c`)
- **Проблема:** Контроллер Elan на `thin` (ThinkPad X390) имеет низкую частоту опроса (~40–60 Гц) и грубое квантование шага, из-за чего при стандартном ускорении `libinput` курсор перескакивает через пиксели.
- **Принцип работы:** Демон эксклюзивно захватывает физическое устройство (`EVIOCGRAB`), рассчитывает нелинейный/линейный множитель `gain = min(max_gain, base + slope * mag^power)` и сглаживает смещение по времени (EMA + sub-pixel accumulator) на частоте `--hz` в виртуальное устройство `6127:24585:Elan_TrackPoint_Smooth` (`/dev/uinput`).

### Ручная сборка и запуск для тюнинга
```bash
gcc -O2 nixos/hosts/scripts/trackpoint-smooth.c -lm -o /tmp/tp-smooth
sudo pkill -9 -x tp-smooth 2>/dev/null || true; sleep 0.2
sudo /tmp/tp-smooth --hz 250 --alpha 0.41 --base 2.50 --slope 0.98 --power 0.88 --max-gain 12.0 --deadzone 0.0 --y-ratio 1.15 >/tmp/tp.log 2>&1 &
sleep 0.3 && swaymsg -q 'input "6127:24585:Elan_TrackPoint_Smooth" pointer_accel -0.65; input "6127:24585:Elan_TrackPoint_Smooth" accel_profile flat' && cat /tmp/tp.log
```

### CLI-параметры
- `--hz` *(по умолчанию `250`, `30..1000`)* — частота отправки интерполированных микрошагов в `uinput`.
- `--alpha` *(по умолчанию `0.22`, `0.01..1.0`)* — коэффициент сглаживания EMA: меньше (`0.20`) = более плавный/вязкий ход; больше (`0.40–0.48`) = более резкий отклик без инерции.
- `--base` *(по умолчанию `0.65`)* — базовый множитель на слабом старте (`mag = 1`); отвечает за попиксельную наводку.
- `--slope` *(по умолчанию `0.55`)* — коэффициент разгона при увеличении давления на трекпоинт.
- `--power` *(по умолчанию `1.0`)* — показатель степени кривой (`1.0` — строго линейный рост; `< 1.0` — быстрый старт и пологий верх; `> 1.0` — прогрессивный рывок).
- `--max-gain` *(по умолчанию `12.0`)* — жёсткий потолок множителя скорости (защита от перелётов через экран).
- `--deadzone` *(по умолчанию `0.0`)* — порог отсечения паразитного дрейфа датчика в покое.
- `--y-ratio` *(по умолчанию `1.0`)* — компенсация вертикальной оси (`1.15` выравнивает усилие вверх-вниз на экранах 16:9).

### Проверенные пресеты (в связке с `pointer_accel -0.65` .. `-0.75` в Sway/Niri)
- **Сбалансированный («золотая середина» — быстрый, точный, без инерции):**
  `--hz 250 --alpha 0.41 --base 2.50 --slope 0.98 --power 0.88 --max-gain 12.0 --deadzone 0.0 --y-ratio 1.15` *(в Sway: `pointer_accel -0.65`)*
- **Высокая отзывчивость (максимально лёгкий и быстрый ход):**
  `--hz 250 --alpha 0.48 --base 2.80 --slope 1.15 --power 0.90 --max-gain 14.0 --deadzone 0.0 --y-ratio 1.15` *(в Sway: `pointer_accel -0.55`)*
- **Попиксельная точность с зажатым потолком (лёгкий старт, спокойный верх):**
  `--hz 250 --alpha 0.30 --base 1.80 --slope 0.35 --power 0.75 --max-gain 6.2 --deadzone 0.0 --y-ratio 1.15` *(в Sway: `pointer_accel -0.75`)*

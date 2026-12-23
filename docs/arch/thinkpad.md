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
- **Архитектура:** Системный сервис `trackpoint-smooth.service` (только на `thin`, `Nice = -15`) эксклюзивно захватывает физический TrackPoint (`EVIOCGRAB`), вычисляет коэффициент `gain = min(max_gain, base + slope * mag^power)` и сглаживает движение по времени (EMA + sub-pixel accumulator) на частоте `--hz` в виртуальное устройство `6127:24585:Elan_TrackPoint_Smooth` (`/dev/uinput`).
- **Интеграция с Wayland (`libinput`):** Поскольку `common-laptop.nix` задаёт `services.libinput.mouse.accelSpeed = "1"`, для виртуального устройства в `config/sway/config` прописаны `pointer_accel -0.55` и `accel_profile flat` (диапазон `pointer_accel` в Sway/libinput ограничен `[-1.0 .. 1.0]`).

### Ручная сборка и запуск для живого тюнинга
```bash
sudo systemctl stop trackpoint-smooth
gcc -O2 nixos/hosts/scripts/trackpoint-smooth.c -lm -o /tmp/tp-smooth
sudo pkill -9 -x tp-smooth 2>/dev/null || true; sleep 0.2
sudo /tmp/tp-smooth --hz 250 --alpha 0.42 --base 3.10 --slope 0.45 --power 1.0 --max-gain 9.5 --deadzone 0.0 --y-ratio 1.15 >/tmp/tp.log 2>&1 &
sleep 0.3 && swaymsg -q 'input "6127:24585:Elan_TrackPoint_Smooth" pointer_accel -0.55; input "6127:24585:Elan_TrackPoint_Smooth" accel_profile flat' && cat /tmp/tp.log
```

### CLI-параметры (с рабочими диапазонами)
- `--hz` *(дефолт `250`, жёсткий лимит `30..1000`)* — частота отправки микрошагов в `uinput` (`250` = тик каждые 4 мс).
- `--alpha` *(дефолт `0.42`, жёсткий лимит `0.01..1.0`)* — коэффициент сглаживания EMA: `0.20` = вязкий/плавный ход; `0.40–0.48` = резкий отклик без инерции; `1.0` = без сглаживания.
- `--base` *(дефолт `3.10`, диапазон `0.5..4.0`)* — базовый множитель на слабом старте (`mag = 1`); выше `3.5` (при `pointer_accel -0.55`) появляется проскок через пиксели.
- `--slope` *(дефолт `0.45`, диапазон `0.0..1.5`)* — добавка скорости при сильном давлении (`0.0` = полностью плоская характеристика).
- `--power` *(дефолт `1.0`, диапазон `0.5..1.5`)* — степень кривой (`1.0` — линейный рост; `< 1.0` — быстрый старт и пологий верх; `> 1.0` — прогрессивный рывок).
- `--max-gain` *(дефолт `9.5`, диапазон `3.0..18.0`)* — потолок множителя скорости (защита от перелётов через экран).
- `--deadzone` *(дефолт `0.0`, диапазон `0.0..2.0`)* — порог отсечения шума (`1.1` гасит паразитные единичные тики дрейфа).
- `--y-ratio` *(дефолт `1.15`, диапазон `0.8..1.4`)* — множитель вертикальной оси (`1.15` выравнивает усилие вверх-вниз на экранах 16:9).

### Проверенные пресеты (в связке с `pointer_accel` в Sway)
- **Активный (текущий дефолт — быстрый старт + линейный разгон на сильном нажатии):**
  `--hz 250 --alpha 0.42 --base 3.10 --slope 0.45 --power 1.0 --max-gain 9.5 --deadzone 0.0 --y-ratio 1.15` *(Sway: `pointer_accel -0.55`)*
- **Сбалансированный («золотая середина» — чуть мягче старт, активнее разгон):**
  `--hz 250 --alpha 0.41 --base 2.50 --slope 0.98 --power 0.88 --max-gain 12.0 --deadzone 0.0 --y-ratio 1.15` *(Sway: `pointer_accel -0.65`)*
- **Почти плоский (минимальная зависимость от силы нажатия):**
  `--hz 250 --alpha 0.40 --base 2.40 --slope 0.08 --power 1.0 --max-gain 4.0 --deadzone 0.0 --y-ratio 1.15` *(Sway: `pointer_accel -0.75`)*
- **Высокая отзывчивость (максимально лёгкий и быстрый ход):**
  `--hz 250 --alpha 0.48 --base 2.80 --slope 1.15 --power 0.90 --max-gain 14.0 --deadzone 0.0 --y-ratio 1.15` *(Sway: `pointer_accel -0.55`)*
- **Попиксельная точность с зажатым потолком:**
  `--hz 250 --alpha 0.30 --base 1.80 --slope 0.35 --power 0.75 --max-gain 6.2 --deadzone 0.0 --y-ratio 1.15` *(Sway: `pointer_accel -0.75`)*

### Диагностика и управление сервисом
- Статус и параметры запуска: `systemctl status trackpoint-smooth`
- Список устройств ввода в Sway: `swaymsg -t get_inputs | grep -A 10 -i trackpoint`
- Перезапуск сервиса: `sudo systemctl restart trackpoint-smooth`

# Roadmap & Backlog (PLANNING ONLY)

> [!WARNING]
> **ТОЛЬКО БЭКЛОГ (НЕ РЕАЛИЗОВАНО).** Всё, что описано в этом файле (кроме отмеченных `[x]`), является планами на будущее. Не ссылайся на эти пункты как на существующий код или активные модули.

## 1. Качество кода и CI (`GitHub Actions`)
- [x] Добавить базовый workflow при каждом пуше в репозиторий (`.github/workflows/ci.yml`):
  - Проверка оценки и структуры флейка (`nix flake check ./nixos --no-build`).
  - Единое форматирование кода (`nixfmt-rfc-style`).
  - Статический анализ (`statix`, `deadnix`).

## 2. Масштабирование под несколько хостов
- [ ] **Модульный флейк (`flake-parts` или `snowfall-lib`):** при добавлении второго хоста (сервер или десктоп) уйти от ручного проброса `inputs` и `specialArgs` в пользу независимых модулей флейка.
- [ ] **Базовый профиль `common` / `laptop`:** вынести общие настройки (`boot`, `zram`, базовые сервисы) из `thinkpad.nix`, чтобы не дублировать их на новых машинах.

## 3. Стерильность системы (`Impermanence`)
- [ ] Перевести корневую файловую систему (`/`) в `tmpfs` (оперативную память) с полной очисткой при каждой перезагрузке.
- [ ] **Цель:** абсолютная воспроизводимость и отсутствие накопленного мусора, старых логов, кэшей и случайных правок в `/etc` и `/var`.
- [ ] Настроить модуль `impermanence` для сохранения только явно указанных директорий (`/home`, `/var/lib/libvirt`, `/var/lib/iwd`, `/etc/ssh`).

## 4. Интеграция периферии и мультидисплея в NixOS (`XREAL 1S` + KVM)
- [ ] **Профиль внешнего дисплея (`kanshi`):** настроить правила отключения `eDP-1` и масштабирования при подключении очков/монитора.
- [ ] **Геймпад `8BitDo Ultimate 2` (`nixos/hosts/fat/default.nix`):** добавить `udev`-правило `hidraw` (`2dc8:6012`, `TAG+="uaccess"`).
- [ ] **Программный KVM без видеостриминга (`lan-mouse` / `input-leap`) под XREAL 1S (`thin` -> `fat` поверх `10.100.0.0/30`):**
  - Видео (`3840x1200@120Hz`) идёт напрямую с `fat` (Radeon 780M) в очки `XREAL 1S` по USB-C DP Alt Mode (`Sunshine`/`Moonlight` не требуются); `thin` (`10.100.0.2`) транслирует только ввод (клавиатура + 240Hz `trackpoint-smooth`) на `fat` (`10.100.0.1`) с опциональным отключением `eDP-1` на `thin` (`XF86Display`).
  - Использовать нативный Wayland KVM `pkgs.lan-mouse` (или `pkgs.input-leap` через `libei`) и добавить имя его виртуальной клавиатуры в `linux-dev-names-exclude` в `nixos/hosts/fat/kanata.kbd` (детали и чек-лист — в `~/ai/projects/dual-thinkpad-xr/docs/todo.md`).

## 5. Прокачка локального AI-стека (оптимизация под 4k контекст)
- [x] **Защита от переполнения контекста:** добавить в `_ai_query` (`nixos/modules/programs/ai.nix`) автоматическую обрезку длинных входных потоков (например, `head -c 11000` + предупреждение в `stderr`).
- [ ] **Флаг `-a` / `--arch` в `ai()`:** быстрое подключение файлов из `docs/arch/` (`thinkpad`, `shell`, `desktop`) к запросу без ручного `cat`.
- [ ] **Единые роли в Neovim (`CodeCompanion`):** прокинуть шаблоны из `docs/prompts/` в библиотеку промптов редактора.
- [ ] **Максимизация локального AI под `P14s Gen 5` (64 ГБ RAM + Radeon 780M):**
  - Вынести `threads`, `contextSize` (`16384`–`32768`) и `draftModelPath` в опции `mySystem.ai` (`nixos/modules/programs/ai.nix`).
  - Перевести `llama-server` на GPU-бэкенд (`llama-cpp-vulkan` или `llama-cpp-rocm` с `HSA_OVERRIDE_GFX_VERSION=11.0.0` + расширение GTT через `amdgpu.gttsize`) для ускорения Prefill в 3–5 раз.
  - Включить аппаратные ускорители рантайма: **Speculative Decoding** (`--model-draft` на `Qwen2.5-Coder-0.5B/1.5B` для +30–60% скорости генерации), **Flash Attention (`-fa`)** и квантизацию KV-кэша (**`-ctk q8_0 -ctv q8_0`**).
  - Перейти на `Qwen2.5-Coder-14B-Instruct` / `Qwen3-30B-A3B` (MoE) как основную модель + флаг `-H` (`32B`) для тяжёлого код-ревью (`aic`).
  - Поднять `PLATFORM_PROFILE_ON_AC = "performance"` в `nixos/hosts/p14s/default.nix` для максимальных частот iGPU и контроллера памяти LPDDR5X на зарядке.
  - Протестировать локальный агентный воркфлоу (`CodeCompanion` с инструментами / `opencode` / `aider`) поверх `llama-server` (контекст `24576`, Vulkan `-ngl 99` на Radeon 780M):
    - Вынести/увеличить лимит `max_tokens: 1024` в `_ai_query` (`nixos/modules/programs/ai.nix`), чтобы не обрезать генерацию целых Nix-модулей.
    - Подключить `AGENTS.md` (см. раздел 10) с ролевой моделью (Архитектор / Диагност / Документалист) и guardrails: точечный поиск через `rg` вместо полного дампа, обязательная валидация через `nixfmt` + `nh os build` (`nrb`), запрет на правку `hardware.nix` и `git push` без подтверждения.
    - Снять жёсткий лимит `max_tokens: 1024` в `_ai_query` (`nixos/modules/programs/ai.nix`) для генерации полных модулей и патчей.
    - Подключить `AGENTS.md` (из `docs/context.md`) с жёсткими guardrails: агент использует `rg`/чтение файлов вместо полного дампа, проверяет правки только через `nh os build` (`nrb`) и не запускает `nh os switch` (`nrs`) без ручного подтверждения.

- [ ] **Проверить `gpuAccel = true` на `fat` (Radeon 780M):** при проблемах с ROCm переключить оверлей на `pkgs.llama-cpp.override { vulkanSupport = true; }` (работает без `HSA_OVERRIDE_GFX_VERSION` и динамически использует GTT-память при 512 МБ UMA в BIOS).
- [ ] **Подгрузить тяжёлые модели для `fat` (`~/.local/share/llama-models/`):** `Qwen3-30B-A3B-Q4_K_M.gguf` (~18.5 ГБ) и `Gemma-3-27B-It-Q4_K_M.gguf` (~17 ГБ).
- [ ] **Синхронизировать `max_input_tokens` в `aichat`:** поднять лимит до `16384` в `config/aichat/config.yaml` (или сделать хост-зависимый профиль) под контекст `fat`.

## 6. Декларативность пользовательских конфигов и ревизия пакетов
- [x] **Версионирование Git-хуков:** вынести `pre-commit` хук генерации `docs/system-dump.md` в `scripts/pre-commit` и настроить `core.hooksPath` для работы из коробки на новых хостах.
- [x] **Перенос конфигов `~/.config` в `.dotfiles`:** затрекать конфигурации `sway`, `waybar` и основного терминала в репозиторий (подготовка к `Impermanence` и мультихосту).
- [ ] **Аудит и чистка дублей в `packages/`:** оставить по 1–2 проверенных инструмента в каждой категории (`cli.nix`, `gui.nix`, `fonts.nix`) вместо 3–4 дублирующих терминалов, просмотрщиков и буферов обмена.

## 7. Оптимизация ресурсов и демонов (On-Demand)
- [x] **Ручной запуск `llama-server` (`nixos/modules/programs/ai.nix`):** убрать `wantedBy = [ "default.target" ]`, чтобы не держать ~2.2 ГБ RAM на старте сессии; запускать по `ai-on` или клику по `custom/sys` в Waybar.
- [x] **Отключение автозапуска `gns3-server` (`nixos/modules/programs/net-lab.nix`):** перевести `gns3-server` в ручной режим (`wantedBy = lib.mkForce [ ]`), чтобы фоновый сервер лаб стартовал только при запуске `gns3`.
- [x] **Отказ от внешнего `ps` в `waybar-widgets.go`:** заменить ежесекундный спавн `ps` в `runCPU()` и `runMem()` на прямое чтение `/proc/[pid]/stat` и `/proc/[pid]/statm`.

## 8. Рефакторинг пользовательских конфигов (`config/`) и синхронизация
- [ ] **Общий центральный HUD (`waybar-widgets hud`):** собрать все карточки (`CPU`, `MEM`, `DISK`, `BAT`, `NET`, `AUDIO`, `SYS`) в сетку 2×3 в плавающем окне `foot` по центру экрана (`Mod+i`).
- [ ] **Унификация тем и курсоров GTK (`config/gtk-{3.0,4.0}/settings.ini`):** исправить `gtk-application-prefer-dark-theme=1` и привести `gtk-cursor-theme-name` к `Bibata-Modern-Classic` (как в `wayland.nix`, `sway` и `niri`).
- [ ] **Чистка `config/mpv/`:** проверить дублирование `config/mpv/scripts/osd_clock.lua` (содержит код `torque-progressbar`, хотя `main.conf` уже есть в `script-opts/`).
- [ ] **Унификация сигналов и просмотрщиков в `config/sway/config` и `config/waybar/config`:**
  - Заменить `feh` в `Mod+c` на `swayimg` (единый просмотрщик с `yazi.toml`).
  - Привести сигналы обновления Waybar к единому `pkill -RTMIN+10 -x .waybar-wrapped`.
  - Добавить лимит громкости `-l 1.5` на скролл `custom/audio` в `config/waybar/config`.
- [ ] **Сверить `docs/tools.md` с актуальными биндами:** актуализировать описание хоткеев `sway`, `niri`, `imv` и `yazi`.
- [ ] **Синхронизация окружения D-Bus в `config/niri/config.kdl`:** добавить `spawn-at-startup "dbus-update-activation-environment" "--systemd" "DISPLAY" "WAYLAND_DISPLAY" "XDG_CURRENT_DESKTOP=niri" "QT_QPA_PLATFORM=wayland"` для корректной работы `xdg-desktop-portal` на едином `dbus-broker` при переключении со Sway.

## 10. Усиление AI-контекста и документации репозитория
- [x] **Единый стандарт `AGENTS.md` и `.aipack`:** создан корневой `AGENTS.md` (+ симлинк `CLAUDE.md -> AGENTS.md`) и профиль `.aipack` для быстрой сборки контекста через `~/ai/pack.sh`.
- [x] **Расширить правила в `AGENTS.md`:** добавлены карта двух хостов (`thin`/`fat`), Anti-Hallucination опции Nixpkgs, `assert`-гарды, Flake Git-Index и карта быстрого релоада.
- [x] **Паспорт железа `docs/hardware-map.md`:** зафиксированы пути устройств, сенсоров, Thunderbolt P2P и LLM для `thin` и `fat`.
- [x] **Промпт `docs/prompts/refactor-nix.md`:** создан шаблон проверки отсутствия дублей, No Home Manager и `assert`-гардов.

## 11. Архитектурные практики NixOS (No Home Manager)
- [ ] **Единый пульт управления `nixos/settings.nix` (Nix as a variable injector):**
  - Вынести числовые параметры и пороги (таймауты `swayidle`/`swaylock`, пороги зарядки TLP, параметры `llama-server` для `thin` и `fat`) в `nixos/settings.nix` и прокинуть через `specialArgs`.
  - Генерировать `/etc/sway/vars.conf` (и переменные для Waybar) и подключать через `include /etc/sway/vars.conf` в `config/sway/config`.
- [ ] **Фабрика хостов `mkHost` в `flake.nix`:** заменить дублирующиеся блоки `nixosConfigurations.thin` / `fat` единым хелпером `mkHost`.
- [ ] **Единый источник тем и пресетов из `settings.nix`:**
  - Хранить словарь готовых палитр (`Tokyo Night`, `Oxocarbon`, `Gruvbox`) в `nixos/settings.nix` и генерировать набор `/etc/theme/<preset>/colors.{css,conf,rasi,yml}`.
  - Переключать активную тему на лету без пересборки (`nrs`) через переключение симлинка активного пресета и мгновенный релоад `sway`, `waybar` и `swaync`.
  - Встроить переключатель активной темы в TUI-пульт `sys-panel` (`Mod+i`) как отдельный селектор наряду с профилями питания.
- [ ] **Декларативный TUI-пульт управления (`sys-panel` на Go + Bubble Tea по `Mod+i`):**
  - **Zero-overhead архитектура:** интерактивный TUI в плавающем окне `foot` (0% CPU и 0 МБ RAM в простое) с Vim-навигацией (`hjkl`, стрелки, `Space`, `q`/`Esc`).
  - **Виджеты управления:** чекбоксы (`Turbo Boost`, `Max Fan`, `llama-server`, `gns3`/`libvirtd`, матрица `eDP-1`), радио-переключатели (`Platform Profile`, пороги АКБ `72–82%` ↔ `95–100%`) и слайдеры (`Brightness`, `Volume`, `CPU Max Perf %`).
  - **Пресеты и телеметрия:** быстрые сценарии в 1 нажатие (`[1] Silent`, `[2] Work`, `[3] Build`), кнопка `R` для сброса в дефолт TLP и живая строка в шапке с текущими ваттами (RAPL/BAT), температурой CPU, частотой и RPM кулера.
  - **Единый источник правды (`nixos/settings.nix`):** генерация `/etc/sys-panel.json` с учётом различий железа (`thin` Intel vs `fat` AMD), палитры Tokyo Night, автогенерация `security.sudo.extraRules` (`NOPASSWD`) и отправка сигналов `RTMIN` в Waybar после изменений.
- [ ] **Продвинутые практики NixOS (на рассмотрение):**
  - **Типизированная генерация конфигов (`pkgs.formats`):** использовать `(pkgs.formats.json { }).generate` / `toml` / `ini` вместо многострочных шаблонов `'' ... ''` для гарантии синтаксической валидности конфигов.
  - **Системные профили на лету (`specialisation`):** вынести тяжёлые режимы работы (например, `travel` без виртуализации/лаб и с жёстким лимитом питания) в `specialisation` с мгновенным переключением через `switch-to-configuration test` без пересборки.
  - **Изолированные микро-утилиты (`pkgs.writers`):** перевести кастомные скрипты на `writePython3Bin` / `writeDashBin` с автоматической проверкой синтаксиса при сборке и изолированными зависимостями.
  - **Cgroups-песочницы для прожорливого софта (`systemd-run --user --scope`):** запускать тяжёлые сборки, браузеры или LLM с жёсткими лимитами `MemoryMax` и `CPUWeight` для защиты Wayland-сессии от фризов.
  - **Авто-отчёт об изменениях после `nrs` (`nvd`):** выводить компактный дифф обновлённых пакетов в уведомление `notify-send` или в тело коммита после `flake update`.
- [ ] **На вырост (`agenix` / `sops-nix`):** шифрование секретов (VPN-конфиги, токены) прямо в репозитории с расшифровкой ключом хоста.

## 12. Тюнинг раскладки Kanata (`nixos/modules/programs/kanata/kanata.kbd`)
- [ ] **Проверить устройство ввода на `fat` (P14s Gen 5 AMD):** убедиться, что `/dev/input/by-path/platform-i8042-serio-0-event-kbd` совпадает с встроенной клавиатурой (при необходимости вынести путь `linux-dev` в опцию хоста `thin` / `fat`).
- [ ] **Добавить `caps-word`:** аккорд `(lsft rsft)` -> `(caps-word 2000)` для быстрого набора констант в `UPPER_SNAKE_CASE` без зажатия Shift.
- [ ] **Защита `Space -> Super` от ложных срабатываний при быстрой печати:** добавить `require-prior-idle` (например, `150` мс) или `tap-hold-release-keys` в `@mod` (`kanata.kbd`), чтобы исключить случайные срабатывания `lmet` при быстром наборе текста.
- [ ] **Скролл в навигационном слое `extra`:** добавить `mwheel-up` / `mwheel-down` для прокрутки без переноса руки на TrackPoint, а также проверить бинд физической клавиши `prtsc` между `ralt` и `rctl` на ThinkPad.

## 13. Оптимизация AI-контекста и точности генерации (на рассмотрение)
- [x] **Авто-экстракт хоткеев в `sync-docs.py`:** парсинг `bindsym` / `binds` из `config/sway/config` и `config/niri/config.kdl` в `AGENTS.md`.
- [x] **Скрипт точечного контекста (`ctx-slice`):** Zsh-функция в `ai.nix` для сборки в буфер обмена `AGENTS.md` + выбранных файлов.
- [x] **Замкнутый цикл исправления ошибок (`aif` в `ai.nix`):** захват `stderr` неудачного `nh os build` + `git diff` и отправка в `ain`.
- [x] **Фильтрация шума в `scripts/build-dump.sh`:** явно маркировать `docs/todo.md` как «только бэклог», чтобы LLM не путала планы с реализованным кодом.
- [ ] **Валидатор опций `nixpkgs` (Anti-Hallucination):** проверка актуальности ключевых опций NixOS (`hardware.graphics`, `services.displayManager.ly`, `services.libinput`) против текущего `flake.lock`.
- [x] **Жёсткие `assert`-гарды в `docs/prompts/nix.md`:** добавлено правило обязательной проверки якорей через `assert` и запрет лишнего рефакторинга.

## 14. Переход на тематические ветки от `main`
- [ ] **Отвязать конфиг и доки от ветки `refactor` после слияния в `main`:** обновить ссылки на дампы в `docs/handoff.md` и `docs/handoff-config.md` (`refs/heads/main`) и заменить жёсткий `refactor` в лидер-меню (`nixos/modules/programs/shell/leader.nix`, клавиша `m`) на fast-forward мердж текущей ветки в `main`.

## 12. Железо и обслуживание (Hardware & Migration)

- [ ] **Автопрофили экранов через `kanshi` (для XR/AR-очков и внешних мониторов):**
  - Подключить `kanshi` (`exec_always kanshi` в Sway или `systemd.user.services.kanshi`) и описать профили `docked` / `glasses` / `mobile` в `config/kanshi/config` (разрешение, частота, масштаб, отключение `eDP-1` при подключении очков по USB-C DisplayPort Alt Mode).
- [ ] **Баланс энергоэффективности и производительности на `fat` (Ryzen 7 PRO 8840HS + Radeon 780M):** развести профили TLP/EPP и `PLATFORM_PROFILE` между `AC` (`performance` / игровой/сборочный режим) и `BAT` (`low-power` / `power` без буста), протестировать `scx_lavd --autopower` и кривые кулера `thinkfan` под длительной 3D-нагрузкой.
- [ ] **Планировщик ядра `scx_lavd`, тюнинг памяти и SteamOS-оптимизации для AMD APU (`thin` и `fat`):**
  - Включить `services.scx = { enable = true; scheduler = "scx_lavd"; };` (`linuxPackages_latest` >= 6.12) для защиты UI/звука от микрофризов при сборках `nrs` и работе `llama-server`, улучшения 1% low FPS в играх и режима `autopower` на `thin`.
  - **Буферы записи I/O (`vm.dirty_bytes = 268435456`, `vm.dirty_background_bytes = 67108864` в `common-laptop.nix`):**
    - *Зачем:* по умолчанию ядро Linux выделяет под грязные страницы памяти процент от всей ОЗУ (на 64 ГБ это ~6–12 ГБ), после чего сбрасывает их на NVMe большими пачками, вызывая микрофризы в Wayland и 3D-вьюпорте. Фиксация лимитов в 256 МБ / 64 МБ (практика SteamOS / CachyOS) делает сброс кэша плавным и незаметным.
  - [x] **Лимиты сборки Nix (`nix.settings.max-jobs` / `cores`):** разведены для `fat` (`auto` / `0`) и `thin` (`1` / `4`).
  - **Оптимизации `fat` (Ryzen 7 PRO 8840HS + Radeon 780M) — зачем и почему:**
    - *`amd_pstate.epp_boost=1` (`boot.kernelParams`):* на мобильных Ryzen 8000-й серии активный драйвер `amd_pstate` иногда слишком медленно поднимает частоту после микропауз между кадрами; флаг разрешает аппаратный буст по EPP без роста потребления в простое.
    - *Потолок частоты CPU в `gamemode` (`4.0 ГГц` уже задано; точка перегиба V/F кривой Zen 4 — `3.8–4.1 ГГц`):* выше `4.1 ГГц` кривая напряжения/мощности Zen 4 (4 нм) резко уходит вверх (+8–12 Вт ради ~6% скорости), отбирая общий теплопакет PPT (28–35 Вт) у видеоядра Radeon 780M. Оставлять `4.0 ГГц` (или `3.8 ГГц` под тяжёлое 3D/Vulkan AI) оптимально для графики, тогда как от сети без нагрузки на iGPU (сборки `nrs`) нужен стоковый буст до `5.1 ГГц`.
    - *Вычистить неиспользуемый `pkgs.ryzenadj` из `nixos/hosts/fat/default.nix`:* на P14s Gen 5 AMD обращение `ryzenadj` к регистрам SMU поверх штатного ACPI `DYTC` вызывает `AE_AML_LOOP_TIMEOUT` и зависание драйвера `amdgpu` (`GPU Recovery Failed: -62`). Для чтения ватт, температур и частот утилита не нужна — всё уже читается безопасно через `sysfs`/`hwmon` (`watts-step.sh`, `waybar-widgets.go`, `btop`).
    - *3D / HUD и мониторинг iGPU (`pkgs.blender-hip`, `pkgs.nvtopPackages.amd`, `gamescope` FPS cap):* `blender-hip` даёт аппаратное ускорение рендера/деноизинга на Radeon 780M через ROCm/HIP; `nvtopPackages.amd` показывает загрузку видеоядра и GTT-памяти (из 64 ГБ ОЗУ) в реальном времени; запуск 3D/HUD окон через `gamescope -r 60` (или `-r 120`) ограничивает лишний рендер кадров выше герцовки экрана (приём Steam Deck), снижая нагрев и шум кулера.
    - *Проверить `/dev/ntsync` и связку `gamescopeSession` + `RADV` + `scx_lavd`.*
- [ ] **Компактные TUI и сетевые утилиты в `cli.nix` (из Garuda Sway и Kali/BlackArch):**
  - *Системные TUI для выпадающего терминала:* `dust` (анализ диска), `bluetui` (TUI для Bluetooth) и `impala` (TUI для `iwd`, если переходить с NetworkManager на iwd).
  - *Сетевая диагностика и сниффинг (под `learn-net.md`):* `bandwhich` (трафик по процессам в реальном времени), `termshark` / `tshark` (консольный Wireshark), `doggo` (цветной DNS-клиент), `gping` (графический ping) и `mitmproxy` (инспекция HTTP/HTTPS-трафика).

## 16. Домашний микро-сервер `oldie` (ThinkPad X250) и усилитель роутера Cudy (в планах)
- [ ] **Профиль хоста `nixos/hosts/oldie/default.nix`:** развернуть ThinkPad X250 (16 ГБ RAM, 256 ГБ SSD) как headless-сервер (`192.168.1.10`, гигабит по витой паре к Cudy) на базе общих модулей `~/.dotfiles` без GUI.
- [ ] **Усиление роутера Cudy WR3000S (Sidecar DNS + Crypto Offload):**
  - Поднять `AdGuard Home` / `Blocky` с полными списками фильтрации (включая телеметрию Smart TV) + фоллбэк на локальный DoH роутера Cudy на случай сна `oldie`.
  - Вынести тяжёлое шифрование туннелей (`AmneziaWG` / `sing-box` / `VLESS` с аппаратным AES-NI) на `oldie` через Policy-Based Routing с Cudy.
  - Настроить `Caddy` reverse-proxy с локальными доменами (`git.home`, `dns.home`, `tv.home`, `cache.home`).
  - Поднять приватный CLI-pastebin (`wastebin` или микро-сервис на Go с автоудалением TTL 24h и токеном на запись) за `Caddy` + обратным туннелем VPS — замена нестабильным `paste.rs` / `0x0.st` для передачи контекста в `pack.sh`.
- [ ] **Локальный Git-remote, Nix Binary Cache и S3:**
  - Системный пользователь `git` (`/var/lib/git`) для приватных репозиториев `~/ai` и автоматический ночной бэкап Cudy (`sync-router.sh`).
  - Кэш сборок `services.harmonia` для мгновенной раздачи пакетов на `thin` и `fat` по 1 Гбит/с LAN.
  - Лёгкий S3-совместимый сторадж (`Garage` / `MinIO`) и `Syncthing` для кросс-девайс синхронизации без облаков.
- [ ] **Хранение данных без хрупкого USB-RAID:** внутренний M.2 SSD под ОС/кэши/Git + внешний USB 3.0 SSD как изолированный том для репликации (`restic` / `borg` по расписанию вместо `mdadm` по USB).
- [ ] **Медиа и торренты для гостиной:** `Jellyfin` (с Intel Broadwell VA-API), `qBittorrent-nox` (перенести проброс порта `17776` на Cudy с `.176` на `.10`) и `Samba` (`/srv/media`).
- [ ] **Энергосбережение, ИБП-режим и умный сон (`WoL` + `rtcwake`):**
  - Пороги заряда АКБ `45–55%` в `TLP` (режим встроенного ИБП 24/7 без вздутия батареи) + работа с закрытой крышкой (`HandleLidSwitch=ignore`).
  - `Wake-on-LAN` (`enp0s25`) + алиас `wake-x250` на Cudy + прозрачный SSH-враппер пробуждения с `thin`/`fat`.
  - Автосон (`suspend`) при простое (нет активных SSH, закачек и стримов) и при отключении LAN-кабеля (`carrier == 0` > 60с) + ночной `rtcwake` (04:30) для бэкапов и обслуживания.
- [ ] **Двухконтурный лёгкий мониторинг угроз и здоровья (~45 МБ RAM, без тяжёлого Prometheus/Grafana):**
  - *Событийная безопасность (0 МБ в простое):* `pam_exec` пуш в Telegram при каждом SSH-входе (user, IP, ключ) + шаблон `systemd OnFailure=notify-tg@%n.service` для критичных юнитов + `CrowdSec` (`nftables` bouncer, общий бан-лист с Cudy).
  - *Здоровье и доступность:* `Uptime Kuma` (проверка `Cudy`, `wan`/`wan2`, `AdGuard`, `Jellyfin`, `qBittorrent`, `VPS`, SSL) + `Beszel` (~15 МБ Go-агент: температура CPU, `SMART` SSD, сеть `enp0s25`) + приём удалённого `syslog` с Cudy WR3000S.
- [ ] **Анализ угроз и эшелонированная защита (`Defense-in-Depth` для `oldie` + Cudy):**
  - *Изоляция сервисов (`systemd` Hardening):* запуск `qBittorrent`, `AdGuard`, `Caddy` с `ProtectSystem=strict`, `ProtectHome=yes`, `NoNewPrivileges=yes`, `PrivateDevices=yes`.
  - *Сегментация сети и ACL:* запрет доступа к `oldie` из гостевой сети (`192.168.10.0/24`), отдельный ACL для `XiaomiTVBox` (`192.168.1.192` — только `8096`/`445`, без `SSH`), вынос обратного туннеля VPS в отдельную зону файрвола на Cudy (без доступа к `192.168.1.1`).
  - *Hardening доступа:* `PasswordAuthentication = false`, `PermitRootLogin = "no"`, `git-shell` для пользователя `git`, `sshguard` + `CrowdSec` (обмен репутацией IP с Cudy).
  - *Обнаружение вторжений и алерты в Telegram:* `auditd` на критичные конфиги/ключи + `pam_exec` уведомление в ТГ при каждом SSH-логине + исходящий `nftables` egress-контроль (анти-флуд и блок `25/tcp`).
- [ ] **Дополнительные сценарии для `oldie` (на рассмотрение):**
  - *Аварийный шлюз при блэкаутах и обрыве обоих WAN:* использование двойной АКБ (Power Bridge) как ИБП на 4–8 часов + авто-подхват USB-тетеринга со смартфона с раздачей резервного `wan3` обратно в Cudy.
  - *Локальный staging-стенд `nix-dock` и `biz-poc`:* тестовый контур `modules/paas.nix` + `Caddy` для обкатки клиентских сайтов (`N-01`, `N-44`) до деплоя на боевые VPS.
  - *Ночной фоновый AI-воркер (`Batch LLM`):* запуск `Qwen2.5-7B-Q4_K_M` на CPU по будильнику `rtcwake` (04:30) для ночной суммаризации дайджестов (`intel-media-analysis`) и индексации документов.
  - *Офлайн-зеркало документации (`DevDocs`):* локальный справочник по Nix, Go, Python и Linux на случай полной потери внешнего канала.
  - *Экстремальный энерготюнинг Broadwell (< 3 Вт в простое):* `services.undervolt` для i5/i7-5xxxU, отключение неиспользуемых контроллеров (звук/камера/кардридер/Wi-Fi) в ядре.

## 17. Переименование репозитория `~/.dotfiles` -> `~/nixos-config` (на свежую голову)
- [ ] **Плавная миграция пути (`~/.dotfiles` -> `~/nixos-config`):**
  - Переместить `/home/user/.dotfiles` -> `/home/user/nixos-config` и временно оставить страховочный симлинк `ln -s /home/user/nixos-config /home/user/.dotfiles` на время пересборки `thin` и `fat`.
  - Обновить жестко заданные пути `~/.dotfiles` / `$HOME/.dotfiles` в `nixos/modules/programs/shell/zsh.nix` (`NH_FLAKE`), `nixos/modules/programs/ai.nix` (`ctx-slice`, `aif`), `nixos/modules/programs/shell/leader.nix`, `nixos/modules/core/users.nix` (`linkDotfiles`) и `cheats/*.cheat`.
  - Пересоздать симлинки `~/.config/*` (через `nrs`) и обновить `git remote set-url origin` на GitHub, после чего удалить страховочный симлинк `~/.dotfiles`.
  - На GitHub использовать встроенное переименование репозитория (`Settings -> General -> Repository name -> nixos-config`) без сброса Git-истории (сохраняет авто-редирект и лог архитектурных решений), предварительно влив ветку `refactor` в `main`.

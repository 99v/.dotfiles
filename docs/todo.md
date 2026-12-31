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

## 4. Аппаратный сетап и мобильное рабочее место (`XREAL 1S` + Dual ThinkPad)
- [ ] **Приобретение и проверка оптики:** заказать `XREAL 1S` (чип X1, нативный 3DoF/Ultrawide без софта), проверить совместимость USB-C DP Alt Mode, IPD и читаемость шрифтов в терминале (в пределах 15 дней возврата).
- [ ] **Профиль внешнего дисплея (`Wayland`):** настроить `kanshi` / правила мониторов для автоматического отключения встроенной матрицы ноутбука и выставления масштабирования (`scale`) при подключении очков.
- [ ] **Геймпад `8BitDo Ultimate 2` на `fat` (`nixos/hosts/fat/default.nix`):**
  - Добавить `udev`-правило доступа `hidraw` (`2dc8:6012`, `TAG+="uaccess"`) для работы гироскопа и задних лепестков в Steam Input (режим `DInput` на 2.4G донгле: `B + Home`).
  - Проверить прошивку 2.4G-донгла (избегать проблемной `1.05`, использовать `1.04` или `1.06+`).
- [ ] **Работа с закрытой крышкой (Clamshell mode):** добавить `services.logind.lidSwitchDocked = "ignore";` в базовый профиль `laptop`, чтобы убирать хост-ноутбук в сумку при подключённых очках.
- [ ] **Связка `P14s Gen 5` (Compute/Display) + `X390` (Input/Terminal):**
  - [x] Настроить прямое P2P-соединение по кабелю Thunderbolt 4 (`thunderbolt0`, статические IP) или локальный Wi-Fi 6/6E.
  - Развернуть программный KVM (`input-leap` с `libei`/порталами) для проброса клавиатуры и трекпоинта с `X390` на `P14s`, к которому подключены очки в режиме `3840x1200 @ 120Hz`.
  - Настроить резервный fallback-сценарий: подключение очков напрямую к `X390` (`60Hz` в Ultrawide) и сессию `Eternal Terminal` (`et`) / `mosh` + `tmux` до `P14s`.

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
- [ ] **Фабрика хостов `mkHost` в `nixos/flake.nix`:** заменить дублирующиеся блоки `nixosConfigurations.thin` / `fat` единым хелпером `mkHost`.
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

- [ ] **Миграция `thin` (ThinkPad X390) на Samsung 960 (через промежуточный образ на Samsung 850 PRO по USB):**
  - *Этап 1 (с Live-флешки):* проверить имена дисков (`lsblk -o NAME,SIZE,MODEL,TRAN`), смонтировать 2-й раздел 850 PRO (`sudo mount /dev/sdb2 /mnt/backup`) и снять сжатый образ старого SSD (`sudo dd if=/dev/sda bs=64M status=progress | zstd -T0 -3 > /mnt/backup/x390-nix.img.zst && sync && sudo umount /mnt/backup`).
  - *Этап 2 (железо):* отключить встроенную АКБ в BIOS (`Config -> Power -> Disable Built-in Battery`), заменить старый M.2 SSD на Samsung 960 (перенести термопрокладку), подключить ЗУ и загрузиться с Live-флешки.
  - *Этап 3 (разворачивание и расширение `ext4`):* смонтировать раздел с образом на `/mnt/backup`, залить образ на `/dev/nvme0n1` (`zstdcat /mnt/backup/x390-nix.img.zst | sudo dd of=/dev/nvme0n1 bs=64M conv=fsync status=progress`), расширить GPT и 2-й раздел (`sudo sgdisk -e /dev/nvme0n1 && sudo parted -s /dev/nvme0n1 resizepart 2 100% && sudo e2fsck -f /dev/nvme0n1p2 && sudo resize2fs /dev/nvme0n1p2`), перезагрузиться и выполнить `sudo fstrim -av`.
- [ ] **Автопрофили экранов через `kanshi` (для XR/AR-очков и внешних мониторов):**
  - Подключить `kanshi` (`exec_always kanshi` в Sway или `systemd.user.services.kanshi`) и описать профили `docked` / `glasses` / `mobile` в `config/kanshi/config` (разрешение, частота, масштаб, отключение `eDP-1` при подключении очков по USB-C DisplayPort Alt Mode).
- [ ] **Планировщик ядра `scx_lavd`, тюнинг памяти и SteamOS-оптимизации для AMD APU (`thin` и `fat`):**
  - Включить `services.scx = { enable = true; scheduler = "scx_lavd"; };` (`linuxPackages_latest` >= 6.12) для защиты UI/звука от микрофризов при сборках `nrs` и работе `llama-server`, улучшения 1% low FPS в играх и режима `autopower` на `thin`.
  - Прописать фиксированные лимиты записи в `boot.kernel.sysctl` (`vm.dirty_bytes = 268435456`, `vm.dirty_background_bytes = 67108864`, `vm.vfs_cache_pressure = 50`) для плавного I/O.
  - Настроить раздельные лимиты `nix.settings.max-jobs` / `cores` для `fat` (все ядра) и `thin` (ограничение по RAM/TDP).
  - *Оптимизации для `fat` (Ryzen 7 PRO 8840HS + Radeon 780M):* протестировать параметр ядра `amd_pstate.epp_boost=1` (устраняет просадки частот при коротких паузах потоков), проверить наличие `/dev/ntsync` в `linuxPackages_latest` (снижение оверхеда синхронизации в Proton) и обкатать связку `gamescopeSession` + `RADV` (Mesa) + `scx_lavd`.
- [ ] **Компактные TUI и сетевые утилиты в `cli.nix` (из Garuda Sway и Kali/BlackArch):**
  - *Системные TUI для выпадающего терминала:* `dust` (анализ диска), `bluetui` (TUI для Bluetooth) и `impala` (TUI для `iwd`, если переходить с NetworkManager на iwd).
  - *Сетевая диагностика и сниффинг (под `learn-net.md`):* `bandwhich` (трафик по процессам в реальном времени), `termshark` / `tshark` (консольный Wireshark), `doggo` (цветной DNS-клиент), `gping` (графический ping) и `mitmproxy` (инспекция HTTP/HTTPS-трафика).

## TrackPoint Smoother & TUI (Next Iteration)
- [ ] **Группировка TUI (4 вкладки со своим независимым морфом `m` и описанием каждой группы):**
  - `[1] Speed & Curve`: тяга, кривая разгона (`v1`/`v2`), двухзонный порог `Knee Threshold`, `Output Scale`.
  - `[2] Precision & Filters`: `Vector Angle`, `Aim Damping`, `Axis Snap`, `Snapback (ms)`, `Deadzone`, попиксельный замок **`Micro-Step Lock`** (шаг строго 1 пкс на слабом старте).
  - `[3] Hardware & Scroll`: `Frequency (Hz)`, `Y-Axis Ratio`, `Release Stop (ms)`, `Hi-Res Scroll` + окно среднего клика по нижней и верхней границам **`Mid-Click Min/Max (ms)`** (отсечка дребезга и случайной вставки при долгом удержании СКМ).
  - `[4] Ergonomics & Drift`: компенсация усилия пальца (**`Up Boost` / `Right Boost`**) и адаптивный **`Auto-Zero Drift`** после долгого удержания.
- [ ] **Полное сохранение состояния TUI (`TP_TUI_STATE`):** восстановление значений всех 4 групп и позиций/режимов их морфов при перезапуске `tp-tui.py`.

## 16. Домашний микро-сервер `oldie` (ThinkPad X250) и усилитель роутера Cudy (в планах)
- [ ] **Профиль хоста `nixos/hosts/oldie/default.nix`:** развернуть ThinkPad X250 (16 ГБ RAM, 256 ГБ SSD) как headless-сервер (`192.168.1.10`, гигабит по витой паре к Cudy) на базе общих модулей `~/.dotfiles` без GUI.
- [ ] **Усиление роутера Cudy WR3000S (Sidecar DNS + Crypto Offload):**
  - Поднять `AdGuard Home` / `Blocky` с полными списками фильтрации (включая телеметрию Smart TV) + фоллбэк на локальный DoH роутера Cudy на случай сна `oldie`.
  - Вынести тяжёлое шифрование туннелей (`AmneziaWG` / `sing-box` / `VLESS` с аппаратным AES-NI) на `oldie` через Policy-Based Routing с Cudy.
  - Настроить `Caddy` reverse-proxy с локальными доменами (`git.home`, `dns.home`, `tv.home`, `cache.home`).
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

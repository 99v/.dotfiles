# Declarative NixOS Dotfiles (Keyboard-Driven & Local-AI Ready)

Чистая декларативная конфигурация **NixOS (`nixos-unstable`, Flakes + Lix)** без использования **Home Manager**. Система построена вокруг сквозного клавиатурного управления от браузера и Wayland-композиторов (`Sway` / `Niri`) до голого `TTY`, кастомных системных демонов на **C** и **Go**, а также локального офлайн AI-стека на базе `llama.cpp`.

---

## Хосты и аппаратные профили

Вся общая логика вынесена в `nixos/hosts/common-laptop.nix`, а различия железа и теплопакетов изолированы в профилях хостов:

| Хост | Модель | Платформа и GPU | Роль и особенности |
| :--- | :--- | :--- | :--- |
| **`thin`** | ThinkPad X390 | Intel Core + i915 | Ультрамобильный терминал и основной хост разработки: кастомный C-демон сглаживания TrackPoint (240 Гц), андервольтинг (`-70 mV`), `Qwen2.5-Coder-7B` (`8k` контекст). |
| **`fat`** | ThinkPad P14s Gen 5 | AMD Ryzen + Radeon 780M | Вычислительная станция и игровой/лабораторный хост: `Qwen2.5-Coder-14B` (`16k` контекст), `Steam` + `Gamescope` + `Gamemode`, прямой P2P-линк по Thunderbolt 4 (`10.100.0.1/30` ↔ `10.100.0.2/30`, MTU `65520`). |

---

## Ключевые архитектурные фичи

### 1. Сквозной Keyboard-Driven UX (`Kanata` + `Sway` / `Niri` + `Zsh`)
* **Уровень ядра (`evdev` / [`kanata-homerow`](https://github.com/99v/kanata-homerow)):** раскладка и слои работают независимо от графического сервера — одинаково в браузере, `Niri`/`Sway` и чистом `TTY`:
  * `CapsLock` — короткое нажатие `Esc`, удержание активирует слой `extra` (`HJKL` → стрелки, `UIOP` → `Home/End/PgUp/PgDn`, `A/S/D/F` → `Ctrl / Space / Del / Backspace`, `E` → цифровой блок `numpad` под правой рукой).
  * `Space` — пробел при тапе, `Super` (`LMet`) при удержании; `'` — кавычка при тапе, `RCtrl` при удержании.
  * `LMet` — аппаратный переключатель в слой `disabled` (чистый passthrough для игр и ВМ).
* **Композиторы Wayland (`Sway` + `Niri`):** унифицированные бинды (`Mod+Return` → `kitty`, `Mod+~` → выпадающий терминал-скретчпад, `Mod+y` → `yazi`, `Mod+Shift+d` → визуальный менеджер буфера обмена `clipse`, `Mod+o` → изолированные окна YouTube).
* **Терминал и шелл (`Zsh` + `Starship` + `Atuin`):**
  * **Leader-меню (`Ctrl+Space`):** быстрый запуск операций с фоновыми задачами, Git и NixOS с поддержкой русской раскладки.
  * **Общая история (`Ctrl+R`):** поиск через `fzf` с подсветкой синтаксиса поверх базы `Atuin` (включая команды `root`).
  * **Минималистичный промпт (`Starship`):** чистый ASCII/Unicode без лишнего визуального шума, точный таймер выполнения команд и декодирование кодов возврата (`errno` и сигналы).

### 2. Кастомные системные демоны и телеметрия (`C` + `Go` + `Python`)
* **`trackpoint-smooth.c` (240 Гц uinput-драйвер):** перехватывает сырой поток датчика Elan TrackPoint (`EVIOCGRAB`) и эмулирует виртуальное устройство с субпиксельной интерполяцией, подавлением дрейфа, магнитной доводкой по осям, защитой от отскока (`anti-snapback`) и попиксельным Hi-Res скроллом по средней кнопке.
* **`scripts/tp-tui.py`:** интерактивный TUI-тюнер с 4 вкладками параметров, нелинейным морфингом кривых Эрмита и мгновенным применением настроек без пересборки NixOS.
* **`thinkpad-daemon.go`:** фоновый Go-демон, синхронизирующий аппаратные светодиоды ThinkPad (`power LED` как индикатор раскладки RU/US, диоды `mute`/`micmute` с PipeWire, пульсация при низком заряде АКБ) и запоминающий раскладку для каждого окна.
* **`waybar-widgets.go`:** единый скомпилированный бинарник на Go для всех модулей и rich-тултипов Waybar (чтение `/proc` и `sysfs` напрямую без спавна `ps`/`awk`, event-driven подписки на `udevadm`, `ip monitor`, `pactl` и IPC композиторов).

### 3. Локальный офлайн AI-стек (`mySystem.ai`)
* **On-Demand архитектура:** `llama-server` (`127.0.0.1:8080`, Flash Attention, квантизованный KV-кэш `q8_0`) не занимает RAM на старте сессии и поднимается автоматически при первом запросе или по команде `ai-on` / клику по снежинке в Waybar.
* **Интеграция в CLI (`Zsh`):**
  * `Ctrl+A` — генерация готовой shell-команды прямо в буфер командной строки.
  * `ain` / `aic` / `aig` / `ais` / `aip` — специализированные роли (NixOS-архитектор с автоподгрузкой `docs/context.md`, код-ревью, генерация Conventional Commits по `git diff`, суммаризация логов, интерактивный выбор промпта через `fzf`).
  * `ai-model` — переключение GGUF-моделей на лету (`Qwen2.5-Coder`, `Qwen3`, `Gemma 3`, `Phi-4 Mini`).
* **Интеграция в редактор (`NixVim` + `CodeCompanion`):** чат (`<Space>aa`), суммаризация (`<Space>as`), объяснение (`<Space>ae`) и inline-рефакторинг с аппаратной индикацией генерации токенов через LED ноутбука.

### 4. Сеть, виртуализация и Living Docs
* **On-Demand лабы (`mySystem.netLab`, `mySystem.virtualization`):** `GNS3` (`ubridge`, `vpcs`, `dynamips`), `Wireshark`/`Termshark`, `libvirtd` и rootless `Podman` активируются по сокету или при запуске GUI, не расходуя ресурсы в простое.
* **Автосинхронизация контекста (`scripts/pre-commit`):** каждый коммит проходит проверку на секреты через `gitleaks`, автоматически обновляет дерево файлов в `README.md`, список алиасов/опций в `docs/context.md` и формирует актуальные слепки системы (`docs/system-dump.md`, `docs/config-dump.md`).

---

### 5. Удалённое управление `fat` по Thunderbolt 4 и гейминг (`Sunshine` + `Moonlight` + `Steam`)
* **Стриминг рабочего стола и 3D-игр (`10.100.0.1` ↔ `10.100.0.2`):** on-demand сервер `services.sunshine` (`capture = "kms"`, аппаратный энкодер Radeon 780M `vaapi`) на `fat` + `moonlight-qt` на `thin` (задержка `< 3 мс`).
* **Управление фокусом и Kanata без конфликтов:**
  * На `thin` в Sway задано `for_window [app_id="(?i).*moonlight.*"] shortcuts_inhibitor disable` — окно Moonlight не блокирует локальные хоткеи `thin` (`Mod+Shift+q`, `Mod+1..0`), а полный проброс клавиатуры в `fat` включается/выключается через `Mod+p` / `Mod+Escape` (аварийный сброс стрима — `Ctrl+Alt+Shift+Q`).
  * На `fat` в `kanata.kbd` добавлено `linux-dev-names-exclude ("libvirtualhid Keyboard")` для исключения двойной фильтрации виртуальной клавиатуры Sunshine.
* **Быстрый запуск команд на экране `fat` (`fatrun`):** Zsh-функция `fatrun <cmd>` открывает интерактивный `foot` внутри Wayland-сессии `fat` поверх Thunderbolt SSH без проблем с буфером обмена.
* **Игровой стек `fat`:** `Steam` + `Gamescope` + `GameMode` + `MangoHud` + планировщик ядра `scx_lavd` (`/etc/scx_loader.toml`). Оптимальные параметры запуска Dota 2: `MANGOHUD=1 MANGOHUD_DLSYM=1 gamemoderun %command% -vulkan -nojoy -high`.

## Roadmap и развитие (в планах)
* **Локальная агентская архитектура (`fat` / P14s Gen 5):** перевод `llama-server` на GPU-бэкенд (Vulkan `-ngl 99` на Radeon 780M с контекстом `24k` и моделями `Qwen3-30B-A3B` / `Qwen2.5-Coder-14B`), внедрение единого стандарта `AGENTS.md` и ролевой модели (Архитектор / Диагност / Документалист) с автоматической валидацией правок через `nixfmt` и `nh os build`.
* **Аппаратное рабочее место (`XREAL 1S` + Dual ThinkPad):** программный KVM (`input-leap`) с `X390` на `P14s` поверх Thunderbolt 4 P2P и автопрофили экранов через `kanshi`.
* **Системные улучшения:** переход на `tmpfs` root (`Impermanence`), планировщик ядра `scx_lavd` и единый TUI-пульт управления системой `sys-panel`.

---

## Архитектура репозитория

<!-- AUTO:TREE -->
<details>
<summary><b>Полное дерево файлов репозитория (нажмите, чтобы развернуть)</b></summary>

```text
.dotfiles/
└── .aipack
├── .github/
│   ├── workflows/
│   │   └── ci.yml
└── .gitignore
└── AGENTS.md
└── AI.md
└── CLAUDE.md
└── README.md
├── cheats/
│   └── ai.cheat
│   └── files.cheat
│   └── git.cheat
│   └── net.cheat
│   └── nixos.cheat
│   └── ssh-crypto.cheat
│   └── system.cheat
│   └── virt.cheat
├── config/
│   ├── aichat/
│   │   └── config.yaml
│   ├── autostart/
│   │   └── blueman.desktop
│   │   └── remmina-applet.desktop
│   ├── btop/
│   │   └── btop.conf
│   ├── clipse/
│   │   └── config.json
│   │   └── custom_theme.json
│   ├── flameshot/
│   │   └── flameshot.ini
│   ├── foot/
│   │   └── foot.ini
│   ├── gtk-3.0/
│   │   └── gtk.css
│   │   └── settings.ini
│   ├── gtk-4.0/
│   │   └── settings.ini
│   ├── hosts/
│   │   ├── fat/
│   │   │   ├── sway/
│   │   │   │   └── outputs
│   │   ├── thin/
│   │   │   ├── sway/
│   │   │   │   └── outputs
│   ├── imv/
│   │   └── config
│   ├── kitty/
│   │   └── kitty.conf
│   ├── lazygit/
│   │   └── config.yml
│   └── mimeapps.list
│   ├── mpv/
│   │   └── input.conf
│   │   └── mpv.conf
│   │   ├── script-opts/
│   │   │   ├── torque-progressbar/
│   │   │   │   └── main.conf
│   │   ├── scripts/
│   │   │   └── osd_clock.lua
│   ├── niri/
│   │   └── config.kdl
│   ├── rofi/
│   │   └── config.rasi
│   │   └── tokyo-night.rasi
│   ├── sway/
│   │   └── config
│   ├── swaync/
│   │   └── config.json
│   │   └── style.css
│   ├── waybar/
│   │   └── config
│   │   └── nix-snowflake.svg
│   │   └── style.css
│   ├── yazi/
│   │   └── keymap.toml
│   │   └── theme.toml
│   │   └── yazi.toml
├── docs/
│   ├── arch/
│   │   └── desktop.md
│   │   └── shell.md
│   │   └── thinkpad.md
│   └── config-dump.md
│   └── context.md
│   └── handoff-config.md
│   └── handoff.md
│   └── hardware-map.md
│   ├── prompts/
│   │   └── nix.md
│   │   └── refactor-nix.md
│   └── runtime-thin-dump.md
│   └── system-dump.md
│   └── todo.md
│   └── tools.md
└── flake.lock
└── flake.nix
├── nixos/
│   ├── hosts/
│   │   └── common-laptop.nix
│   │   ├── fat/
│   │   │   └── default.nix
│   │   │   └── hardware.nix
│   │   │   └── kanata.kbd
│   │   ├── scripts/
│   │   │   └── thinkpad-daemon.go
│   │   │   └── trackpoint-smooth.c
│   │   │   └── watts-step.sh
│   │   ├── thin/
│   │   │   └── default.nix
│   │   │   └── hardware.nix
│   │   │   └── kanata.kbd
│   ├── modules/
│   │   ├── core/
│   │   │   └── locale.nix
│   │   │   └── networking.nix
│   │   │   └── nix.nix
│   │   │   └── users.nix
│   │   └── default.nix
│   │   ├── desktop/
│   │   │   └── audio.nix
│   │   │   └── fonts.nix
│   │   │   ├── scripts/
│   │   │   │   └── pulsar_wallpaper.go
│   │   │   │   └── waybar-widgets.go
│   │   │   └── wayland.nix
│   │   ├── packages/
│   │   │   └── cli.nix
│   │   │   └── dev.nix
│   │   │   └── gui.nix
│   │   ├── programs/
│   │   │   └── ai.nix
│   │   │   ├── kanata/
│   │   │   │   └── default.nix
│   │   │   │   └── kanata.kbd
│   │   │   └── net-lab.nix
│   │   │   ├── nixvim/
│   │   │   │   └── default.nix
│   │   │   │   └── keymaps.nix
│   │   │   │   └── lsp.nix
│   │   │   │   └── plugins.nix
│   │   │   ├── shell/
│   │   │   │   └── default.nix
│   │   │   │   └── leader.nix
│   │   │   │   └── zsh.nix
│   │   │   └── virtualization.nix
├── scripts/
│   └── build-dump.sh
│   └── build-runtime.sh
│   └── pre-commit
│   └── sync-docs.py
│   └── tp-tui.py
```

</details>
<!-- /AUTO:TREE -->

## Команды управления (`nh` / `nix`)

Переменная `NH_FLAKE="$HOME/.dotfiles"` экспортирована в Zsh, поэтому путь к флейку указывать не требуется:

```bash
# Применить конфигурацию системы
nh os switch -H $(hostname)

# Собрать конфигурацию без активации (тестовая сборка / проверка)
nh os build -H $(hostname)

# Обновить все входы flake.lock и пересобрать систему
nh os switch --update -H $(hostname)

# Обновить только один конкретный input в flake.lock (например, nixpkgs или nixvim)
nix flake update nixpkgs --flake ~/.dotfiles

# Развёртывание на чистой системе (без установленного nh)
sudo nixos-rebuild switch --flake ~/.dotfiles#fat  # или #thin

# Проверить синтаксис и оценку флейка без сборки
nix flake check ~/.dotfiles --no-build

# Посмотреть список всех поколений системы
nh os info

# Сравнить изменения пакетов между текущей системой и тестовой сборкой (result)
nvd diff /run/current-system result

# Очистить старые поколения (оставить последние 3) и запустить сборку мусора
nh clean all --keep 3
```

# System Configuration Dump

> Auto-generated on commit. Contains tracked repository files.

## Repository Tree
```text
AI.md
cheats/ai.cheat
cheats/files.cheat
cheats/git.cheat
cheats/net.cheat
cheats/nixos.cheat
cheats/ssh-crypto.cheat
cheats/system.cheat
cheats/virt.cheat
config/clipse/config.json
config/clipse/custom_theme.json
config/foot/foot.ini
config/kitty/current-theme.conf
config/kitty/kitty.conf
config/mpv/input.conf
config/mpv/mpv.conf
config/mpv/script-opts/torque-progressbar/main.conf
config/mpv/scripts/mpv-i3-floating-centered.lua
config/mpv/scripts/mpv-i3-floating-centered.lua.orig
config/mpv/scripts/osd_clock.lua
config/mpv/scripts/progressbar.lua
config/niri/config.kdl
config/sway/config
config/sway/outputs
config/sway/workspaces
config/waybar/config
config/waybar/style.css
config/yazi/yazi.toml
docs/arch/desktop.md
docs/arch/shell.md
docs/arch/thinkpad.md
docs/context.md
docs/handoff.md
docs/prompts/code.md
docs/prompts/default.md
docs/prompts/git.md
docs/prompts/nix.md
docs/prompts/sum.md
docs/system-dump.md
docs/todo.md
.gitignore
nixos/flake.lock
nixos/flake.nix
nixos/hosts/thinkpad/boot.nix
nixos/hosts/thinkpad/default.nix
nixos/hosts/thinkpad/hardware.nix
nixos/hosts/thinkpad/scripts/thinkpad-led-daemon.py
nixos/hosts/thinkpad/scripts/watts-step.sh
nixos/hosts/thinkpad/thinkpad.nix
nixos/modules/core/locale.nix
nixos/modules/core/networking.nix
nixos/modules/core/nix.nix
nixos/modules/core/users.nix
nixos/modules/default.nix
nixos/modules/desktop/audio.nix
nixos/modules/desktop/fonts.nix
nixos/modules/desktop/wayland.nix
nixos/modules/packages/cli.nix
nixos/modules/packages/dev.nix
nixos/modules/packages/gui.nix
nixos/modules/programs/ai.nix
nixos/modules/programs/kanata/default.nix
nixos/modules/programs/kanata/kanata.kbd
nixos/modules/programs/net-lab.nix
nixos/modules/programs/nixvim/default.nix
nixos/modules/programs/nixvim/keymaps.nix
nixos/modules/programs/nixvim/lsp.nix
nixos/modules/programs/nixvim/plugins.nix
nixos/modules/programs/shell/default.nix
nixos/modules/programs/shell/leader.nix
nixos/modules/programs/shell/zsh.nix
nixos/modules/programs/virtualization.nix
README.md
scripts/build-dump.sh
scripts/pre-commit
scripts/sync-docs.py
```

## `AI.md`
```md
# Local LLM Infrastructure (`llama.cpp` + `Qwen2.5-Coder-7B`)

Локальный AI-стек на базе `llama-server` (`localhost:8080`, контекст `4096` токенов, модель `Qwen2.5-Coder-7B-Instruct-Q4_K_M.gguf`). Работает полностью офлайн без отправки данных во внешние API.

---

## 1. Архитектура и управление модулем (`mySystem.ai`)

Весь стек изолирован в опциональном NixOS-модуле `nixos/modules/programs/ai.nix` и управляется через флаг в конфигурации хоста (`nixos/hosts/thinkpad/default.nix`):

```nix
mySystem.ai = {
  enable = true;
  port = 8080;
  modelPath = "/home/user/.local/share/llama-models/qwen2.5-coder-7b-instruct-q4_k_m.gguf";
};
```

### Оперативное включение/отключение (без пересборки)
В простое `llama-server` потребляет **0% CPU**, но удерживает в оперативной памяти около **2.2 ГБ** (веса модели и KV-кэш на 4k контекста). Чтобы мгновенно освободить память под виртуальные машины или сетевые лабы:
- **`ai-off`** (`systemctl --user stop llama-server`) — мгновенно выгружает модель из RAM.
- **`ai-on`** (`systemctl --user start llama-server`) — запускает сервер обратно за 1–2 секунды.
- **`systemctl --user status llama-server`** — проверка состояния сервиса.
- **`curl -s http://localhost:8080/health`** — проверка доступности API.

### Поведение при `mySystem.ai.enable = false`
При отключении модуля и пересборке (`nrs`) система полностью очищается от AI-компонентов без конфликтов с базовым конфигом:
- В **Zsh** удаляются функции `ais`, `ai` и виджет `_ai_cmd_widget` — клавиша `Ctrl+A` возвращается к стандартному прыжку в начало строки (`beginning-of-line`).
- В **Neovim** вырезаются плагин `codecompanion`, бинды `<Space>aa` / `<Space>as` / `<Space>ae`, автокоманды LED и группа `+AI` в меню `which-key`.

---

## Использование в Zsh
- **`Ctrl+A` (виджет в командной строке):** напиши задачу прямо в терминале (например, `найти все файлы больше 100МБ`) и нажми `Ctrl+A` — строка заменится на готовую команду.
- **`ai "вопрос"`:** универсальный инженерный ответ в терминал (стриминг токенов).
- **`ain "вопрос"` (`ai -n`):** режим NixOS-архитектора — автоматически подгружает `docs/context.md` (знает про `nrs`, отсутствие Home Manager и структуру репо).
- **`<команда> | ais` (`ai -s`):** краткая техническая выжимка логов или вывода команд.
- **`gd | aig` (`ai -g`):** генерация одного коммита в формате Conventional Commits по `git diff`.
- **`<файл> | aic` (`ai -c`):** строгое код-ревью и поиск багов.
- **`aip` (`ai -p`) или просто `ai`:** интерактивный выбор роли из `docs/prompts/*.md` через `fzf` с предпросмотром.
- **`ai-on` / `ai-off`:** запуск или остановка фонового сервиса `llama-server` (освобождает ~2.2+ ГБ RAM).

## База знаний и контекст (`docs/`)
- `docs/context.md` — компактный паспорт системы (~550 токенов), автоматически подклеивается в `ain`.
- `docs/prompts/*.md` — редактируемые шаблоны системных промптов (не требуют пересборки `nrs`).
- `docs/arch/*.md` — детальные описания подсистем (`shell.md`, `thinkpad.md`, `desktop.md`), которые можно передавать пайпом (`cat docs/arch/thinkpad.md | ain "..."`).

## 3. Интеграция в Neovim (`nixvim` + `CodeCompanion`)

### Основные хоткеи
- **`<Space>aa`** *(Normal / Visual)* — открыть/скрыть окно чата (в Visual-режиме отправляет выделенный код в чат).
- **`<Space>as`** *(Visual)* — краткая суммаризация выделенного фрагмента кода, лога или текста.
- **`<Space>ae`** *(Visual)* — подробное объяснение выделенного кода или конфигурации.

### Управление внутри окна чата
- **`Esc` → `Ctrl+s`** (или `:w`) — отправить сообщение в чат.
- **`q`** *(Normal)* — прервать текущую генерацию ответа.
- **`gx`** *(Normal)* — очистить историю диалога и начать заново (рекомендуется при накоплении >3000–4000 токенов).
- **`gy`** *(Normal)* — скопировать блок кода под курсором в буфер обмена.

### Передача контекста в чате
- **`#{buffer}`** — прикрепить содержимое активного открытого файла (например: `#{buffer} find syntax issues`).
- **`/files`** — выбрать один или несколько файлов проекта через Telescope.
- **`/buffers`** — прикрепить все открытые буферы.

### Встроенное редактирование кода (`Inline`)
1. Выделите фрагмент кода в Visual-режиме (`V`).
2. Введите `:'<,'>CodeCompanion refactor this to be cleaner` и нажмите `Enter`.
3. Примите или отклоните предложенный `diff`.

---

## 4. Аппаратная индикация и тепловой контроль

- **LED-индикатор ThinkPad (`/proc/acpi/ibm/led`):**
  - При старте любого запроса (из Zsh или Neovim) светодиод переводится в режим быстрого аппаратного мигания (`0 blink`).
  - По завершении генерации (или прерывании по `Ctrl+C`) отправляется сигнал `SIGUSR1` демону `thinkpad-led-daemon`, который мгновенно возвращает диод в актуальное состояние раскладки клавиатуры (`RU` — горит, `US` — погашен).
- **Тепловой лимит (`services.undervolt`):**
  - В `nixos/hosts/thinkpad/thinkpad.nix` задан аппаратный порог `temp = 85;`, не позволяющий процессору греться выше `85 °C` при обработке длинных промптов.

```

## `cheats/ai.cheat`
```cheat
% ai, llama, llm, zsh

# Задать вопрос по своей системе NixOS (подгружает docs/context.md)
ain "<prompt>"

# Сгенерировать сообщение коммита (Conventional Commits) по текущему git diff
gd | aig

# Провести строгое код-ревью файла или диффа
cat <file> | aic

# Суммаризировать текущий git diff или последние логи сервиса
journalctl -u <service> -n 40 --no-pager | ais

# Выбрать роль промпта интерактивно через fzf
aip

# Передать архитектурную справку в контекст запроса
cat docs/arch/<arch_doc> | ain "<prompt>"

# Включить или выключить фоновый llama-server (освобождает ~2.2 ГБ RAM)
ai-off; ai-on

# Сгенерировать команду прямо в строку ввода Zsh (набрать текст -> нажать Ctrl+A)
echo "Напиши задачу словами в терминале и нажми Ctrl+A"

$ service: systemctl list-units --type=service --state=running --no-legend | awk '{print $1}'
$ arch_doc: ls -1 ~/.dotfiles/docs/arch 2>/dev/null

# Скопировать стартовый промпт (handoff) для новой сессии внешней LLM в буфер обмена
wl-copy < ~/.dotfiles/docs/handoff.md

```

## `cheats/files.cheat`
```cheat
% search, ripgrep, fd

# Найти текст во всех файлах (включая скрытые), игнорируя .git
rg -uu --hidden --glob '!.git' "<pattern>"

# Найти файлы больше указанного размера (например, +100M или +1G)
fd --type f --size +<size>

# Найти и удалить все файлы по маске (с предварительным просмотром)
fd -H "<glob_pattern>" -X rm -iv

$ size: echo -e "50M\n100M\n500M\n1G"

% archives, tar, zstd

# Распаковать любой tar-архив (.tar.gz, .tar.xz, .tar.zst) в текущую папку
tar -xvf <archive>

# Упаковать директорию в быстрый и компактный .tar.zst
tar --zstd -cvf <dir_name>.tar.zst <dir_name>

# Посмотреть содержимое архива без распаковки
tar -tvf <archive>

$ archive: fd -e tar -e gz -e xz -e zst -e tgz
$ dir_name: fd --type d --max-depth 1

% json, jq

# Красиво отформатировать JSON и подсветить ключи
jq '.' <json_file>

# Вывести все ключи верхнего уровня JSON-объекта
jq 'keys' <json_file>

$ json_file: fd -e json

```

## `cheats/git.cheat`
```cheat
% git, repo

# Переключиться на ветку
git checkout <branch>

# Влить выбранную ветку в текущую
git merge <branch>

# Удалить локальную ветку
git branch -d <branch>

# Отменить последний коммит, оставив изменения в индексе
git reset --soft HEAD~1

# Компактный граф коммитов
git log --oneline --graph --decorate -n 15

$ branch: git branch --format='%(refname:short)'

# Интерактивный выбор изменённых файлов через fzf с diff/bat предпросмотром
git status -s | awk '{print $2}' | fzf -m --preview 'git diff --color=always {} 2>/dev/null || bat --color=always {}'

# Commit using Conventional Commits with interactive type selection
git commit -m "<cc_type>(<scope>): <description>"

$ cc_type: printf "feat\tNew feature, module, package, or keybind\nfix\tBug fix, typo, or broken behavior\nrefactor\tCode restructuring without changing behavior\nstyle\tFormatting, colors, prompt layout, or theme tweaks\nchore\tMaintenance: dead code cleanup, flake.lock updates\ndocs\tDocumentation only (README.md, AI.md, cheats/)\nperf\tPerformance, RAM usage, or thermal optimization\n" | awk -F'\t' '{printf "%-10s | %s\n", $1, $2}' --- --column 1 --delimiter '\s*\|'

```

## `cheats/net.cheat`
```cheat
% net, firewall, lab, debug

# Посмотреть активные правила фаервола nftables
sudo nft list ruleset

# Показать все открытые порты и слушающие процессы
sudo ss -tulpn

# Захват трафика на интерфейсе в реальном времени (tcpdump)
sudo tcpdump -i <iface> -nn -v

# Запустить TUI-анализатор трафика (termshark)
termshark -i <iface>

# Проверить маршрутизацию и потери пакетов до хоста (mtr)
mtr <host>

# Замер скорости канала (клиент iperf3)
iperf3 -c <host>

$ iface: ip -o link show | awk -F': ' '{print $2}'

```

## `cheats/nixos.cheat`
```cheat
% nixos, nh, system

# Пересобрать систему (с прогресс-баром nom)
nh os switch -H thinkpad

# Пересобрать систему с выводом мегабайтов
nh os switch -H thinkpad --no-nom

# Пересобрать с зеркалом SJTU
nh os switch -H thinkpad --no-nom -- --option substituters "https://sjtu.edu.cn https://nixos.org"

# Обновить flake.lock и пересобрать систему
nh os switch --update -H thinkpad

# Проверить размер сборки до скачивания
nix path-info -Sh ~/.dotfiles/nixos#nixosConfigurations.thinkpad.config.system.build.toplevel

# Умная очистка старых поколений и nix store
nh clean all --keep 3 --keep-since 7d

# Интерактивное дерево зависимостей текущей системы
nix-tree /run/current-system

# Посмотреть разницу пакетов между двумя поколениями
nvd diff /nix/var/nix/profiles/system-<old>-link /nix/var/nix/profiles/system-<new>-link

$ old: ls -1 /nix/var/nix/profiles | grep -E 'system-[0-9]+-link' | sed -E 's/system-([0-9]+)-link/\1/' | sort -rn
$ new: ls -1 /nix/var/nix/profiles | grep -E 'system-[0-9]+-link' | sed -E 's/system-([0-9]+)-link/\1/' | sort -rn

```

## `cheats/ssh-crypto.cheat`
```cheat
% ssh, tunnels

# Локальный проброс порта (доступ к удалённому сервису через localhost:<local_port>)
ssh -N -L <local_port>:127.0.0.1:<remote_port> <user>@<host>

# Динамический SOCKS5-прокси через SSH на локальный порт 1080
ssh -N -D 1080 <user>@<host>

# Сгенерировать современный Ed25519 SSH-ключ с комментарием
ssh-keygen -t ed25519 -C "<comment>"

# Скопировать публичный ключ на удалённый сервер
ssh-copy-id -i ~/.ssh/id_ed25519.pub <user>@<host>

% tls, openssl

# Проверить срок действия и издателя SSL-сертификата сайта
echo | openssl s_client -servername <domain> -connect <domain>:443 2>/dev/null | openssl x509 -noout -dates -issuer -subject

# Сгенерировать случайный надёжный пароль/токен в base64 (32 байта)
openssl rand -base64 32

```

## `cheats/system.cheat`
```cheat
% systemd, logs, thinkpad, hardware

# Посмотреть все упавшие системные и пользовательские сервисы
systemctl --failed; systemctl --user --failed

# Логи системного сервиса в реальном времени
journalctl -u <unit> -f

# Перезапустить пользовательский индикатор раскладки/батареи
systemctl --user restart thinkpad-led-daemon

# Посмотреть текущее энергопотребление от батареи (Ватты)
awk '{print $1*10^-6 " W"}' /sys/class/power_supply/BAT0/power_now

# Статус батареи, лимитов зарядки и профилей TLP
sudo tlp-stat -b

# Температура и обороты кулера ThinkPad
cat /proc/acpi/ibm/fan /proc/acpi/ibm/thermal

$ unit: systemctl list-units --type=service --no-legend | awk '{print $1}'

% linux, bash, exit-codes, debug, systemd

# Шпаргалка по кодам возврата (Exit Codes, Signals, Systemd)
printf "%s\n" \
"0   | OK           | Успешное выполнение" \
"1   | ERR          | Общая ошибка (General error) / grep не нашёл совпадений" \
"2   | ARG          | Ошибка синтаксиса / неверные аргументы команды / ошибка diff" \
"64  | USAGE        | Неверный формат вызова (sysexits EX_USAGE)" \
"65  | DATAERR      | Ошибка формата входных данных (EX_DATAERR)" \
"69  | UNAVAILABLE  | Сервис или ресурс недоступен (EX_UNAVAILABLE)" \
"75  | TEMPFAIL     | Временный сбой, стоит повторить позже (EX_TEMPFAIL)" \
"77  | NOPERM       | Недостаточно прав доступа (EX_NOPERM)" \
"78  | CONFIG       | Ошибка в конфигурационном файле (EX_CONFIG)" \
"124 | TIMEOUT      | Команда прервана по истечении времени (утилита timeout)" \
"126 | PERM         | Нет прав на запуск файла (Permission denied / not executable)" \
"127 | CMD?         | Команда не найдена (нет в \$PATH или опечатка)" \
"128 | EXIT         | Неверный аргумент для встроенной команды exit" \
"129 | HUP (128+1)  | SIGHUP — разрыв терминала / перечитывание конфига демоном" \
"130 | INT (128+2)  | SIGINT — прервано вручную (Ctrl+C)" \
"131 | QUIT(128+3)  | SIGQUIT — аварийный выход с дампом памяти (Ctrl+\\)" \
"134 | ABRT(128+6)  | SIGABRT — процесс аварийно прервал сам себя (assert/panic)" \
"137 | KILL(128+9)  | SIGKILL — жёстко убито (kill -9 или OOM Killer по нехватке RAM)" \
"138 | USR1(128+10) | SIGUSR1 — пользовательский сигнал 1 (например, статус dd)" \
"139 | SEGV(128+11) | SIGSEGV — ошибка сегментации (обращение к чужой памяти)" \
"141 | PIPE(128+13) | SIGPIPE — запись в закрытый пайп (например, head закрыл поток)" \
"143 | TERM(128+15) | SIGTERM — штатный запрос на завершение (kill / systemd stop)" \
"255 | SSH          | Выход за пределы диапазона (0..255) / обрыв или ошибка SSH" \
| fzf --no-multi --prompt="Код возврата > "

# Частые коды ошибок curl (сеть / DNS / HTTP / TLS)
printf "%s\n" \
"6  | Could not resolve host (ошибка DNS)" \
"7  | Failed to connect to host (порт закрыт / нет маршрута)" \
"22 | HTTP page not retrieved (ошибка 4xx/5xx при флаге -f)" \
"28 | Operation timeout (таймаут соединения или ответа)" \
"35 | SSL/TLS handshake failure (проблема с сертификатом или шифрами)" \
"52 | Empty reply from server (сервер разорвал соединение без ответа)" \
"56 | Failure in receiving network data (обрыв при скачивании)" \
| fzf --no-multi --prompt="Код curl > "

# Расшифровать системный код ошибки errno или номер сигнала
kill -l <signal_or_exit_code> 2>/dev/null || errno <errno_code>

# Интерактивный справочник всех системных ошибок ядра (errno)
errno -l | fzf --no-multi --prompt="Linux errno > "

```

## `cheats/virt.cheat`
```cheat
% podman, containers

# Интерактивный вход в запущенный контейнер
podman exec -it <container> /bin/sh

# Удалить все остановленные контейнеры, неиспользуемые образы и сети
podman system prune -af

# Посмотреть логи контейнера в реальном времени (последние 100 строк)
podman logs -f --tail 100 <container>

# Проброс локальной папки в одноразовый контейнер с удалением после выхода
podman run --rm -it -v "$PWD":/work -w /work <image> /bin/sh

$ container: podman ps --format '{{.Names}}'
$ image: podman images --format '{{.Repository}}:{{.Tag}}'

% distrobox

# Создать новый контейнер Distrobox (например, Arch или Ubuntu для софта)
distrobox create --name <name> --image <distro_image>

# Войти в контейнер Distrobox
distrobox enter <box_name>

# Экспортировать GUI-приложение из контейнера в меню хоста
distrobox-export --app <app_name>

$ box_name: distrobox list --no-color | awk -F'|' 'NR>1 {gsub(/ /, "", $2); print $2}'
$ distro_image: echo -e "archlinux:latest\nubuntu:24.04\ndebian:stable-slim\nfedora:latest"

% libvirt, virsh

# Список всех виртуальных машин (включая выключенные)
virsh --connect qemu:///system list --all

# Запустить / мягко выключить / принудительно вырубить ВМ
virsh --connect qemu:///system <vm_action> <vm_name>

# Посмотреть IP-адреса и аренды DHCP виртуальной сети default
virsh --connect qemu:///system net-dhcp-leases default

$ vm_action: echo -e "start\nshutdown\ndestroy\nreboot"
$ vm_name: virsh --connect qemu:///system list --all --name | grep -v '^$'

```

## `config/clipse/config.json`
```json
{
    "allowDuplicates": false,
    "historyFile": "clipboard_history.json",
    "maxHistory": 999,
    "logFile": "clipse.log",
    "themeFile": "custom_theme.json",
    "tempDir": "tmp_files",
    "keyBindings": {
        "choose": "enter",
        "selectSingle": "s",
        "clearSelected": "S",
        "up": "up,k",
        "down": "down,j",
        "home": "home",
        "end": "end",
        "filter": "/,.",
        "more": "?",
        "nextPage": "right",
        "prevPage": "left",
        "preview": "space",
        "quit": "esc",
        "remove": "x,backspace",
        "selectDown": "shift+down",
        "selectUp": "shift+up",
        "togglePin": "p",
        "togglePinned": "tab",
        "yankFilter": "ctrl+s"
    },
        "imageDisplay": {
        "type": "kitty",
        "scaleX": 14,
        "scaleY": 14,
        "heightCut": 9
    }
}

```

## `config/clipse/custom_theme.json`
```json
{
    "useCustomTheme": false,
    "TitleFore": "#ffffff",
    "TitleBack": "#6F4CBC",
    "TitleInfo": "#3498db",
    "NormalTitle": "#ffffff",
    "DimmedTitle": "#808080",
    "SelectedTitle": "#FF69B4",
    "NormalDesc": "#808080",
    "DimmedDesc": "#808080",
    "SelectedDesc": "#FF69B4",
    "StatusMsg": "#2ecc71",
    "PinIndicatorColor": "#FFD700",
    "SelectedBorder": "#3498db",
    "SelectedDescBorder": "#3498db",
    "FilteredMatch": "#ffffff",
    "FilterPrompt": "#2ecc71",
    "FilterInfo": "#3498db",
    "FilterText": "#ffffff",
    "FilterCursor": "#FFD700",
    "HelpKey": "#999999",
    "HelpDesc": "#808080",
    "PageActiveDot": "#3498db",
    "PageInactiveDot": "#808080",
    "DividerDot": "#3498db",
    "PreviewedText": "#ffffff",
    "PreviewBorder": "#3498db"
}
```

## `config/foot/foot.ini`
```ini
[main]
pad=0x0 center
font=Intel One Mono Light:size=14
font-size-adjustment=1px
line-height=18  # обычно 1.2-1.5 от размера шрифта
letter-spacing=0.36

# Essential for Wayland resizing stability:
# 'yes' uses the older sizing logic which can be more stable for some bitmap setups.
# 'no' (default in 1.15+) uses modern scaling; try 'yes' if resizing breaks 'watch'.
#dpi-aware=yes

# Adds a slight delay before redrawing to let the terminal 'settle' during a resize
#resize-delay-ms=100

# Forces the window to resize only in increments of a full character cell
resize-by-cells=yes

[cursor]
style=block
blink=yes

[colors-dark]
alpha=1
foreground=dcdccc
background=000000
selection-foreground=111111
selection-background=dcdccc
urls=8fb28f

[colors-dark]
foreground=f2f4f8
background=121212

regular0=393939
regular1=ff7e66
regular2=42be65
regular3=ffe162
regular4=78a9ff
regular5=be95ff
regular6=33b1ff
regular7=dde1e6

bright0=393939
bright1=ff7e66
bright2=42be65
bright3=ffe162
bright4=78a9ff
bright5=be95ff
bright6=33b1ff
bright7=dde1e6


[key-bindings]
# Remap font controls to Alt+Up and Alt+Down
font-increase=Shift+Right
font-decrease=Shift+Left
# Highly recommended: a 'reset' key to jump back to your 14px baseline
font-reset=Shift+Return

search-start=Control+Shift+r

scrollback-up-page=Shift+Page_Up
scrollback-down-page=Shift+Page_Down
scrollback-up-line=Shift+Up
scrollback-down-line=Shift+Down

show-urls-launch=Alt+o

[search-bindings]
find-prev=Shift+Tab
find-next=Tab

[scrollback]
lines=9999

[bell]
urgent=yes
notify=no
command=pw-play /home/user/Audio/bell.wav



```

## `config/kitty/current-theme.conf`
```conf
# vim:ft=kitty
## name: Constant Perceptual Luminosity (dark)
## author: Aaron Hall
## license: MIT, I prefer credit (and money) to none, but I won't sue
## upstream: none (yet)
## blurb: ANSI term colors picked with OKHSL maximizing difference
## in color subject to constant perceptual luminosity so that all
## colors are readable on dark screens even against transparency
## yet gentle on the eyes in dark environments. 
## for colors (starting with red at 30 degrees) luminosity is .4, .6 (bright)
## .5 for white(gray), .7 bright white (light gray)
## 0 for black and .3 for bright black
## For transparency I find these work ok: 
## background_opacity 0.7
## dynamic_background_opacity yes
#: All the settings below are colors, which you can choose to modify, or use the
#: defaults. You can also add non-color based settings if needed but note that
#: these will not work with using kitty @ set-colors with this theme. For a
#: reference on what these settings do see https://sw.kovidgoyal.net/kitty/conf/

#: The basic colors

foreground                      #777777
background                      #000000
selection_foreground #745b00
selection_background #464646

#: Cursor colors

# cursor                          #cccccc
# cursor_text_color               #111111


#: URL underline color when hovering with mouse

# url_color                       #0087bd


#: kitty window border colors and terminal bell colors

# active_border_color             #00ff00
# inactive_border_color           #cccccc
# bell_border_color               #ff5a00
# visual_bell_color               none


#: OS Window titlebar colors

# wayland_titlebar_color          system
# macos_titlebar_color            system


#: Tab bar colors

# active_tab_foreground           #000
# active_tab_background           #eee
# inactive_tab_foreground         #444
# inactive_tab_background         #999
# tab_bar_background              none
# tab_bar_margin_color            none


#: Colors for marks (marked text in the terminal)

mark1_foreground #000000
mark1_background #3123ff
mark2_foreground #000000
mark2_background #745b00
mark3_foreground #000000
mark3_background #9b0097

#: The basic 16 colors
color0 #000000
color1 #b10b00
color2 #007232
color3 #745b00
color4 #3123ff
color5 #9b0097
color6 #006a78
color7 #777777
color8 #464646
color9 #ff3d2b
color10 #00ae50
color11 #b18c00
color12 #6786ff
color13 #eb00e4
color14 #00a3b7
color15 #ababab


```

## `config/kitty/kitty.conf`
```conf
# Input delay and repaint latency optimization
input_delay 1
repaint_delay 8

# Enable sync to monitor refresh rate (prevents tearing under Sway)
sync_to_monitor yes

# Strict Wayland backend configuration
linux_display_server wayland
wayland_fractional_scaling yes
wayland_enable_ime no


# BEGIN_KITTY_THEME
# Constant Perceptual Luminosity (dark)
include current-theme.conf
# END_KITTY_THEME
#
# # === Основные настройки ===
placement_strategy  center
window_padding_width 0
resize_debounce_time 0.0
# В Kitty инкрементальный размер по ячейкам включен по умолчанию

# === Шрифты ===
#font_family      Cascadia Code PL Light
#font_family      Cascadia Mono NF Light
#font_family      CaskaydiaCove NFP Light
#font_family      Maple Mono NF Light
#font_family      Monaspace Radon NF
#font_family     GohuFont uni11 Nerd Font Propo
font_family     Intel One Mono Light
#font_family      Source Code Pro Light
bold_font        auto
italic_font      auto
bold_italic_font auto
font_size        15.0
#line_height 18 пересчитывается в добавку к межстрочному интервалу (+4px к 14px)
modify_font cell_height 0px
modify_font baseline 0px
modify_font cell_width 100%
#modify_font cell_width 0px
disable_ligatures always
narrow_symbols U+E0A0-U+E0A3,U+E0C0-U+E0C8,U+FA52 1
#bold_font        Cascadia Code PL Bold
#italic_font      Cascadia Code PL Light Italic
#bold_italic_font Cascadia Code PL Bold Italic

# === Курсор ===
cursor none
cursor_shape     block
cursor_blink_interval 0.35
cursor_trail 10
cursor_trail_start_threshold 0
cursor_trail_decay 0.1 0.4
cursor_trail_color none


#cursor_trail_color #ffb000



# === Цветовая схема ===
# Секция [colors-dark] №2
foreground       #f2f4f8
background       #000001
#background       #131211
selection_foreground #111111
selection_background #dcdccc
url_color        #8fb28f

# Основная палитра
color0           #393939
color1           #ff7e66
color2           #42be65
color3           #ffe162
color4           #78a9ff
color5           #be95ff
color6           #33b1ff
color7           #dde1e6

# Яркая палитра
color8           #393939
color9           #ff7e66
color10          #42be65
color11          #ffe162
color12          #78a9ff
color13          #be95ff
color14          #33b1ff
color15          #dde1e6

# === История прокрутки ===
scrollback_lines 9999

# === Системный сигнал (Bell) ===
#enable_audio_bell yes
enable_audio_bell no
# Команда воспроизведения при получении сигнала
#command_on_bell  pw-play /home/user/Audio/bell.wav
command_on_bell none

# === Горячие клавиши ===
# Изменение размера шрифта (Alt + Up / Down / Enter)
map shift+right       change_font_size all +1.0
map shift+left     change_font_size all -1.0
map shift+enter    change_font_size all 15.0

# Поиск по истории (в Kitty поиск открывается через встроенный пейджер)
map ctrl+shift+r show_scrollback

# Навигация по истории (Shift + PageUp/PageDown/Up/Down)
map shift+page_up   scroll_page_up
map shift+page_down scroll_page_down
map shift+up        scroll_line_up
map shift+down      scroll_line_down

# Интерактивный запуск URL с экрана (аналог show-urls-launch)
map alt+o        kitten hints --type url --program default

#kanata issue fix
map XF86Tools discard_event

mouse_map shift+left press ungrabbed mouse_selection rectangle

confirm_os_window_close 0
copy_on_select no
image_data_cache_max_size 64
max_text_with_markers_to_render 1000
focus_follows_mouse no
url_style straight
open_url_with default
url_prefixes file ftp ftps gemini git gopher http https irc ircs kitty mailto news sftp ssh
strip_trailing_spaces smart
hide_window_decorations yes
box_drawing_scale 0.001, 1, 1.5, 2
inactive_text_alpha 0.6
clipboard_control write-clipboard write-primary no-append
scrollback_pager_history_size 32
touch_scroll_multiplier 2.0
background_opacity 1.0
dynamic_background_opacity no
#shell_integration no-cursor
#shell fish
mouse_hide_wait -1.0
scroll_on_output no
paste_actions quote-urls-at-prompt,replace-dangerous-control-codes






```

## `config/mpv/input.conf`
```conf

F cycle-values osd-level 0 1
X cycle_values video-rotate 90 180 270 0
x cycle_values video-rotate 0 270 180 90
| vf toggle hflip
R cycle-values play-dir - +
# mpv keybindings
#
# Location of user-defined bindings: ~/.config/mpv/input.conf
#
# Lines starting with # are comments. Use SHARP to assign the # key.
# Copy this file and uncomment and edit the bindings you want to change.
#
# List of commands and further details: DOCS/man/input.rst
# List of special keys: --input-keylist
# Keybindings testing mode: mpv --input-test --force-window --idle
#
# Use 'ignore' to unbind a key fully (e.g. 'ctrl+a ignore').
#
# Strings need to be quoted and escaped:
#   KEY show-text "This is a single backslash: \\ and a quote: \" !"
#
# You can use modifier-key combinations like Shift+Left or Ctrl+Alt+x with
# the modifiers Shift, Ctrl, Alt and Meta (may not work on the terminal).
#
# The default keybindings are hardcoded into the mpv binary.
# You can disable them completely with: --no-input-default-bindings

# Developer note:
# On compilation, this file is baked into the mpv binary, and all lines are
# uncommented (unless '#' is followed by a space) - thus this file defines the
# default key bindings.

# If this is enabled, treat all the following bindings as default.
#default-bindings start

#MBTN_LEFT     ignore              # don't do anything
#MBTN_LEFT_DBL cycle fullscreen    # toggle fullscreen on/off
#MBTN_RIGHT    cycle pause         # toggle pause on/off
#MBTN_BACK     playlist-prev
#MBTN_FORWARD  playlist-next

# Mouse wheels, touchpad or other input devices that have axes
# if the input devices supports precise scrolling it will also scale the
# numeric value accordingly
#WHEEL_UP      seek 10
#WHEEL_DOWN    seek -10
#WHEEL_LEFT    add volume -2
#WHEEL_RIGHT   add volume 2

## Seek units are in seconds, but note that these are limited by keyframes
k no-osd seek  1 exact
j  no-osd seek -4 exact
l    no-osd seek  10 exact
h  no-osd seek -10 exact
# Do smaller, always exact (non-keyframe-limited), seeks with shift.
# Don't show them on the OSD (no-osd).
RIGHT no-osd seek  1 exact
LEFT  no-osd seek -1 exact
UP    add volume 5
DOWN  add volume -5
Shift+RIGHT no-osd seek  60 exact
Shift+LEFT  no-osd seek -60 exact
Shift+UP    no-osd seek  30 exact
Shift+DOWN  no-osd seek -30 exact
# Skip to previous/next subtitle (subject to some restrictions; see manpage)
#Ctrl+LEFT   no-osd sub-seek -1
#Ctrl+RIGHT  no-osd sub-seek  1
# Adjust timing to previous/next subtitle
#Ctrl+Shift+LEFT sub-step -1
#Ctrl+Shift+RIGHT sub-step 1
# Move video rectangle
Alt+h  add video-pan-x  -0.01
Alt+l add video-pan-x 0.01
Alt+k    add video-pan-y  -0.01
Alt+j  add video-pan-y 0.01
Alt+LEFT  add video-pan-x  -0.01
Alt+RIGHT add video-pan-x 0.01
Alt+UP    add video-pan-y  -0.01
Alt+DOWN  add video-pan-y 0.01
# Zoom/unzoom video
Alt+=     add video-zoom   0.05
Alt+-     add video-zoom  -0.05
# Reset video zoom/pan settings
Alt+BS set video-zoom 0 ; set video-pan-x 0 ; set video-pan-y 0
PGUP add chapter 1                     # skip to next chapter
PGDWN add chapter -1                   # skip to previous chapter
Shift+PGUP seek 600
Shift+PGDWN seek -600
] add speed 0.05
[ add speed -0.05
#[ multiply speed 1/1.1                 # scale playback speed
#] multiply speed 1.1
{ multiply speed 0.5
} multiply speed 2.0
BS set speed 1.0                       # reset speed to normal
#Shift+BS revert-seek                   # undo previous (or marked) seek
#Shift+Ctrl+BS revert-seek mark         # mark position for revert-seek
q quit
Q quit-watch-later
#q {encode} quit 4
ESC set fullscreen no
#ESC {encode} quit 4
#p cycle pause                          # toggle pause/playback mode
. frame-step                           # advance one frame and pause
, frame-back-step                      # go back by one frame and pause
SPACE cycle pause
#> playlist-next                        # skip to next file
#ENTER playlist-next                    # skip to next file
#< playlist-prev                        # skip to previous file
O no-osd cycle-values osd-level 1 1   # cycle through OSD mode
o show-progress
#i script-binding stats/display-stats
i script-binding stats/display-stats-toggle
` script-binding console/enable
#z add sub-delay -0.1                   # subtract 100 ms delay from subs
#Z add sub-delay +0.1                   # add
#x add sub-delay +0.1                   # same as previous binding (discouraged)
#ctrl++ add audio-delay 0.100           # this changes audio/video sync
#ctrl+- add audio-delay -0.100
9 add volume -5
#/ add volume -2
0 add volume 5
#* add volume 2
#m cycle mute
#1 add contrast -1
#2 add contrast 1
#3 add brightness -1
#4 add brightness 1
#5 add gamma -1
#6 add gamma 1
#7 add saturation -1
#8 add saturation 1
Alt+0 set window-scale 1.0
Alt+1 add window-scale -0.01
Alt+2 add window-scale 0.01
# toggle deinterlacer (automatically inserts or removes required filter)
#d cycle deinterlace
#r add sub-pos -1                       # move subtitles up
#R add sub-pos +1                       #                down
T add sub-pos +1                       # same as previous binding (discouraged)
t add sub-pos -1                       # same as previous binding (discouraged)
v cycle sub-visibility
# stretch SSA/ASS subtitles with anamorphic videos to match historical
#V cycle sub-ass-vsfilter-aspect-compat
# switch between applying no style overrides to SSA/ASS subtitles, and
# overriding them almost completely with the normal subtitle style
#u cycle-values sub-ass-override "force" "no"
; cycle sub                            # cycle through subtitles
: cycle sub down                       # ...backwards
SHARP cycle audio                      # switch audio streams
#_ cycle video
#T cycle ontop                          # toggle video window ontop of other windows
#f cycle fullscreen                     # toggle fullscreen
#s screenshot                           # take a screenshot
#S screenshot video                     # ...without subtitles
#Ctrl+s screenshot window               # ...with subtitles and OSD, and scaled
#Alt+s screenshot each-frame            # automatically screenshot every frame
#w add panscan -0.1                     # zoom out with -panscan 0 -fs
#W add panscan +0.1                     #      in
#e add panscan +0.1                     # same as previous binding (discouraged)
# cycle video aspect ratios; "-1" is the container aspect
#A cycle-values video-aspect-override "16:9" "4:3" "2.35:1" "-1"
#POWER quit
#PLAY cycle pause
#PAUSE cycle pause
#PLAYPAUSE cycle pause
#PLAYONLY set pause no
#PAUSEONLY set pause yes
#STOP quit
#FORWARD seek 60
#REWIND seek -60
#NEXT playlist-next
#PREV playlist-prev
#VOLUME_UP add volume 2
#VOLUME_DOWN add volume -2
#MUTE cycle mute
#CLOSE_WIN quit
#CLOSE_WIN {encode} quit 4
#E cycle edition                        # next edition
' ab-loop                              # Set/clear A-B loop points
L cycle-values loop-file "inf" "no"    # toggle infinite looping
ctrl+c quit 4
#DEL script-binding osc/visibility      # cycle OSC display
#ctrl+h cycle-values hwdec "auto" "no"  # cycle hardware decoding
#F8 show_text ${playlist}               # show playlist
#F9 show_text ${track-list}             # show list of audio/sub streams

#
# Legacy bindings (may or may not be removed in the future)
#
#! add chapter -1                       # skip to previous chapter
#@ add chapter 1                        #         next

#
# Not assigned by default
# (not an exhaustive list of unbound commands)
#

g add sub-scale +0.1                  # increase subtitle font size
G add sub-scale -0.1                  # decrease subtitle font size
# ? cycle angle                         # switch DVD/Bluray angle
# ? cycle sub-forced-only               # toggle DVD forced subs
# ? cycle program                       # cycle transport stream programs
# ? stop                                # stop playback (quit or enter idle mode)

```

## `config/mpv/mpv.conf`
```conf
save-position-on-quit=yes
sub-auto=all
ytdl-format="bestvideo[height<=1080]+bestaudio/best"

video-sync=display-resample
interpolation=yes
tscale=oversample

#keepaspect=no

loop-playlist=inf
loop-file=inf

volume-max=200
# video playback speed audio fix
#af=scaletempo=stride=16:overlap=.68:search=10
#af=scaletempo=stride=22:overlap=.55:search=12
af=scaletempo=stride=28:overlap=.9:search=25
#af=rubberband=pitch-scale=0.981818181818181

osd-level=1
no-border
osd-font='Hack'
osd-font-size=40
#osd-bar-h=8.125
osd-bold=no
osd-color='#CCFFFFFF'                   # ARGB format
osd-border-color='#DD322640'            # ARGB format
osd-shadow-offset=1                    # pixel width for osd text and progress bar
osd-bar-align-y=0                       # progress bar y alignment (-1 top, 0 centered, 1 bottom)
osd-border-size=0                       # size for osd text and progress bar
osd-bar-h=3                             # height of osd bar as a fractional percentage of your screen height
osd-bar-w=100                            # width of " " "
#hls-bitrate=max                         # use max quality for HLS streams

#############

# Player #
border=yes
msg-color=yes
msg-module=yes

# Screenshots #                    
screenshot-template="%x\Screens\Screenshot-%F-T%wH.%wM.%wS.%wT-F%{estimated-frame-number}"
screenshot-format=png					# Set screenshot format
screenshot-png-compression=0			# Range is 0 to 10. 0 being no compression.
screenshot-tag-colorspace=yes
screenshot-high-bit-depth=yes			# Same output bitdepth as the video

# OSC/OSD #
osc=no	
osd-bar=no								# Do not remove/comment if mpv_thumbnail_script_client_osc.lua is being used.
osd-font='Hack'				# Set a font for OSC
osd-font-size=45						# Set a font size
osd-color='#CCFFFFFF'                   # ARGB format
osd-border-color='#DD322640'            # ARGB format
osd-bar-align-y=-1                      # progress bar y alignment (-1 top, 0 centered, 1 bottom)
osd-border-size=1                       # size for osd text and progress bar
osd-bar-h=0.2                             # height of osd bar as a fractional percentage of your screen height
osd-bar-w=90                            # width of " " "

#
# Example mpv configuration file
#
# Warning:
#
# The commented example options usually do _not_ set the default values. Call
# mpv with --list-options to see the default values for most options. There is
# no builtin or example mpv.conf with all the defaults.
#
#
# Configuration files are read system-wide from /usr/local/etc/mpv.conf
# and per-user from ~/.config/mpv/mpv.conf, where per-user settings override
# system-wide settings, all of which are overridden by the command line.
#
# Configuration file settings and the command line options use the same
# underlying mechanisms. Most options can be put into the configuration file
# by dropping the preceding '--'. See the man page for a complete list of
# options.
#
# Lines starting with '#' are comments and are ignored.
#
# See the CONFIGURATION FILES section in the man page
# for a detailed description of the syntax.
#
# Profiles should be placed at the bottom of the configuration file to ensure
# that settings wanted as defaults are not restricted to specific profiles.

##################
# video settings #
##################

# Start in fullscreen mode by default.
#fs=yes

# force starting with centered window
#geometry=50%:50%

# don't allow a new window to have a size larger than 90% of the screen size
#autofit-larger=90%x90%

# Do not close the window on exit.
#keep-open=yes

# Do not wait with showing the video window until it has loaded. (This will
# resize the window once video is loaded. Also always shows a window with
# audio.)
#force-window=immediate

# Disable the On Screen Controller (OSC).
#osc=no

# Keep the player window on top of all other windows.
ontop=yes

# Specify high quality video rendering preset (for --vo=gpu only)
# Can cause performance problems with some drivers and GPUs.
#profile=gpu-hq

# Force video to lock on the display's refresh rate, and change video and audio
# speed to some degree to ensure synchronous playback - can cause problems
# with some drivers and desktop environments.
#video-sync=display-resample

# Enable hardware decoding if available. Often, this does not work with all
# video outputs, but should work well with default settings on most systems.
# If performance or energy usage is an issue, forcing the vdpau or vaapi VOs
# may or may not help.
#hwdec=auto
hwdec=vaapi
vo=gpu
gpu-context=wayland

##################
# audio settings #
##################

# Specify default audio device. You can list devices with: --audio-device=help
# The option takes the device string (the stuff between the '...').
#audio-device=alsa/default

# Do not filter audio to keep pitch when changing playback speed.
#audio-pitch-correction=no

# Output 5.1 audio natively, and upmix/downmix audio with a different format.
#audio-channels=5.1
# Disable any automatic remix, _if_ the audio output accepts the audio format.
# of the currently played file. See caveats mentioned in the manpage.
# (The default is "auto-safe", see manpage.)
#audio-channels=auto

##################
# other settings #
##################

# Pretend to be a web browser. Might fix playback with some streaming sites,
# but also will break with shoutcast streams.
#user-agent="Mozilla/5.0"

# cache settings
#
# Use a large seekable RAM cache even for local input.
#cache=yes
#
# Use extra large RAM cache (needs cache=yes to make it useful).
#demuxer-max-bytes=500M
#demuxer-max-back-bytes=100M
#
# Disable the behavior that the player will pause if the cache goes below a
# certain fill size.
#cache-pause=no
#
# Store cache payload on the hard disk instead of in RAM. (This may negatively
# impact performance unless used for slow input such as network.)
#cache-dir=~/.cache/
#cache-on-disk=yes

# Display English subtitles if available.
#slang=en

# Play Finnish audio if available, fall back to English otherwise.
#alang=fi,en

# Change subtitle encoding. For Arabic subtitles use 'cp1256'.
# If the file seems to be valid UTF-8, prefer UTF-8.
# (You can add '+' in front of the codepage to force it.)
#sub-codepage=cp1256

# You can also include other configuration files.
#include=/path/to/the/file/you/want/to/include

############
# Profiles #
############

# The options declared as part of profiles override global default settings,
# but only take effect when the profile is active.

# The following profile can be enabled on the command line with: --profile=eye-cancer

#[eye-cancer]
#sharpen=5

```

## `config/mpv/script-opts/torque-progressbar/main.conf`
```conf
# Sets the height of the rectangular area at the bottom of the screen that expands
# the progress bar and shows playback time information when the mouse is hovered
# over it.
hover-zone-height=40

# Sets the height of the rectangular area at the top of the screen that shows the
# file name and system time when the mouse is hovered over it.
top-hover-zone-height=40

# Acts as a multiplier to increase the size of every UI element. Useful for high-
# DPI displays that cause the UI to be rendered too small (happens at least on
# macOS).
display-scale-factor=1

# Default style that is applied to all UI elements. A string of ASS override tags.
# Individual elements have their own style settings which override the tags here.
# Changing the font will likely require changing the hover-time margin settings
# and the offscreen-pos settings.
# 
# Here are some useful ASS override tags (omit square brackets):
# \fn[Font Name]: sets the font to the named font.
# \fs[number]: sets the font size to the given number.
# \b[1/0]: sets the text bold or not (\b1 is bold, \b0 is regular weight).
# \i[1/0]: sets the text italic or not (same semantics as bold).
# \bord[number]: sets the outline width to the given number (in pixels).
# \shad[number]: sets the shadow size to the given number (pixels).
# \c&H[BBGGRR]&: sets the fill color for the text to the given color (hex pairs in
# 	             the order, blue, green, red).
# \3c&H[BBGGRR]&: sets the outline color of the text to the given color.
# \4c&H[BBGGRR]&: sets the shadow color of the text to the given color.
# \alpha&H[AA]&: sets the line's transparency as a hex pair. 00 is fully opaque
#                and FF is fully transparent. Some UI elements are composed of
#                multiple layered lines, so adding transparency may not look good.
#                For further granularity, \1a&H[AA]& controls the fill opacity,
#                \3a&H[AA]& controls the outline opacity, and \4a&H[AA]& controls
#                the shadow opacity.
default-style=\fnSource Sans Pro\b1\bord2\shad0\fs30\c&HFC799E&\3c&H2D2D2D&

# Controls whether or not the progress bar is drawn at all. If this is disabled,
# it also (naturally) disables the click-to-seek functionality.
enable-bar=yes

# Causes the bar to not be drawn unless the mouse is hovering over it or a
# request-display call is active. This is somewhat redundant with setting bar-
# height-inactive=0, except that it can allow for very rudimentary context-
# sensitive behavior because it can be toggled at runtime. For example, by using
# the binding `f cycle pause; script-binding progressbar/toggle-inactive-bar`, it
# is possible to have the bar be persistently present only in windowed or
# fullscreen contexts, depending on the default setting.
bar-hide-inactive=yes

# Sets the height of the bar display when the mouse is not in the active zone and
# there is no request-display active. A value of 0 or less will cause bar-hide-
# inactive to be set to true and the bar height to be set to 1. This should result
# in the desired behavior while avoiding annoying debug logging in mpv (libass
# does not like zero-height objects).
bar-height-inactive=5

# Sets the height of the bar display when the mouse is in the active zone or
# request-display is active. There is no logic attached to this, so 0 or negative
# values may have unexpected results.
bar-height-active=20

# If greater than zero, changes the progress bar style to be a small segment
# rather than a continuous bar and sets its width.
progress-bar-width=0

# Affects precision of seeks due to clicks on the progress bar. Should be 'exact' or
# 'keyframes'. Exact is slightly slower, but won't jump around between two
# different times when clicking in the same place.
# 
# Actually, this gets passed directly into the `seek` command, so the value can be
# any of the arguments supported by mpv, though the ones above are the only ones
# that really make sense.
seek-precision=exact

# Causes the progress bar background layer to automatically size itself to the
# tallest of the cache or progress bars. Useful for improving contrast but can
# make the bar take up more screen space. Has no effect if the cache bar height is
# less than the bar height.
bar-background-adaptive=yes

# Placement of the cache bar. Valid values are 'overlay' and 'underlay'.
# 
# 'overlay' causes the cache bar to be drawn on top of the foreground layer of the
# bar, allowing the display of seek ranges that have already been encountered.
# 
# 'underlay' draws the cache bar between the foreground and background layers. Any
# demuxer cache ranges that are prior to the current playback point will not be
# shown. This matches the previous behavior.
bar-cache-position=overlay

# Sets the height of the cache bar display when the mouse is not in the active
# zone and there is no request-display active. Useful in combination with bar-
# cache-position to control whether or not the cache bar is occluded by (or
# occludes) the progress bar.
bar-cache-height-inactive=2

# Sets the height of the cache bar display when the mouse is in the active zone or
# request-display is active. Useful in combination with bar-cache- position to
# control whether or not the cache bar is occluded by (or occludes) the progress
# bar.
bar-cache-height-active=10

# A string of ASS override tags that get applied to all three layers of the bar:
# progress, cache, and background. You probably don't want to remove \bord0 unless
# your default-style includes it.
bar-default-style=\bord0\shad0

# A string of ASS override tags that get applied only to the progress layer of the
# bar.
bar-foreground-style=

# A string of ASS override tags that get applied only to the cache layer of the
# bar, particularly the part of the cache bar that is behind the current playback
# position. The default sets only the color.
bar-cache-style=\c&H515151&

# A string of ASS override tags that get applied only to the cache layer of the
# bar, particularly the part of the cache bar that is after the current playback
# position. The tags specified here are applied after bar-cache-style and override
# them. Leaving this blank will leave the style the same as specified by bar-
# cache-style. The split does not account for a nonzero progress-bar-width and may
# look odd when used in tandem with that setting.
bar-cache-background-style=

# A string of ASS override tags that get applied only to the background layer of
# the bar. The default sets only the color.
bar-background-style=\c&H2D2D2D&

# Sets whether or not the elapsed time is displayed at all.
enable-elapsed-time=yes

# A string of ASS override tags that get applied only to the elapsed time display.
elapsed-style=

# Controls how far from the left edge of the window the elapsed time display is
# positioned.
elapsed-left-margin=4

# Controls how far above the expanded progress bar the elapsed time display is
# positioned.
elapsed-bottom-margin=0

# Sets whether or not the remaining time is displayed at all.
enable-remaining-time=yes

# A string of ASS override tags that get applied only to the remaining time
# display.
remaining-style=

# Controls how far from the right edge of the window the remaining time display is
# positioned.
remaining-right-margin=4

# Controls how far above the expanded progress bar the remaining time display is
# positioned.
remaining-bottom-margin=0

# Sets whether or not the calculated time corresponding to the mouse position
# is displayed when the mouse hovers over the progress bar.
enable-hover-time=yes

# A string of ASS override tags that get applied only to the hover time display.
# Unfortunately, due to the way the hover time display is animated, alpha values
# set here will be overridden. This is subject to change in future versions.
hover-time-style=\fs26

# Controls how close to the left edge of the window the hover time display can
# get. If this value is too small, it will end up overlapping the elapsed time
# display.
hover-time-left-margin=120

# Controls how close to the right edge of the window the hover time display can
# get. If this value is too small, it will end up overlapping the remaining time
# display.
hover-time-right-margin=130

# Controls how far above the expanded progress bar the remaining time display is
# positioned.
hover-time-bottom-margin=0

# Sets whether or not the video title is displayed at all.
enable-title=yes

# A string of ASS override tags that get applied only to the video title display.
title-style=

# Controls how far from the left edge of the window the video title display is
# positioned.
title-left-margin=4

# Controls how far from the top edge of the window the video title display is
# positioned.
title-top-margin=0

# Controls whether or not the script logs the video title and playlist position
# to the console every time a new video starts.
title-print-to-cli=yes

# Sets whether or not the system time is displayed at all.
enable-system-time=yes

# A string of ASS override tags that get applied only to the system time display.
system-time-style=

# Sets the format used for the system time display. This must be a strftime-
# compatible format string.
system-time-format=%H:%M

# Controls how far from the right edge of the window the system time display is
# positioned.
system-time-right-margin=4

# Controls how far from the top edge of the window the system time display is
# positioned.
system-time-top-margin=0

# Sets whether or not the pause indicator is displayed. The pause indicator is a
# momentary icon that flashes in the middle of the screen, similar to youtube.
pause-indicator=no

# A string of ASS override tags that get applied only to the foreground of the
# pause indicator.
pause-indicator-foreground-style=\c&HFC799E&

# A string of ASS override tags that get applied only to the background of the
# pause indicator.
pause-indicator-background-style=\c&H2D2D2D&

# Sets whether or not the progress bar is decorated with chapter markers. Due to
# the way the chapter markers are currently implemented, videos with a large
# number of chapters may slow down the script somewhat, but I have yet to run
# into this being a problem.
enable-chapter-markers=yes

# Controls the width of each chapter marker when the progress bar is inactive.
chapter-marker-width=2

# Controls the width of each chapter marker when the progress bar is active.
chapter-marker-width-active=4

# Modifies the height of the chapter markers when the progress bar is active. Acts
# as a multiplier on the height of the active progress bar. A value greater than 1
# will cause the markers to be taller than the expanded progress bar, whereas a
# value less than 1 will cause them to be shorter.
chapter-marker-active-height-fraction=1

# A string of ASS override tags that get applied only to chapter markers that have
# not yet been passed.
chapter-marker-before-style=\c&HFC799E&

# A string of ASS override tags that get applied only to chapter markers that have
# already been passed.
chapter-marker-after-style=\c&H2D2D2D&

# Sets the amount of time in seconds that the UI stays on the screen after it
# receives a request-display signal. A value of 0 will keep the display on screen
# only as long as the key bound to it is held down.
#request-display-duration=1
request-display-duration=2

# Controls how often the display is redrawn, in seconds. This does not seem to
# significantly affect the smoothness of animations, and it is subject to the
# accuracy limits imposed by the scheduler mpv uses. Probably not worth changing
# unless you have major performance problems.
redraw-period=0.03

# Controls how long the UI animations take. A value of 0 disables all animations
# (which breaks the pause indicator).
#animation-duration=0.25
animation-duration=0

# Controls how far off the left side of the window the elapsed time display tries
# to move when it is inactive. If you use a non-default font, this value may need
# to be tweaked. If this value is not far enough off-screen, the elapsed display
# will disappear without animating all the way off-screen. Positive values will
# cause the display to animate the wrong direction.
elapsed-offscreen-pos=-100

# Controls how far off the left side of the window the remaining time display
# tries to move when it is inactive. If you use a non-default font, this value may
# need to be tweaked. If this value is not far enough off-screen, the elapsed
# display will disappear without animating all the way off-screen. Positive values
# will cause the display to animate the wrong direction.
remaining-offscreen-pos=-100

# Controls how far off the bottom of the window the mouse hover time display tries
# to move when it is inactive. If you use a non-default font, this value may need
# to be tweaked. If this value is not far enough off-screen, the elapsed
# display will disappear without animating all the way off-screen. Positive values
# will cause the display to animate the wrong direction.
hover-time-offscreen-pos=-50

# Controls how far off the left side of the window the system time display tries
# to move when it is inactive. If you use a non-default font, this value may need
# to be tweaked. If this value is not far enough off-screen, the elapsed display
# will disappear without animating all the way off-screen. Positive values will
# cause the display to animate the wrong direction.
system-time-offscreen-pos=-100

# Controls how far off the left side of the window the video title display tries
# to move when it is inactive. If you use a non-default font, this value may need
# to be tweaked. If this value is not far enough off-screen, the elapsed display
# will disappear without animating all the way off-screen. Positive values will
# cause the display to animate the wrong direction.
title-offscreen-pos=-40


```

## `config/mpv/scripts/mpv-i3-floating-centered.lua`
```lua
local utils = require 'mp.utils'
local pid = utils.getpid()

-- Безопасная функция для запуска команд напрямую без оболочки sh
local function run_cmd(args)
    local res = utils.subprocess({args = args, subprocess_capture_output = true})
    if res and res.status == 0 then
        return res.stdout
    end
    return nil
end

local function center_floating_mpv()
   -- Запуск xdotool напрямую
   local xdotool_out = run_cmd({"xdotool", "search", "--pid", tostring(pid)})
   if not xdotool_out then return end
   
   -- Берем только первую строчку ID окна
   local mpv_window_id = xdotool_out:match("[^\r\n]+")
   if not mpv_window_id then return end

   -- Запуск xprop напрямую
   local floating_info = run_cmd({"xprop", "-id", mpv_window_id})
   if not floating_info then return end

   -- Если окно плавающее, центрируем его через i3-msg напрямую
   if string.match(floating_info, "FLOATING") then
      utils.subprocess({args = {"i3-msg", "-q", "[id=" .. mpv_window_id .. "] move position center"}})
   end
end

mp.register_event("playback-restart", center_floating_mpv)
mp.observe_property("fullscreen", "bool", center_floating_mpv)

```

## `config/mpv/scripts/mpv-i3-floating-centered.lua.orig`
```orig
local utils = require 'mp.utils'

local pid = utils.getpid()

local function center_floating_mpv()
   mpv_window_id = io.popen("xdotool search --pid " .. pid):read()

   -- mpv can have a slight delay in launching a window, or be called without one at all
   if mpv_window_id == nil then return end

   floating = io.popen("xprop -id " .. mpv_window_id):read("*a")
   if string.match(floating, "FLOATING") then
      os.execute("i3-msg -q '[id=" .. mpv_window_id  .. "]' move position center")
   end
end

mp.register_event("playback-restart", center_floating_mpv)
-- mpv should still be centered when fullscreen is toggled
mp.observe_property("fullscreen", "bool", center_floating_mpv)

```

## `config/mpv/scripts/osd_clock.lua`
```lua
local msg = require('mp.msg')
local log = {
  debug = function(format, ...)
    return msg.debug(format:format(...))
  end,
  info = function(format, ...)
    return msg.info(format:format(...))
  end,
  warn = function(format, ...)
    return msg.warn(format:format(...))
  end,
  dump = function(item, ignore)
    if "table" ~= type(item) then
      msg.info(tostring(item))
      return 
    end
    local count = 1
    local tablecount = 1
    local result = {
      "{ @" .. tostring(tablecount)
    }
    local seen = {
      [item] = tablecount
    }
    local recurse
    recurse = function(item, space)
      for key, value in pairs(item) do
        if not (key == ignore) then
          if "table" == type(value) then
            if not (seen[value]) then
              tablecount = tablecount + 1
              seen[value] = tablecount
              count = count + 1
              result[count] = space .. tostring(key) .. ": { @" .. tostring(tablecount)
              recurse(value, space .. "  ")
              count = count + 1
              result[count] = space .. "}"
            else
              count = count + 1
              result[count] = space .. tostring(key) .. ": @" .. tostring(seen[value])
            end
          else
            if "string" == type(value) then
              value = ("%q"):format(value)
            end
            count = count + 1
            result[count] = space .. tostring(key) .. ": " .. tostring(value)
          end
        end
      end
    end
    recurse(item, "  ")
    count = count + 1
    result[count] = "}"
    return msg.info(table.concat(result, "\n"))
  end
}
local options = require('mp.options')
local utils = require('mp.utils')
local script_name = 'torque-progressbar'
mp.get_osd_size = mp.get_osd_size or mp.get_screen_size
local settings = {
  _defaults = { }
}
local settingsMeta = {
  _reload = function(self)
    for key, value in pairs(self._defaults) do
      settings[key] = value
    end
    options.read_options(self, script_name .. '/main')
    if self['bar-height-inactive'] <= 0 then
      self['bar-hide-inactive'] = true
      self['bar-height-inactive'] = 1
    end
  end,
  _migrate = function(self)
    local pathSep = package.config:sub(1, 1)
    local onWindows = pathSep == '\\'
    local mv
    mv = function(oldFile, newFile)
      local cmd = {
        args = {
          'mv',
          oldConfig,
          newConfig
        }
      }
      if onWindows then
        local oldfile = oldFile:gsub('/', pathSep)
        newFile = newFile:gsub('/', pathSep)
        cmd = {
          args = {
            'cmd',
            '/Q',
            '/C',
            'move',
            '/Y',
            oldfile,
            newFile
          }
        }
      end
      return utils.subprocess(cmd)
    end
    local mkdir
    mkdir = function(directory)
      local cmd = {
        args = {
          'mkdir',
          '-p',
          directory
        }
      }
      if onWindows then
        directory = directory:gsub('/', pathSep)
        cmd = {
          args = {
            'cmd',
            '/Q',
            '/C',
            'mkdir',
            directory
          }
        }
      end
      return utils.subprocess(cmd)
    end
    local settingsDirectories = {
      'script-opts',
      'lua-settings'
    }
    local oldConfigFiles
    do
      local _accum_0 = { }
      local _len_0 = 1
      for _index_0 = 1, #settingsDirectories do
        local dir = settingsDirectories[_index_0]
        _accum_0[_len_0] = ('%s/%s.conf'):format(dir, script_name)
        _len_0 = _len_0 + 1
      end
      oldConfigFiles = _accum_0
    end
    local newConfigFiles
    do
      local _accum_0 = { }
      local _len_0 = 1
      for _index_0 = 1, #settingsDirectories do
        local dir = settingsDirectories[_index_0]
        _accum_0[_len_0] = ('%s/%s/main.conf'):format(dir, script_name)
        _len_0 = _len_0 + 1
      end
      newConfigFiles = _accum_0
    end
    local oldConfig = nil
    local oldConfigIndex = 1
    local newConfigFile = nil
    local newConfig = nil
    for idx, file in ipairs(oldConfigFiles) do
      log.debug(('checking for old config "%s"'):format(file))
      oldConfig = mp.find_config_file(file)
      if oldConfig then
        log.debug(('found "%s"'):format(oldConfig))
        oldConfigIndex = idx
        break
      end
    end
    if not (oldConfig) then
      log.debug('No old config file found. Migration finished.')
      return 
    end
    for _index_0 = 1, #newConfigFiles do
      local file = newConfigFiles[_index_0]
      log.debug(('checking for new config "%s"'):format(file))
      newConfig = mp.find_config_file(file)
      if newConfig then
        log.debug(('found "%s"'):format(newConfig))
        newConfigFile = file
        break
      end
    end
    if oldConfig and not newConfig then
      log.debug(('Found "%s". Processing migration.'):format(oldConfig))
      newConfigFile = newConfigFiles[oldConfigIndex]
      local baseConfigFolder, _ = utils.split_path(oldConfig)
      local configDir = utils.join_path(baseConfigFolder, script_name)
      newConfig = utils.join_path(configDir, 'main.conf')
      log.info(('Old configuration detected. Attempting to migrate "%s" -> "%s"'):format(oldConfig, newConfig))
      local dirExists = mp.find_config_file(configDir)
      if dirExists and not utils.readdir(configDir) then
        log.warn(('Configuration migration failed. "%s" exists and does not appear to be a folder'):format(configDir))
        return 
      else
        if not dirExists then
          log.debug(('Attempting to create directory "%s"'):format(configDir))
          local res = mkdir(configDir)
          if res.error or res.status ~= 0 then
            log.warn(('Making directory "%s" failed.'):format(configDir))
            return 
          end
          log.debug('successfully created directory.')
        else
          log.debug(('Directory "%s" already exists. Continuing.'):format(configDir))
        end
      end
      log.debug(('Attempting to move "%s" -> "%s"'):format(oldConfig, newConfig))
      local res = mv(oldConfig, newConfig)
      if res.error or res.status ~= 0 then
        log.warn(('Moving file "%s" -> "%s" failed.'):format(oldConfig, newConfig))
        return 
      end
      if mp.find_config_file(newConfigFile) then
        return log.info('Configuration successfully migrated.')
      else
        return log.warn(('Cannot find "%s". Migration mysteriously failed?'):format(newConfigFile))
      end
    end
  end,
  __newindex = function(self, key, value)
    self._defaults[key] = value
    return rawset(self, key, value)
  end
}
settingsMeta.__index = settingsMeta
setmetatable(settings, settingsMeta)
settings:_migrate()
local helpText = { }
settings['hover-zone-height'] = 40
helpText['hover-zone-height'] = [[Sets the height of the rectangular area at the bottom of the screen that expands
the progress bar and shows playback time information when the mouse is hovered
over it.
]]
settings['top-hover-zone-height'] = 40
helpText['top-hover-zone-height'] = [[Sets the height of the rectangular area at the top of the screen that shows the
file name and system time when the mouse is hovered over it.
]]
settings['display-scale-factor'] = 1
helpText['display-scale-factor'] = [[Acts as a multiplier to increase the size of every UI element. Useful for high-
DPI displays that cause the UI to be rendered too small (happens at least on
macOS).
]]
settings['default-style'] = [[\fnSource Sans Pro\b1\bord2\shad0\fs30\c&HFC799E&\3c&H2D2D2D&]]
helpText['default-style'] = [[Default style that is applied to all UI elements. A string of ASS override tags.
Individual elements have their own style settings which override the tags here.
Changing the font will likely require changing the hover-time margin settings
and the offscreen-pos settings.

Here are some useful ASS override tags (omit square brackets):
\fn[Font Name]: sets the font to the named font.
\fs[number]: sets the font size to the given number.
\b[1/0]: sets the text bold or not (\b1 is bold, \b0 is regular weight).
\i[1/0]: sets the text italic or not (same semantics as bold).
\bord[number]: sets the outline width to the given number (in pixels).
\shad[number]: sets the shadow size to the given number (pixels).
\c&H[BBGGRR]&: sets the fill color for the text to the given color (hex pairs in
	             the order, blue, green, red).
\3c&H[BBGGRR]&: sets the outline color of the text to the given color.
\4c&H[BBGGRR]&: sets the shadow color of the text to the given color.
\alpha&H[AA]&: sets the line's transparency as a hex pair. 00 is fully opaque
               and FF is fully transparent. Some UI elements are composed of
               multiple layered lines, so adding transparency may not look good.
               For further granularity, \1a&H[AA]& controls the fill opacity,
               \3a&H[AA]& controls the outline opacity, and \4a&H[AA]& controls
               the shadow opacity.
]]
settings['enable-bar'] = true
helpText['enable-bar'] = [[Controls whether or not the progress bar is drawn at all. If this is disabled,
it also (naturally) disables the click-to-seek functionality.
]]
settings['bar-hide-inactive'] = false
helpText['bar-hide-inactive'] = [[Causes the bar to not be drawn unless the mouse is hovering over it or a
request-display call is active. This is somewhat redundant with setting bar-
height-inactive=0, except that it can allow for very rudimentary context-
sensitive behavior because it can be toggled at runtime. For example, by using
the binding `f cycle pause; script-binding progressbar/toggle-inactive-bar`, it
is possible to have the bar be persistently present only in windowed or
fullscreen contexts, depending on the default setting.
]]
settings['bar-height-inactive'] = 3
helpText['bar-height-inactive'] = [[Sets the height of the bar display when the mouse is not in the active zone and
there is no request-display active. A value of 0 or less will cause bar-hide-
inactive to be set to true and the bar height to be set to 1. This should result
in the desired behavior while avoiding annoying debug logging in mpv (libass
does not like zero-height objects).
]]
settings['bar-height-active'] = 8
helpText['bar-height-active'] = [[Sets the height of the bar display when the mouse is in the active zone or
request-display is active. There is no logic attached to this, so 0 or negative
values may have unexpected results.
]]
settings['progress-bar-width'] = 0
helpText['progress-bar-width'] = [[If greater than zero, changes the progress bar style to be a small segment
rather than a continuous bar and sets its width.
]]
settings['seek-precision'] = 'exact'
helpText['seek-precision'] = [[Affects precision of seeks due to clicks on the progress bar. Should be 'exact' or
'keyframes'. Exact is slightly slower, but won't jump around between two
different times when clicking in the same place.

Actually, this gets passed directly into the `seek` command, so the value can be
any of the arguments supported by mpv, though the ones above are the only ones
that really make sense.
]]
settings['bar-background-adaptive'] = true
helpText['bar-background-adaptive'] = [[Causes the progress bar background layer to automatically size itself to the
tallest of the cache or progress bars. Useful for improving contrast but can
make the bar take up more screen space. Has no effect if the cache bar height is
less than the bar height.
]]
settings['bar-cache-position'] = 'overlay'
helpText['bar-cache-position'] = [[Placement of the cache bar. Valid values are 'overlay' and 'underlay'.

'overlay' causes the cache bar to be drawn on top of the foreground layer of the
bar, allowing the display of seek ranges that have already been encountered.

'underlay' draws the cache bar between the foreground and background layers. Any
demuxer cache ranges that are prior to the current playback point will not be
shown. This matches the previous behavior.
]]
settings['bar-cache-height-inactive'] = 1.5
helpText['bar-cache-height-inactive'] = [[Sets the height of the cache bar display when the mouse is not in the active
zone and there is no request-display active. Useful in combination with bar-
cache-position to control whether or not the cache bar is occluded by (or
occludes) the progress bar.
]]
settings['bar-cache-height-active'] = 4
helpText['bar-cache-height-active'] = [[Sets the height of the cache bar display when the mouse is in the active zone or
request-display is active. Useful in combination with bar-cache- position to
control whether or not the cache bar is occluded by (or occludes) the progress
bar.
]]
settings['bar-default-style'] = [[\bord0\shad0]]
helpText['bar-default-style'] = [[A string of ASS override tags that get applied to all three layers of the bar:
progress, cache, and background. You probably don't want to remove \bord0 unless
your default-style includes it.
]]
settings['bar-foreground-style'] = ''
helpText['bar-foreground-style'] = [[A string of ASS override tags that get applied only to the progress layer of the
bar.
]]
settings['bar-cache-style'] = [[\c&H515151&]]
helpText['bar-cache-style'] = [[A string of ASS override tags that get applied only to the cache layer of the
bar, particularly the part of the cache bar that is behind the current playback
position. The default sets only the color.
]]
settings['bar-cache-background-style'] = [[]]
helpText['bar-cache-background-style'] = [[A string of ASS override tags that get applied only to the cache layer of the
bar, particularly the part of the cache bar that is after the current playback
position. The tags specified here are applied after bar-cache-style and override
them. Leaving this blank will leave the style the same as specified by bar-
cache-style. The split does not account for a nonzero progress-bar-width and may
look odd when used in tandem with that setting.
]]
settings['bar-background-style'] = [[\c&H2D2D2D&]]
helpText['bar-background-style'] = [[A string of ASS override tags that get applied only to the background layer of
the bar. The default sets only the color.
]]
settings['enable-elapsed-time'] = true
helpText['enable-elapsed-time'] = [[Sets whether or not the elapsed time is displayed at all.
]]
settings['elapsed-style'] = ''
helpText['elapsed-style'] = [[A string of ASS override tags that get applied only to the elapsed time display.
]]
settings['elapsed-left-margin'] = 4
helpText['elapsed-left-margin'] = [[Controls how far from the left edge of the window the elapsed time display is
positioned.
]]
settings['elapsed-bottom-margin'] = 0
helpText['elapsed-bottom-margin'] = [[Controls how far above the expanded progress bar the elapsed time display is
positioned.
]]
settings['enable-remaining-time'] = true
helpText['enable-remaining-time'] = [[Sets whether or not the remaining time is displayed at all.
]]
settings['remaining-style'] = ''
helpText['remaining-style'] = [[A string of ASS override tags that get applied only to the remaining time
display.
]]
settings['remaining-right-margin'] = 4
helpText['remaining-right-margin'] = [[Controls how far from the right edge of the window the remaining time display is
positioned.
]]
settings['remaining-bottom-margin'] = 0
helpText['remaining-bottom-margin'] = [[Controls how far above the expanded progress bar the remaining time display is
positioned.
]]
settings['enable-hover-time'] = true
helpText['enable-hover-time'] = [[Sets whether or not the calculated time corresponding to the mouse position
is displayed when the mouse hovers over the progress bar.
]]
settings['hover-time-style'] = [[\fs26]]
helpText['hover-time-style'] = [[A string of ASS override tags that get applied only to the hover time display.
Unfortunately, due to the way the hover time display is animated, alpha values
set here will be overridden. This is subject to change in future versions.
]]
settings['hover-time-left-margin'] = 120
helpText['hover-time-left-margin'] = [[Controls how close to the left edge of the window the hover time display can
get. If this value is too small, it will end up overlapping the elapsed time
display.
]]
settings['hover-time-right-margin'] = 130
helpText['hover-time-right-margin'] = [[Controls how close to the right edge of the window the hover time display can
get. If this value is too small, it will end up overlapping the remaining time
display.
]]
settings['hover-time-bottom-margin'] = 0
helpText['hover-time-bottom-margin'] = [[Controls how far above the expanded progress bar the remaining time display is
positioned.
]]
settings['enable-title'] = true
helpText['enable-title'] = [[Sets whether or not the video title is displayed at all.
]]
settings['title-style'] = ''
helpText['title-style'] = [[A string of ASS override tags that get applied only to the video title display.
]]
settings['title-left-margin'] = 4
helpText['title-left-margin'] = [[Controls how far from the left edge of the window the video title display is
positioned.
]]
settings['title-top-margin'] = 0
helpText['title-top-margin'] = [[Controls how far from the top edge of the window the video title display is
positioned.
]]
settings['title-print-to-cli'] = true
helpText['title-print-to-cli'] = [[Controls whether or not the script logs the video title and playlist position
to the console every time a new video starts.
]]
settings['enable-system-time'] = true
helpText['enable-system-time'] = [[Sets whether or not the system time is displayed at all.
]]
settings['system-time-style'] = ''
helpText['system-time-style'] = [[A string of ASS override tags that get applied only to the system time display.
]]
settings['system-time-format'] = '%H:%M'
helpText['system-time-format'] = [[Sets the format used for the system time display. This must be a strftime-
compatible format string.
]]
settings['system-time-right-margin'] = 4
helpText['system-time-right-margin'] = [[Controls how far from the right edge of the window the system time display is
positioned.
]]
settings['system-time-top-margin'] = 0
helpText['system-time-top-margin'] = [[Controls how far from the top edge of the window the system time display is
positioned.
]]
settings['pause-indicator'] = true
helpText['pause-indicator'] = [[Sets whether or not the pause indicator is displayed. The pause indicator is a
momentary icon that flashes in the middle of the screen, similar to youtube.
]]
settings['pause-indicator-foreground-style'] = [[\c&HFC799E&]]
helpText['pause-indicator-foreground-style'] = [[A string of ASS override tags that get applied only to the foreground of the
pause indicator.
]]
settings['pause-indicator-background-style'] = [[\c&H2D2D2D&]]
helpText['pause-indicator-background-style'] = [[A string of ASS override tags that get applied only to the background of the
pause indicator.
]]
settings['enable-chapter-markers'] = true
helpText['enable-chapter-markers'] = [[Sets whether or not the progress bar is decorated with chapter markers. Due to
the way the chapter markers are currently implemented, videos with a large
number of chapters may slow down the script somewhat, but I have yet to run
into this being a problem.
]]
settings['chapter-marker-width'] = 2
helpText['chapter-marker-width'] = [[Controls the width of each chapter marker when the progress bar is inactive.
]]
settings['chapter-marker-width-active'] = 4
helpText['chapter-marker-width-active'] = [[Controls the width of each chapter marker when the progress bar is active.
]]
settings['chapter-marker-active-height-fraction'] = 1
helpText['chapter-marker-active-height-fraction'] = [[Modifies the height of the chapter markers when the progress bar is active. Acts
as a multiplier on the height of the active progress bar. A value greater than 1
will cause the markers to be taller than the expanded progress bar, whereas a
value less than 1 will cause them to be shorter.
]]
settings['chapter-marker-before-style'] = [[\c&HFC799E&]]
helpText['chapter-marker-before-style'] = [[A string of ASS override tags that get applied only to chapter markers that have
not yet been passed.
]]
settings['chapter-marker-after-style'] = [[\c&H2D2D2D&]]
helpText['chapter-marker-after-style'] = [[A string of ASS override tags that get applied only to chapter markers that have
already been passed.
]]
settings['request-display-duration'] = 1
helpText['request-display-duration'] = [[Sets the amount of time in seconds that the UI stays on the screen after it
receives a request-display signal. A value of 0 will keep the display on screen
only as long as the key bound to it is held down.
]]
settings['redraw-period'] = 0.03
helpText['redraw-period'] = [[Controls how often the display is redrawn, in seconds. This does not seem to
significantly affect the smoothness of animations, and it is subject to the
accuracy limits imposed by the scheduler mpv uses. Probably not worth changing
unless you have major performance problems.
]]
settings['animation-duration'] = 0.25
helpText['animation-duration'] = [[Controls how long the UI animations take. A value of 0 disables all animations
(which breaks the pause indicator).
]]
settings['elapsed-offscreen-pos'] = -100
helpText['elapsed-offscreen-pos'] = [[Controls how far off the left side of the window the elapsed time display tries
to move when it is inactive. If you use a non-default font, this value may need
to be tweaked. If this value is not far enough off-screen, the elapsed display
will disappear without animating all the way off-screen. Positive values will
cause the display to animate the wrong direction.
]]
settings['remaining-offscreen-pos'] = -100
helpText['remaining-offscreen-pos'] = [[Controls how far off the left side of the window the remaining time display
tries to move when it is inactive. If you use a non-default font, this value may
need to be tweaked. If this value is not far enough off-screen, the elapsed
display will disappear without animating all the way off-screen. Positive values
will cause the display to animate the wrong direction.
]]
settings['hover-time-offscreen-pos'] = -50
helpText['hover-time-offscreen-pos'] = [[Controls how far off the bottom of the window the mouse hover time display tries
to move when it is inactive. If you use a non-default font, this value may need
to be tweaked. If this value is not far enough off-screen, the elapsed
display will disappear without animating all the way off-screen. Positive values
will cause the display to animate the wrong direction.
]]
settings['system-time-offscreen-pos'] = -100
helpText['system-time-offscreen-pos'] = [[Controls how far off the left side of the window the system time display tries
to move when it is inactive. If you use a non-default font, this value may need
to be tweaked. If this value is not far enough off-screen, the elapsed display
will disappear without animating all the way off-screen. Positive values will
cause the display to animate the wrong direction.
]]
settings['title-offscreen-pos'] = -40
helpText['title-offscreen-pos'] = [[Controls how far off the left side of the window the video title display tries
to move when it is inactive. If you use a non-default font, this value may need
to be tweaked. If this value is not far enough off-screen, the elapsed display
will disappear without animating all the way off-screen. Positive values will
cause the display to animate the wrong direction.
]]
settings:_reload()
local Stack
do
  local _class_0
  local removeElementMetadata, reindex
  local _base_0 = {
    insert = function(self, element, index)
      if index then
        table.insert(self, index, element)
        element[self] = index
      else
        table.insert(self, element)
        element[self] = #self
      end
      if self.containmentKey then
        element[self.containmentKey] = true
      end
    end,
    remove = function(self, element)
      if element[self] == nil then
        error("Trying to remove an element that doesn't exist in this stack.")
      end
      table.remove(self, element[self])
      reindex(self, element[self])
      return removeElementMetadata(self, element)
    end,
    clear = function(self)
      local element = table.remove(self)
      while element do
        removeElementMetadata(self, element)
        element = table.remove(self)
      end
    end,
    removeSortedList = function(self, elementList)
      if #elementList < 1 then
        return 
      end
      for i = 1, #elementList - 1 do
        local element = table.remove(elementList)
        table.remove(self, element[self])
        removeElementMetadata(self, element)
      end
      local lastElement = table.remove(elementList)
      table.remove(self, lastElement[self])
      reindex(self, lastElement[self])
      return removeElementMetadata(self, lastElement)
    end,
    removeList = function(self, elementList)
      table.sort(elementList, function(a, b)
        return a[self] < b[self]
      end)
      return self:removeSortedList(elementList)
    end
  }
  _base_0.__index = _base_0
  _class_0 = setmetatable({
    __init = function(self, containmentKey)
      self.containmentKey = containmentKey
    end,
    __base = _base_0,
    __name = "Stack"
  }, {
    __index = _base_0,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  local self = _class_0
  removeElementMetadata = function(self, element)
    element[self] = nil
    if self.containmentKey then
      element[self.containmentKey] = false
    end
  end
  reindex = function(self, start)
    if start == nil then
      start = 1
    end
    for i = start, #self do
      (self[i])[self] = i
    end
  end
  Stack = _class_0
end
local Window
do
  local _class_0
  local osdScale
  local _base_0 = { }
  _base_0.__index = _base_0
  _class_0 = setmetatable({
    __init = function() end,
    __base = _base_0,
    __name = "Window"
  }, {
    __index = _base_0,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  local self = _class_0
  osdScale = settings['display-scale-factor']
  self.__class.w, self.__class.h = 0, 0
  self.update = function(self)
    local w, h = mp.get_osd_size()
    w, h = math.floor(w / osdScale), math.floor(h / osdScale)
    if w ~= self.w or h ~= self.h then
      self.w, self.h = w, h
      return true
    else
      return false
    end
  end
  Window = _class_0
end
local Mouse
do
  local _class_0
  local osdScale, scaledPosition
  local _base_0 = { }
  _base_0.__index = _base_0
  _class_0 = setmetatable({
    __init = function() end,
    __base = _base_0,
    __name = "Mouse"
  }, {
    __index = _base_0,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  local self = _class_0
  osdScale = settings['display-scale-factor']
  self.__class.x, self.__class.y = -1, -1
  self.__class.inWindow, self.__class.dead = false, true
  self.__class.clickX, self.__class.clickY = -1, -1
  self.__class.clickPending = false
  scaledPosition = function()
    local x, y = mp.get_mouse_pos()
    return math.floor(x / osdScale), math.floor(y / osdScale)
  end
  self.update = function(self)
    local oldX, oldY = self.x, self.y
    self.x, self.y = scaledPosition()
    if self.dead and (oldX ~= self.x or oldY ~= self.y) then
      self.dead = false
    end
    if not self.dead and self.clickPending then
      self.clickPending = false
      return true
    end
    return false
  end
  self.cacheClick = function(self)
    if not self.dead then
      self.clickX, self.clickY = scaledPosition()
      self.clickPending = true
    else
      self.dead = false
    end
  end
  Mouse = _class_0
end
mp.add_key_binding("mouse_btn0", "left-click", function()
  return Mouse:cacheClick()
end)
mp.observe_property('fullscreen', 'bool', function()
  Mouse:update()
  Mouse.dead = true
end)
mp.add_forced_key_binding("mouse_leave", "mouse-leave", function()
  Mouse.inWindow = false
end)
mp.add_forced_key_binding("mouse_enter", "mouse-enter", function()
  Mouse.inWindow = true
end)
local Rect
do
  local _class_0
  local _base_0 = {
    cacheMaxBounds = function(self)
      self.xMax = self.x + self.w
      self.yMax = self.y + self.h
    end,
    setPosition = function(self, x, y)
      self.x = x or self.x
      self.y = y or self.y
      return self:cacheMaxBounds()
    end,
    setSize = function(self, w, h)
      self.w = w or self.w
      self.h = h or self.h
      return self:cacheMaxBounds()
    end,
    reset = function(self, x, y, w, h)
      self.x = x or self.x
      self.y = y or self.y
      self.w = w or self.w
      self.h = h or self.h
      return self:cacheMaxBounds()
    end,
    move = function(self, x, y)
      self.x = self.x + (x or self.x)
      self.y = self.y + (y or self.y)
      return self:cacheMaxBounds()
    end,
    stretch = function(self, w, h)
      self.w = self.w + (w or self.w)
      self.h = self.h + (h or self.h)
      return self:cacheMaxBounds()
    end,
    containsPoint = function(self, x, y)
      return (x >= self.x) and (x < self.xMax) and (y >= self.y) and (y < self.yMax)
    end
  }
  _base_0.__index = _base_0
  _class_0 = setmetatable({
    __init = function(self, x, y, w, h)
      if x == nil then
        x = -1
      end
      if y == nil then
        y = -1
      end
      if w == nil then
        w = -1
      end
      if h == nil then
        h = -1
      end
      self.x, self.y, self.w, self.h = x, y, w, h
      return self:cacheMaxBounds()
    end,
    __base = _base_0,
    __name = "Rect"
  }, {
    __index = _base_0,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  Rect = _class_0
end
local ActivityZone
do
  local _class_0
  local _parent_0 = Rect
  local _base_0 = {
    reconfigure = function(self)
      self.active = false
    end,
    addUIElement = function(self, element)
      self.elements:insert(element)
      return element:activate(self.active)
    end,
    removeUIElement = function(self, element)
      return self.elements:remove(element)
    end,
    clickHandler = function(self)
      if not (self:containsPoint(Mouse.clickX, Mouse.clickY)) then
        return 
      end
      for _, element in ipairs(self.elements) do
        if element.clickHandler and not element:clickHandler() then
          break
        end
      end
    end,
    activityCheck = function(self, displayRequested)
      if displayRequested == true then
        return true
      end
      if not (Mouse.inWindow) then
        return false
      end
      if Mouse.dead then
        return false
      end
      return self:containsPoint(Mouse.x, Mouse.y)
    end,
    update = function(self, displayRequested, clickPending)
      local nowActive = self:activityCheck(displayRequested)
      if self.active ~= nowActive then
        self.active = nowActive
        for id, element in ipairs(self.elements) do
          element:activate(nowActive)
        end
      end
      if clickPending then
        self:clickHandler()
      end
      return nowActive
    end
  }
  _base_0.__index = _base_0
  setmetatable(_base_0, _parent_0.__base)
  _class_0 = setmetatable({
    __init = function(self, resize, activityCheck)
      self.resize, self.activityCheck = resize, activityCheck
      _class_0.__parent.__init(self)
      self.active = false
      self.elements = Stack()
    end,
    __base = _base_0,
    __name = "ActivityZone",
    __parent = _parent_0
  }, {
    __index = function(cls, name)
      local val = rawget(_base_0, name)
      if val == nil then
        local parent = rawget(cls, "__parent")
        if parent then
          return parent[name]
        end
      else
        return val
      end
    end,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  if _parent_0.__inherited then
    _parent_0.__inherited(_parent_0, _class_0)
  end
  ActivityZone = _class_0
end
local AnimationQueue
do
  local _class_0
  local animationList, deletionQueue
  local _base_0 = { }
  _base_0.__index = _base_0
  _class_0 = setmetatable({
    __init = function() end,
    __base = _base_0,
    __name = "AnimationQueue"
  }, {
    __index = _base_0,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  local self = _class_0
  animationList = Stack('active')
  deletionQueue = { }
  self.addAnimation = function(animation)
    if not (animation.active) then
      return animationList:insert(animation)
    end
  end
  self.removeAnimation = function(animation)
    if animation.active then
      return animationList:remove(animation)
    end
  end
  self.destroyAnimationStack = function()
    return animationList:clear()
  end
  self.animate = function()
    if #animationList == 0 then
      return 
    end
    local currentTime = mp.get_time()
    for _, animation in ipairs(animationList) do
      if animation:update(currentTime) then
        table.insert(deletionQueue, animation)
      end
    end
    if #deletionQueue > 0 then
      return animationList:removeSortedList(deletionQueue)
    end
  end
  self.active = function()
    return #animationList > 0
  end
  AnimationQueue = _class_0
end
local EventLoop
do
  local _class_0
  local _base_0 = {
    reconfigure = function(self)
      settings:_reload()
      AnimationQueue.destroyAnimationStack()
      for _, zone in ipairs(self.activityZones) do
        zone:reconfigure()
      end
      for _, element in ipairs(self.uiElements) do
        element:reconfigure()
      end
    end,
    addZone = function(self, zone)
      if zone == nil then
        return 
      end
      return self.activityZones:insert(zone)
    end,
    removeZone = function(self, zone)
      if zone == nil then
        return 
      end
      return self.activityZones:remove(zone)
    end,
    generateUIFromZones = function(self)
      local seenUIElements = { }
      self.script = { }
      self.uiElements:clear()
      AnimationQueue.destroyAnimationStack()
      for _, zone in ipairs(self.activityZones) do
        for _, uiElement in ipairs(zone.elements) do
          if not (seenUIElements[uiElement]) then
            self:addUIElement(uiElement)
            seenUIElements[uiElement] = true
          end
        end
      end
      return self.updateTimer:resume()
    end,
    addUIElement = function(self, uiElement)
      if uiElement == nil then
        error('nil UIElement added.')
      end
      self.uiElements:insert(uiElement)
      return table.insert(self.script, '')
    end,
    removeUIElement = function(self, uiElement)
      if uiElement == nil then
        error('nil UIElement removed.')
      end
      table.remove(self.script, uiElement[self.uiElements])
      self.uiElements:remove(uiElement)
      self.needsRedraw = true
    end,
    resize = function(self)
      for _, zone in ipairs(self.activityZones) do
        zone:resize()
      end
      for _, uiElement in ipairs(self.uiElements) do
        uiElement:resize()
      end
    end,
    redraw = function(self, forceRedraw)
      local clickPending = Mouse:update()
      if Window:update() then
        self:resize()
      end
      for index, zone in ipairs(self.activityZones) do
        zone:update(self.displayRequested, clickPending)
      end
      AnimationQueue.animate()
      for index, uiElement in ipairs(self.uiElements) do
        if uiElement:redraw() then
          self.script[index] = uiElement:stringify()
          self.needsRedraw = true
        end
      end
      if self.needsRedraw then
        mp.set_osd_ass(Window.w, Window.h, table.concat(self.script, '\n'))
        self.needsRedraw = false
      end
    end
  }
  _base_0.__index = _base_0
  _class_0 = setmetatable({
    __init = function(self)
      self.script = { }
      self.uiElements = Stack()
      self.activityZones = Stack()
      self.displayRequested = false
      self.needsRedraw = false
      self.updateTimer = mp.add_periodic_timer(settings['redraw-period'], (function()
        local _base_1 = self
        local _fn_0 = _base_1.redraw
        return function(...)
          return _fn_0(_base_1, ...)
        end
      end)())
      self.updateTimer:stop()
      mp.register_event('shutdown', function()
        return self.updateTimer:kill()
      end)
      local displayRequestTimer
      local displayDuration = settings['request-display-duration']
      mp.add_key_binding("tab", "request-display", function(event)
        if event.event == "repeat" then
          return 
        end
        if event.event == "down" or event.event == "press" then
          if displayRequestTimer then
            displayRequestTimer:kill()
          end
          self.displayRequested = true
        end
        if event.event == "up" or event.event == "press" then
          if displayDuration == 0 then
            self.displayRequested = false
          else
            displayRequestTimer = mp.add_timeout(displayDuration, function()
              self.displayRequested = false
            end)
          end
        end
      end, {
        complex = true
      })
      return mp.add_key_binding('ctrl+r', 'reconfigure', (function()
        local _base_1 = self
        local _fn_0 = _base_1.reconfigure
        return function(...)
          return _fn_0(_base_1, ...)
        end
      end)(), {
        repeatable = false
      })
    end,
    __base = _base_0,
    __name = "EventLoop"
  }, {
    __index = _base_0,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  EventLoop = _class_0
end
local Animation
do
  local _class_0
  local _base_0 = {
    update = function(self, now)
      if self.isReversed then
        self.linearProgress = math.max(0, math.min(1, self.linearProgress + (self.lastUpdate - now) * self.durationR))
        if self.linearProgress == 0 then
          self.isFinished = true
        end
      else
        self.linearProgress = math.max(0, math.min(1, self.linearProgress + (now - self.lastUpdate) * self.durationR))
        if self.linearProgress == 1 then
          self.isFinished = true
        end
      end
      self.lastUpdate = now
      local progress = math.pow(self.linearProgress, self.accel)
      self.value = (1 - progress) * self.initialValue + progress * self.endValue
      self.updateCb(self.value)
      if self.isFinished and self.finishedCb then
        self:finishedCb()
      end
      return self.isFinished
    end,
    interrupt = function(self, reverse)
      self.finishedCb = nil
      self.lastUpdate = mp.get_time()
      self.isReversed = reverse
      if not (self.active) then
        self.isFinished = false
        return AnimationQueue.addAnimation(self)
      end
    end
  }
  _base_0.__index = _base_0
  _class_0 = setmetatable({
    __init = function(self, initialValue, endValue, duration, updateCb, finishedCb, accel)
      if accel == nil then
        accel = 1
      end
      self.initialValue, self.endValue, self.duration, self.updateCb, self.finishedCb, self.accel = initialValue, endValue, duration, updateCb, finishedCb, accel
      self.value = self.initialValue
      self.linearProgress = 0
      self.lastUpdate = mp.get_time()
      self.durationR = 1 / self.duration
      self.isFinished = (self.duration <= 0)
      self.active = false
      self.isReversed = false
    end,
    __base = _base_0,
    __name = "Animation"
  }, {
    __index = _base_0,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  Animation = _class_0
end
local UIElement
do
  local _class_0
  local _base_0 = {
    stringify = function(self)
      self.needsUpdate = false
      if not self.active then
        return ''
      else
        return table.concat(self.line)
      end
    end,
    activate = function(self, activate)
      if activate == true then
        self.animation:interrupt(false)
        self.active = true
      else
        self.animation:interrupt(true)
        self.animation.finishedCb = function()
          self.active = false
        end
      end
    end,
    reconfigure = function(self)
      self.needsUpdate = true
      self.animationDuration = settings['animation-duration']
    end,
    resize = function(self)
      return error('UIElement updateSize called')
    end,
    redraw = function(self)
      return self.needsUpdate
    end
  }
  _base_0.__index = _base_0
  _class_0 = setmetatable({
    __init = function(self)
      self.needsUpdate = false
      self.active = false
      self.animationDuration = settings['animation-duration']
    end,
    __base = _base_0,
    __name = "UIElement"
  }, {
    __index = _base_0,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  UIElement = _class_0
end
local BarAccent
do
  local _class_0
  local barSize
  local _parent_0 = UIElement
  local _base_0 = {
    reconfigure = function(self)
      _class_0.__parent.__base.reconfigure(self)
      barSize = settings['bar-height-active']
    end,
    resize = function(self)
      self.yPos = Window.h - barSize
      self.needsUpdate = true
    end,
    redraw = function(self)
      if self.barSize ~= barSize then
        self.barSize = barSize
        return self:resize()
      end
    end
  }
  _base_0.__index = _base_0
  setmetatable(_base_0, _parent_0.__base)
  _class_0 = setmetatable({
    __init = function(self)
      _class_0.__parent.__init(self)
      self.yPos = Window.h - barSize
    end,
    __base = _base_0,
    __name = "BarAccent",
    __parent = _parent_0
  }, {
    __index = function(cls, name)
      local val = rawget(_base_0, name)
      if val == nil then
        local parent = rawget(cls, "__parent")
        if parent then
          return parent[name]
        end
      else
        return val
      end
    end,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  local self = _class_0
  barSize = settings['bar-height-active']
  self.changeBarSize = function(size)
    barSize = size
  end
  if _parent_0.__inherited then
    _parent_0.__inherited(_parent_0, _class_0)
  end
  BarAccent = _class_0
end
local BarBase
do
  local _class_0
  local hideInactive, lineBaseTemplate
  local _parent_0 = UIElement
  local _base_0 = {
    _updateBarVisibility = function(self)
      if hideInactive then
        self.animationMinHeight = 0
      else
        self.animationMinHeight = self.minHeight
      end
    end,
    reconfigure = function(self, prefix)
      if prefix == nil then
        prefix = 'bar-'
      end
      _class_0.__parent.__base.reconfigure(self)
      self.minHeight = settings[prefix .. 'height-inactive'] * 100
      self.maxHeight = settings[prefix .. 'height-active'] * 100
      hideInactive = settings['bar-hide-inactive']
      self:_updateBarVisibility()
      self.line[4] = self.minHeight
      self.line[8] = lineBaseTemplate:format(settings['default-style'], settings['bar-default-style'], '%s')
      self.animation = Animation(0, 1, self.animationDuration, (function()
        local _base_1 = self
        local _fn_0 = _base_1.animate
        return function(...)
          return _fn_0(_base_1, ...)
        end
      end)())
    end,
    stringify = function(self)
      self.needsUpdate = false
      if hideInactive and not self.active then
        return ""
      else
        return table.concat(self.line)
      end
    end,
    resize = function(self)
      self.line[2] = ([[%d,%d]]):format(0, Window.h)
      self.line[9] = ([[m 0 0 l %d 0 %d 1 0 1]]):format(Window.w, Window.w)
      self.needsUpdate = true
    end,
    animate = function(self, value)
      self.line[4] = ([[%g]]):format((self.maxHeight - self.animationMinHeight) * value + self.animationMinHeight)
      self.needsUpdate = true
    end,
    redraw = function(self)
      if self.hideInactive ~= hideInactive then
        self.hideInactive = hideInactive
        if not (self.active) then
          self:animate(0)
        end
      end
      return self.needsUpdate
    end
  }
  _base_0.__index = _base_0
  setmetatable(_base_0, _parent_0.__base)
  _class_0 = setmetatable({
    __init = function(self)
      self.minHeight = settings['bar-height-inactive'] * 100
      self.animationMinHeight = minHeight
      self.maxHeight = settings['bar-height-active'] * 100
      self.line = {
        [[{\pos(]],
        0,
        [[)\fscy]],
        minHeight,
        [[\fscx]],
        0.001,
        [[]],
        lineBaseTemplate,
        0
      }
      _class_0.__parent.__init(self)
      table.insert(self.__class.instantiatedBars, self)
      return self:reconfigure()
    end,
    __base = _base_0,
    __name = "BarBase",
    __parent = _parent_0
  }, {
    __index = function(cls, name)
      local val = rawget(_base_0, name)
      if val == nil then
        local parent = rawget(cls, "__parent")
        if parent then
          return parent[name]
        end
      else
        return val
      end
    end,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  local self = _class_0
  hideInactive = settings['bar-hide-inactive']
  self.instantiatedBars = { }
  self.toggleInactiveVisibility = function(self)
    hideInactive = not hideInactive
    local _list_0 = self.instantiatedBars
    for _index_0 = 1, #_list_0 do
      local bar = _list_0[_index_0]
      bar:_updateBarVisibility()
    end
  end
  lineBaseTemplate = [[\an1%s%s%s\p1}]]
  if _parent_0.__inherited then
    _parent_0.__inherited(_parent_0, _class_0)
  end
  BarBase = _class_0
end
local ProgressBar
do
  local _class_0
  local seekString
  local _parent_0 = BarBase
  local _base_0 = {
    reconfigure = function(self)
      _class_0.__parent.__base.reconfigure(self)
      seekString = ('absolute-percent+%s'):format(settings['seek-precision'])
      self.barShift = settings['progress-bar-width'] / 2.0
      self:resize()
      self.line[7] = [[]]
      self.line[8] = self.line[8]:format(settings['bar-foreground-style'])
    end,
    clickHandler = function(self)
      return mp.commandv("seek", Mouse.clickX * 100 / Window.w, seekString)
    end,
    resize = function(self)
      _class_0.__parent.__base.resize(self)
      if self.barShift > 0 then
        self.line[2] = ('%g,%g'):format(self.barShift, Window.h)
      end
    end,
    redraw = function(self)
      _class_0.__parent.__base.redraw(self)
      if self.hideInactive and not self.active then
        return self.needsUpdate
      end
      local position = mp.get_property_number('percent-pos', 0)
      if position ~= self.lastPosition or self.needsUpdate then
        self.line[6] = position
        if self.barShift > 0 then
          local followingEdge = Window.w * position * 1e-2 - self.barShift
          self.line[7] = ([[\clip(m %g 0 l %g 0 %g %g %g %g)]]):format(followingEdge, Window.w, Window.w, Window.h, followingEdge, Window.h)
        end
        self.lastPosition = position
        self.needsUpdate = true
      end
      return self.needsUpdate
    end
  }
  _base_0.__index = _base_0
  setmetatable(_base_0, _parent_0.__base)
  _class_0 = setmetatable({
    __init = function(self)
      _class_0.__parent.__init(self)
      self.lastPosition = 0
    end,
    __base = _base_0,
    __name = "ProgressBar",
    __parent = _parent_0
  }, {
    __index = function(cls, name)
      local val = rawget(_base_0, name)
      if val == nil then
        local parent = rawget(cls, "__parent")
        if parent then
          return parent[name]
        end
      else
        return val
      end
    end,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  local self = _class_0
  seekString = ('absolute-percent+%s'):format(settings['seek-precision'])
  if _parent_0.__inherited then
    _parent_0.__inherited(_parent_0, _class_0)
  end
  ProgressBar = _class_0
end
local ProgressBarCache
do
  local _class_0
  local timestamp
  local _parent_0 = BarBase
  local _base_0 = {
    reconfigure = function(self)
      _class_0.__parent.__base.reconfigure(self, 'bar-cache-')
      self.line[6] = 100
      self.line[8] = self.line[8]:format(settings['bar-cache-style']) .. 'm 0 0'
      self.line[10] = ([[{\p0%s\p1}]]):format(settings['bar-cache-background-style'])
      self.line[11] = [[]]
      self.fileDuration = mp.get_property_number('duration', nil)
    end,
    resize = function(self)
      _class_0.__parent.__base.resize(self)
      if self.fileDuration then
        self.coordinateRemap = Window.w / self.fileDuration
      end
      self.line[9] = [[]]
    end,
    redraw = function(self)
      _class_0.__parent.__base.redraw(self)
      if self.hideInactive and not self.active then
        return self.needsUpdate
      end
      if self.fileDuration and (self.fileDuration > 0) then
        local barDrawing = {
          past = { },
          future = { }
        }
        local ranges
        ranges = mp.get_property_native('demuxer-cache-state', { })['seekable-ranges']
        if ranges and (#ranges > 0) then
          local position = mp.get_property_number('percent-pos', 0)
          local cacheKeyAggregator = {
            Window.w,
            position
          }
          for _index_0 = 1, #ranges do
            local _des_0 = ranges[_index_0]
            local rangeStart, rangeEnd
            rangeStart, rangeEnd = _des_0.start, _des_0["end"]
            table.insert(cacheKeyAggregator, rangeStart)
            table.insert(cacheKeyAggregator, rangeEnd)
          end
          local cacheKey = table.concat(cacheKeyAggregator, '_')
          if cacheKey == self.cacheKey then
            return self.needsUpdate
          end
          local progressPosition = mp.get_property_number('percent-pos', 0) * Window.w * 0.01
          for _index_0 = 1, #ranges do
            local _des_0 = ranges[_index_0]
            local rangeStart, rangeEnd
            rangeStart, rangeEnd = _des_0.start, _des_0["end"]
            rangeStart = rangeStart * self.coordinateRemap
            rangeEnd = rangeEnd * self.coordinateRemap
            if rangeEnd < progressPosition then
              local rect = ('m %g 0 l %g 1 %g 1 %g 0'):format(rangeStart, rangeStart, rangeEnd, rangeEnd)
              table.insert(barDrawing.past, rect)
            elseif rangeStart > progressPosition then
              rangeStart = rangeStart - progressPosition
              rangeEnd = rangeEnd - progressPosition
              local rect = ('m %g 0 l %g 1 %g 1 %g 0'):format(rangeStart, rangeStart, rangeEnd, rangeEnd)
              table.insert(barDrawing.future, rect)
            else
              rangeEnd = rangeEnd - progressPosition
              local rectPast = ('m %g 0 l %g 1 %g 1 %g 0'):format(rangeStart, rangeStart, progressPosition, progressPosition)
              local rectFuture = ('m %g 0 l %g 1 %g 1 %g 0'):format(0, 0, rangeEnd, rangeEnd)
              table.insert(barDrawing.past, rectPast)
              table.insert(barDrawing.future, rectFuture)
            end
          end
          self.line[9] = table.concat(barDrawing.past, ' ') .. ('m %g 0'):format(progressPosition)
          self.line[11] = table.concat(barDrawing.future, ' ')
          self.cacheKey = cacheKey
          self.needsUpdate = true
        end
      end
      return self.needsUpdate
    end
  }
  _base_0.__index = _base_0
  setmetatable(_base_0, _parent_0.__base)
  _class_0 = setmetatable({
    __init = function(self)
      _class_0.__parent.__init(self)
      self.cacheKey = nil
      self.coordinateRemap = 0
      return mp.observe_property('duration', 'number', function(name, value)
        if value and (value > 0) then
          self.fileDuration = value
          self.coordinateRemap = Window.w / value
        end
      end)
    end,
    __base = _base_0,
    __name = "ProgressBarCache",
    __parent = _parent_0
  }, {
    __index = function(cls, name)
      local val = rawget(_base_0, name)
      if val == nil then
        local parent = rawget(cls, "__parent")
        if parent then
          return parent[name]
        end
      else
        return val
      end
    end,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  local self = _class_0
  timestamp = os.time()
  if _parent_0.__inherited then
    _parent_0.__inherited(_parent_0, _class_0)
  end
  ProgressBarCache = _class_0
end
local ProgressBarBackground
do
  local _class_0
  local _parent_0 = BarBase
  local _base_0 = {
    reconfigure = function(self)
      _class_0.__parent.__base.reconfigure(self)
      if settings['bar-background-adaptive'] then
        local _list_0 = self.__class.instantiatedBars
        for _index_0 = 1, #_list_0 do
          local bar = _list_0[_index_0]
          self.minHeight = math.max(self.minHeight, bar.minHeight)
          self.maxHeight = math.max(self.maxHeight, bar.maxHeight)
        end
        self:_updateBarVisibility()
      end
      self.line[6] = 100
      self.line[8] = self.line[8]:format(settings['bar-background-style'])
    end
  }
  _base_0.__index = _base_0
  setmetatable(_base_0, _parent_0.__base)
  _class_0 = setmetatable({
    __init = function(self, ...)
      return _class_0.__parent.__init(self, ...)
    end,
    __base = _base_0,
    __name = "ProgressBarBackground",
    __parent = _parent_0
  }, {
    __index = function(cls, name)
      local val = rawget(_base_0, name)
      if val == nil then
        local parent = rawget(cls, "__parent")
        if parent then
          return parent[name]
        end
      else
        return val
      end
    end,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  if _parent_0.__inherited then
    _parent_0.__inherited(_parent_0, _class_0)
  end
  ProgressBarBackground = _class_0
end
local ChapterMarker
do
  local _class_0
  local beforeStyle, afterStyle
  local _base_0 = {
    stringify = function(self)
      return table.concat(self.line)
    end,
    resize = function(self)
      self.line[2] = ('%d,%d'):format(math.floor(self.position * Window.w), Window.h)
    end,
    animate = function(self, width, height)
      self.line[4] = ('%g'):format(width)
      self.line[6] = ('%g'):format(height)
    end,
    redraw = function(self, position, update)
      if update == nil then
        update = false
      end
      if not self.passed and (position > self.position) then
        self.line[7] = afterStyle
        self.passed = true
        update = true
      elseif self.passed and (position < self.position) then
        self.line[7] = beforeStyle
        self.passed = false
        update = true
      end
      return update
    end
  }
  _base_0.__index = _base_0
  _class_0 = setmetatable({
    __init = function(self, position, minWidth, minHeight)
      self.position = position
      self.line = {
        [[{\an2\bord0\p1\pos(]],
        ([[%g,%g]]):format(self.position * Window.w, Window.h),
        [[)\fscx]],
        minWidth,
        [[\fscy]],
        minHeight,
        beforeStyle,
        '}m 0 0 l 1 0 1 1 0 1\n'
      }
      self.passed = false
    end,
    __base = _base_0,
    __name = "ChapterMarker"
  }, {
    __index = _base_0,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  local self = _class_0
  beforeStyle = settings['chapter-marker-before-style']
  afterStyle = settings['chapter-marker-after-style']
  self.reconfigure = function(self)
    beforeStyle = settings['chapter-marker-before-style']
    afterStyle = settings['chapter-marker-after-style']
  end
  ChapterMarker = _class_0
end
local Chapters
do
  local _class_0
  local minWidth, maxWidth, maxHeight, maxHeightFrac
  local _parent_0 = BarBase
  local _base_0 = {
    createMarkers = function(self)
      self.line = { }
      self.markers = { }
      local totalTime = mp.get_property_number('duration', 0.01)
      local chapters = mp.get_property_native('chapter-list', { })
      local markerHeight = self.active and maxHeight * maxHeightFrac or BarBase.instantiatedBars[1].animationMinHeight
      local markerWidth = self.active and maxWidth or minWidth
      for _index_0 = 1, #chapters do
        local chapter = chapters[_index_0]
        local marker = ChapterMarker(chapter.time / totalTime, markerWidth, markerHeight)
        table.insert(self.markers, marker)
        table.insert(self.line, marker:stringify())
      end
      self.needsUpdate = true
    end,
    reconfigure = function(self)
      UIElement.reconfigure(self)
      minWidth = settings['chapter-marker-width'] * 100
      maxWidth = settings['chapter-marker-width-active'] * 100
      maxHeight = settings['bar-height-active'] * 100
      maxHeightFrac = settings['chapter-marker-active-height-fraction']
      ChapterMarker:reconfigure()
      self:createMarkers()
      self.animation = Animation(0, 1, self.animationDuration, (function()
        local _base_1 = self
        local _fn_0 = _base_1.animate
        return function(...)
          return _fn_0(_base_1, ...)
        end
      end)())
    end,
    resize = function(self)
      for i, marker in ipairs(self.markers) do
        marker:resize()
        self.line[i] = marker:stringify()
      end
      self.needsUpdate = true
    end,
    animate = function(self, value)
      local width = (maxWidth - minWidth) * value + minWidth
      local height = (maxHeight * maxHeightFrac - BarBase.instantiatedBars[1].animationMinHeight) * value + BarBase.instantiatedBars[1].animationMinHeight
      for i, marker in ipairs(self.markers) do
        marker:animate(width, height)
        self.line[i] = marker:stringify()
      end
      self.needsUpdate = true
    end,
    redraw = function(self)
      _class_0.__parent.__base.redraw(self)
      local currentPosition = mp.get_property_number('percent-pos', 0) * 0.01
      local update = false
      for i, marker in ipairs(self.markers) do
        if marker:redraw(currentPosition) then
          self.line[i] = marker:stringify()
          update = true
        end
      end
      return self.needsUpdate or update
    end
  }
  _base_0.__index = _base_0
  setmetatable(_base_0, _parent_0.__base)
  _class_0 = setmetatable({
    __init = function(self)
      _class_0.__parent.__init(self)
      self.line = { }
      self.markers = { }
      self.animation = Animation(0, 1, self.animationDuration, (function()
        local _base_1 = self
        local _fn_0 = _base_1.animate
        return function(...)
          return _fn_0(_base_1, ...)
        end
      end)())
    end,
    __base = _base_0,
    __name = "Chapters",
    __parent = _parent_0
  }, {
    __index = function(cls, name)
      local val = rawget(_base_0, name)
      if val == nil then
        local parent = rawget(cls, "__parent")
        if parent then
          return parent[name]
        end
      else
        return val
      end
    end,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  local self = _class_0
  minWidth = settings['chapter-marker-width'] * 100
  maxWidth = settings['chapter-marker-width-active'] * 100
  maxHeight = settings['bar-height-active'] * 100
  maxHeightFrac = settings['chapter-marker-active-height-fraction']
  if _parent_0.__inherited then
    _parent_0.__inherited(_parent_0, _class_0)
  end
  Chapters = _class_0
end
local TimeElapsed
do
  local _class_0
  local bottomMargin
  local _parent_0 = BarAccent
  local _base_0 = {
    reconfigure = function(self)
      _class_0.__parent.__base.reconfigure(self)
      bottomMargin = settings['elapsed-bottom-margin']
      local offscreenPos = settings['elapsed-offscreen-pos']
      self.line[2] = ('%g,%g'):format(self.position, self.yPos - bottomMargin)
      self.line[3] = ([[)\an1%s%s}]]):format(settings['default-style'], settings['elapsed-style'])
      self.animation = Animation(offscreenPos, settings['elapsed-left-margin'], self.animationDuration, (function()
        local _base_1 = self
        local _fn_0 = _base_1.animate
        return function(...)
          return _fn_0(_base_1, ...)
        end
      end)(), nil, 0.5)
    end,
    resize = function(self)
      _class_0.__parent.__base.resize(self)
      self.line[2] = ('%g,%g'):format(self.position, self.yPos - bottomMargin)
    end,
    animate = function(self, value)
      self.position = value
      self.line[2] = ('%g,%g'):format(value, self.yPos - bottomMargin)
      self.needsUpdate = true
    end,
    redraw = function(self)
      if self.active then
        _class_0.__parent.__base.redraw(self)
        local timeElapsed = math.floor(mp.get_property_number('time-pos', 0))
        if timeElapsed ~= self.lastTime then
          local update = true
          self.line[4] = ('%d:%02d:%02d'):format(math.floor(timeElapsed / 3600), math.floor((timeElapsed / 60) % 60), math.floor(timeElapsed % 60))
          self.lastTime = timeElapsed
          self.needsUpdate = true
        end
      end
      return self.needsUpdate
    end
  }
  _base_0.__index = _base_0
  setmetatable(_base_0, _parent_0.__base)
  _class_0 = setmetatable({
    __init = function(self)
      _class_0.__parent.__init(self)
      local offscreenPos = settings['elapsed-offscreen-pos']
      self.line = {
        [[{\pos(]],
        ([[%g,0]]):format(offscreenPos),
        ([[)\an1%s%s}]]):format(settings['default-style'], settings['elapsed-style']),
        [[????]]
      }
      self.lastTime = -1
      self.position = offscreenPos
      self.animation = Animation(offscreenPos, settings['elapsed-left-margin'], self.animationDuration, (function()
        local _base_1 = self
        local _fn_0 = _base_1.animate
        return function(...)
          return _fn_0(_base_1, ...)
        end
      end)(), nil, 0.5)
    end,
    __base = _base_0,
    __name = "TimeElapsed",
    __parent = _parent_0
  }, {
    __index = function(cls, name)
      local val = rawget(_base_0, name)
      if val == nil then
        local parent = rawget(cls, "__parent")
        if parent then
          return parent[name]
        end
      else
        return val
      end
    end,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  local self = _class_0
  bottomMargin = settings['elapsed-bottom-margin']
  if _parent_0.__inherited then
    _parent_0.__inherited(_parent_0, _class_0)
  end
  TimeElapsed = _class_0
end
local TimeRemaining
do
  local _class_0
  local bottomMargin
  local _parent_0 = BarAccent
  local _base_0 = {
    reconfigure = function(self)
      _class_0.__parent.__base.reconfigure(self)
      bottomMargin = settings['remaining-bottom-margin']
      local offscreenPos = settings['remaining-offscreen-pos']
      self.line[2] = ('%g,%g'):format(self.position, self.yPos - bottomMargin)
      self.line[3] = ([[)\an3%s%s}]]):format(settings['default-style'], settings['remaining-style'])
      self.animation = Animation(offscreenPos, settings['remaining-right-margin'], self.animationDuration, (function()
        local _base_1 = self
        local _fn_0 = _base_1.animate
        return function(...)
          return _fn_0(_base_1, ...)
        end
      end)(), nil, 0.5)
    end,
    resize = function(self)
      _class_0.__parent.__base.resize(self)
      self.position = Window.w - self.animation.value
      self.line[2] = ('%g,%g'):format(self.position, self.yPos - bottomMargin)
    end,
    animate = function(self, value)
      self.position = Window.w - value
      self.line[2] = ('%g,%g'):format(self.position, self.yPos - bottomMargin)
      self.needsUpdate = true
    end,
    redraw = function(self)
      if self.active then
        _class_0.__parent.__base.redraw(self)
        local timeRemaining = math.floor(mp.get_property_number('playtime-remaining', 0))
        if timeRemaining ~= self.lastTime then
          local update = true
          self.line[4] = ('–%d:%02d:%02d'):format(math.floor(timeRemaining / 3600), math.floor((timeRemaining / 60) % 60), math.floor(timeRemaining % 60))
          self.lastTime = timeRemaining
          self.needsUpdate = true
        end
      end
      return self.needsUpdate
    end
  }
  _base_0.__index = _base_0
  setmetatable(_base_0, _parent_0.__base)
  _class_0 = setmetatable({
    __init = function(self)
      _class_0.__parent.__init(self)
      local offscreenPos = settings['remaining-offscreen-pos']
      self.line = {
        [[{\pos(]],
        ([[%g,0]]):format(offscreenPos),
        ([[)\an3%s%s}]]):format(settings['default-style'], settings['remaining-style']),
        [[????]]
      }
      self.lastTime = -1
      self.position = offscreenPos
      self.animation = Animation(offscreenPos, settings['remaining-right-margin'], self.animationDuration, (function()
        local _base_1 = self
        local _fn_0 = _base_1.animate
        return function(...)
          return _fn_0(_base_1, ...)
        end
      end)(), nil, 0.5)
    end,
    __base = _base_0,
    __name = "TimeRemaining",
    __parent = _parent_0
  }, {
    __index = function(cls, name)
      local val = rawget(_base_0, name)
      if val == nil then
        local parent = rawget(cls, "__parent")
        if parent then
          return parent[name]
        end
      else
        return val
      end
    end,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  local self = _class_0
  bottomMargin = settings['remaining-bottom-margin']
  if _parent_0.__inherited then
    _parent_0.__inherited(_parent_0, _class_0)
  end
  TimeRemaining = _class_0
end
local HoverTime
do
  local _class_0
  local rightMargin, leftMargin, bottomMargin, offScreenPos
  local _parent_0 = BarAccent
  local _base_0 = {
    reconfigure = function(self)
      _class_0.__parent.__base.reconfigure(self)
      rightMargin = settings['hover-time-right-margin']
      leftMargin = settings['hover-time-left-margin']
      bottomMargin = settings['hover-time-bottom-margin']
      offScreenPos = settings['hover-time-offscreen-pos']
      self.line[2] = ('%g,%g'):format(math.min(Window.w - rightMargin, math.max(leftMargin, Mouse.x)), self.position)
      self.line[1] = ([[{%s%s\pos(]]):format(settings['default-style'], settings['hover-time-style'])
      self.animation = Animation(offScreenPos, bottomMargin, self.animationDuration, (function()
        local _base_1 = self
        local _fn_0 = _base_1.animate
        return function(...)
          return _fn_0(_base_1, ...)
        end
      end)(), nil, 0.5)
    end,
    resize = function(self)
      _class_0.__parent.__base.resize(self)
      self.line[2] = ("%g,%g"):format(math.min(Window.w - rightMargin, math.max(leftMargin, Mouse.x)), self.yPos - self.animation.value)
    end,
    animate = function(self, value)
      self.position = self.yPos - value
      self.line[2] = ("%g,%g"):format(math.min(Window.w - rightMargin, math.max(leftMargin, Mouse.x)), self.position)
      self.needsUpdate = true
    end,
    redraw = function(self)
      if self.active then
        _class_0.__parent.__base.redraw(self)
        if Mouse.x ~= self.lastX then
          self.line[2] = ("%g,%g"):format(math.min(Window.w - rightMargin, math.max(leftMargin, Mouse.x)), self.position)
          self.lastX = Mouse.x
          local hoverTime = mp.get_property_number('duration', 0) * Mouse.x / Window.w
          if hoverTime ~= self.lastTime then
            self.line[4] = ([[%d:%02d:%02d]]):format(math.floor(hoverTime / 3600), math.floor((hoverTime / 60) % 60), math.floor(hoverTime % 60))
            self.lastTime = hoverTime
          end
          self.needsUpdate = true
        end
      end
      return self.needsUpdate
    end
  }
  _base_0.__index = _base_0
  setmetatable(_base_0, _parent_0.__base)
  _class_0 = setmetatable({
    __init = function(self)
      _class_0.__parent.__init(self)
      self.line = {
        ([[{%s%s\pos(]]):format(settings['default-style'], settings['hover-time-style']),
        [[-100,0]],
        [[)\an2}]],
        [[????]]
      }
      self.lastTime = 0
      self.lastX = -1
      self.position = offScreenPos
      self.animation = Animation(offScreenPos, bottomMargin, self.animationDuration, (function()
        local _base_1 = self
        local _fn_0 = _base_1.animate
        return function(...)
          return _fn_0(_base_1, ...)
        end
      end)(), nil, 0.5)
    end,
    __base = _base_0,
    __name = "HoverTime",
    __parent = _parent_0
  }, {
    __index = function(cls, name)
      local val = rawget(_base_0, name)
      if val == nil then
        local parent = rawget(cls, "__parent")
        if parent then
          return parent[name]
        end
      else
        return val
      end
    end,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  local self = _class_0
  rightMargin = settings['hover-time-right-margin']
  leftMargin = settings['hover-time-left-margin']
  bottomMargin = settings['hover-time-bottom-margin']
  offScreenPos = settings['hover-time-offscreen-pos']
  if _parent_0.__inherited then
    _parent_0.__inherited(_parent_0, _class_0)
  end
  HoverTime = _class_0
end
local PauseIndicator
do
  local _class_0
  local _base_0 = {
    stringify = function(self)
      return table.concat(self.line)
    end,
    resize = function(self)
      local w, h = 0.5 * Window.w, 0.5 * Window.h
      self.line[5] = ([[%g,%g]]):format(w, h)
      self.line[12] = ([[%g,%g]]):format(w, h)
    end,
    redraw = function()
      return true
    end,
    animate = function(self, value)
      local scale = value * 50 + 100
      local scaleStr = ([[{\fscx%g\fscy%g]]):format(scale, scale)
      local alphaStr = ('%02X'):format(value * value * 255)
      self.line[1] = scaleStr
      self.line[8] = scaleStr
      self.line[3] = alphaStr
      self.line[10] = alphaStr
    end,
    destroy = function(self, animation)
      return self.eventLoop:removeUIElement(self)
    end
  }
  _base_0.__index = _base_0
  _class_0 = setmetatable({
    __init = function(self, eventLoop, paused)
      self.eventLoop = eventLoop
      local w, h = 0.5 * Window.w, 0.5 * Window.h
      self.line = {
        [[{\fscx0\fscy0]],
        [[\alpha&H]],
        0,
        [[&\pos(]],
        ([[%g,%g]]):format(w, h),
        ([[)\an5\bord0%s\p1}]]):format(settings['pause-indicator-background-style']),
        0,
        [[{\fscx0\fscy0]],
        [[\alpha&H]],
        0,
        [[&\pos(]],
        ([[%g,%g]]):format(w, h),
        ([[)\an5\bord0%s\p1}]]):format(settings['pause-indicator-foreground-style']),
        0
      }
      if paused then
        self.line[7] = 'm 75 37.5 b 75 58.21 58.21 75 37.5 75 16.79 75 0 58.21 0 37.5 0 16.79 16.79 0 37.5 0 58.21 0 75 16.79 75 37.5 m 23 20 l 23 55 33 55 33 20 m 42 20 l 42 55 52 55 52 20\n'
        self.line[14] = 'm 0 0 m 75 75 m 23 20 l 23 55 33 55 33 20 m 42 20 l 42 55 52 55 52 20'
      else
        self.line[7] = 'm 75 37.5 b 75 58.21 58.21 75 37.5 75 16.79 75 0 58.21 0 37.5 0 16.79 16.79 0 37.5 0 58.21 0 75 16.79 75 37.5 m 25.8333 17.18 l 25.8333 57.6 60.8333 37.39\n'
        self.line[14] = 'm 0 0 m 75 75 m 25.8333 17.18 l 25.8333 57.6 60.8333 37.39'
      end
      AnimationQueue.addAnimation(Animation(0, 1, settings['animation-duration'], (function()
        local _base_1 = self
        local _fn_0 = _base_1.animate
        return function(...)
          return _fn_0(_base_1, ...)
        end
      end)(), (function()
        local _base_1 = self
        local _fn_0 = _base_1.destroy
        return function(...)
          return _fn_0(_base_1, ...)
        end
      end)()))
      return self.eventLoop:addUIElement(self)
    end,
    __base = _base_0,
    __name = "PauseIndicator"
  }, {
    __index = _base_0,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  PauseIndicator = _class_0
end
local Title
do
  local _class_0
  local _parent_0 = UIElement
  local _base_0 = {
    reconfigure = function(self)
      _class_0.__parent.__base.reconfigure(self)
      local offscreenPos = settings['title-offscreen-pos']
      self.line[2] = ('%g,%g'):format(settings['title-left-margin'], self.animation.value)
      self.line[3] = ([[)\an7%s%s}]]):format(settings['default-style'], settings['title-style'])
      self.animation = Animation(offscreenPos, settings['title-top-margin'], self.animationDuration, (function()
        local _base_1 = self
        local _fn_0 = _base_1.animate
        return function(...)
          return _fn_0(_base_1, ...)
        end
      end)(), nil, 0.5)
    end,
    resize = function(self) end,
    animate = function(self, value)
      self.line[2] = ('%g,%g'):format(settings['title-left-margin'], value)
      self.needsUpdate = true
    end,
    _forceUpdatePlaylistInfo = function(self)
      self.playlistInfo = {
        ['media-title'] = mp.get_property('media-title', '????'),
        ['playlist-pos-1'] = mp.get_property_number('playlist-pos-1', 1),
        ['playlist-count'] = mp.get_property_number('playlist-count', 1)
      }
    end,
    generateTitleString = function(self, quote)
      if quote == nil then
        quote = false
      end
      local title, position, total
      do
        local _obj_0 = self.playlistInfo
        title, position, total = _obj_0['media-title'], _obj_0['playlist-pos-1'], _obj_0['playlist-count']
      end
      local prefix = (total > 1) and ('%d/%d - '):format(position, total) or ''
      if quote then
        return prefix .. ('%q'):format(title)
      else
        return prefix .. title
      end
    end,
    updatePlaylistInfo = function(self, changedProp, newValue)
      if newValue then
        self.playlistInfo[changedProp] = newValue
        self.line[4] = self:generateTitleString()
        self.needsUpdate = true
      end
    end,
    print = function(self)
      if settings['title-print-to-cli'] then
        return log.warn("Playing: %s", self:generateTitleString(true))
      end
    end
  }
  _base_0.__index = _base_0
  setmetatable(_base_0, _parent_0.__base)
  _class_0 = setmetatable({
    __init = function(self)
      _class_0.__parent.__init(self)
      local offscreenPos = settings['title-offscreen-pos']
      self.line = {
        [[{\pos(]],
        ([[%g,%g]]):format(settings['title-left-margin'], offscreenPos),
        ([[)\an7%s%s}]]):format(settings['default-style'], settings['title-style']),
        [[????]]
      }
      self.position = offscreenPos
      self.animation = Animation(offscreenPos, settings['title-top-margin'], self.animationDuration, (function()
        local _base_1 = self
        local _fn_0 = _base_1.animate
        return function(...)
          return _fn_0(_base_1, ...)
        end
      end)(), nil, 0.5)
      self:_forceUpdatePlaylistInfo()
      local updatePlaylistInfo
      do
        local _base_1 = self
        local _fn_0 = _base_1.updatePlaylistInfo
        updatePlaylistInfo = function(...)
          return _fn_0(_base_1, ...)
        end
      end
      mp.observe_property('media-title', 'string', updatePlaylistInfo)
      mp.observe_property('playlist-pos-1', 'number', updatePlaylistInfo)
      return mp.observe_property('playlist-count', 'number', updatePlaylistInfo)
    end,
    __base = _base_0,
    __name = "Title",
    __parent = _parent_0
  }, {
    __index = function(cls, name)
      local val = rawget(_base_0, name)
      if val == nil then
        local parent = rawget(cls, "__parent")
        if parent then
          return parent[name]
        end
      else
        return val
      end
    end,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  if _parent_0.__inherited then
    _parent_0.__inherited(_parent_0, _class_0)
  end
  Title = _class_0
end
local SystemTime
do
  local _class_0
  local offscreenPosition, topMargin, timeFormat
  local _parent_0 = UIElement
  local _base_0 = {
    reconfigure = function(self)
      _class_0.__parent.__base.reconfigure(self)
      offscreenPosition = settings['system-time-offscreen-pos']
      topMargin = settings['system-time-top-margin']
      timeFormat = settings['system-time-format']
      self.line[2] = ('%g,%g'):format(self.position, topMargin)
      self.line[3] = ([[)\an9%s%s}]]):format(settings['default-style'], settings['system-time-style'])
      self.animation = Animation(offscreenPosition, settings['system-time-right-margin'], self.animationDuration, (function()
        local _base_1 = self
        local _fn_0 = _base_1.animate
        return function(...)
          return _fn_0(_base_1, ...)
        end
      end)(), nil, 0.5)
    end,
    resize = function(self)
      self.position = Window.w - self.animation.value
      self.line[2] = ('%g,%g'):format(self.position, topMargin)
    end,
    animate = function(self, value)
      self.position = Window.w - value
      self.line[2] = ('%g,%g'):format(self.position, topMargin)
      self.needsUpdate = true
    end,
    redraw = function(self)
      if self.active then
        local systemTime = os.time()
        if systemTime ~= self.lastTime then
          local update = true
          self.line[4] = os.date(timeFormat, systemTime)
          self.lastTime = systemTime
          self.needsUpdate = true
        end
      end
      return self.needsUpdate
    end
  }
  _base_0.__index = _base_0
  setmetatable(_base_0, _parent_0.__base)
  _class_0 = setmetatable({
    __init = function(self)
      _class_0.__parent.__init(self)
      self.line = {
        [[{\pos(]],
        [[-100,0]],
        ([[)\an9%s%s}]]):format(settings['default-style'], settings['system-time-style']),
        [[????]]
      }
      self.lastTime = -1
      self.position = offscreenPosition
      self.animation = Animation(offscreenPosition, settings['system-time-right-margin'], self.animationDuration, (function()
        local _base_1 = self
        local _fn_0 = _base_1.animate
        return function(...)
          return _fn_0(_base_1, ...)
        end
      end)(), nil, 0.5)
    end,
    __base = _base_0,
    __name = "SystemTime",
    __parent = _parent_0
  }, {
    __index = function(cls, name)
      local val = rawget(_base_0, name)
      if val == nil then
        local parent = rawget(cls, "__parent")
        if parent then
          return parent[name]
        end
      else
        return val
      end
    end,
    __call = function(cls, ...)
      local _self_0 = setmetatable({}, _base_0)
      cls.__init(_self_0, ...)
      return _self_0
    end
  })
  _base_0.__class = _class_0
  local self = _class_0
  offscreenPosition = settings['system-time-offscreen-pos']
  topMargin = settings['system-time-top-margin']
  timeFormat = settings['system-time-format']
  if _parent_0.__inherited then
    _parent_0.__inherited(_parent_0, _class_0)
  end
  SystemTime = _class_0
end
local eventLoop = EventLoop()
local activeHeight = settings['hover-zone-height']
local ignoreRequestDisplay
ignoreRequestDisplay = function(self)
  if not (Mouse.inWindow) then
    return false
  end
  if Mouse.dead then
    return false
  end
  return self:containsPoint(Mouse.x, Mouse.y)
end
local bottomZone = ActivityZone(function(self)
  return self:reset(0, Window.h - activeHeight, Window.w, activeHeight)
end)
local hoverTimeZone = ActivityZone(function(self)
  return self:reset(0, Window.h - activeHeight, Window.w, activeHeight)
end, ignoreRequestDisplay)
local topZone = ActivityZone(function(self)
  return self:reset(0, 0, Window.w, activeHeight)
end, ignoreRequestDisplay)
local chapters, progressBar, barCache, barBackground, elapsedTime, remainingTime, hoverTime
if settings['enable-bar'] then
  progressBar = ProgressBar()
  barCache = ProgressBarCache()
  barBackground = ProgressBarBackground()
  bottomZone:addUIElement(barBackground)
  if settings['bar-cache-position'] == 'overlay' then
    bottomZone:addUIElement(progressBar)
    bottomZone:addUIElement(barCache)
  else
    bottomZone:addUIElement(barCache)
    bottomZone:addUIElement(progressBar)
  end
  mp.add_key_binding("c", "toggle-inactive-bar", function()
    return BarBase:toggleInactiveVisibility()
  end)
end
if settings['enable-chapter-markers'] then
  chapters = Chapters()
  bottomZone:addUIElement(chapters)
end
if settings['enable-elapsed-time'] then
  elapsedTime = TimeElapsed()
  bottomZone:addUIElement(elapsedTime)
end
if settings['enable-remaining-time'] then
  remainingTime = TimeRemaining()
  bottomZone:addUIElement(remainingTime)
end
if settings['enable-hover-time'] then
  hoverTime = HoverTime()
  hoverTimeZone:addUIElement(hoverTime)
end
local title = nil
if settings['enable-title'] then
  title = Title()
  bottomZone:addUIElement(title)
  topZone:addUIElement(title)
end
if settings['enable-system-time'] then
  local systemTime = SystemTime()
  bottomZone:addUIElement(systemTime)
  topZone:addUIElement(systemTime)
end
eventLoop:addZone(hoverTimeZone)
eventLoop:addZone(bottomZone)
eventLoop:addZone(topZone)
local notFrameStepping = false
if settings['pause-indicator'] then
  local PauseIndicatorWrapper
  PauseIndicatorWrapper = function(event, paused)
    if notFrameStepping then
      return PauseIndicator(eventLoop, paused)
    elseif paused then
      notFrameStepping = true
    end
  end
  mp.add_key_binding('.', 'step-forward', function()
    notFrameStepping = false
    return mp.commandv('frame_step')
  end, {
    repeatable = true
  })
  mp.add_key_binding(',', 'step-backward', function()
    notFrameStepping = false
    return mp.commandv('frame_back_step')
  end, {
    repeatable = true
  })
  mp.observe_property('pause', 'bool', PauseIndicatorWrapper)
end
local streamMode = false
local initDraw
initDraw = function()
  if chapters then
    chapters:createMarkers()
  end
  if title then
    title:_forceUpdatePlaylistInfo()
    title:print()
  end
  notFrameStepping = true
  local duration = mp.get_property('duration')
  if not (streamMode or duration) then
    BarAccent.changeBarSize(0)
    if progressBar then
      bottomZone:removeUIElement(progressBar)
      bottomZone:removeUIElement(barCache)
      bottomZone:removeUIElement(barBackground)
    end
    if chapters then
      bottomZone:removeUIElement(chapters)
    end
    if hoverTime then
      hoverTimeZone:removeUIElement(hoverTime)
    end
    if remainingTime then
      bottomZone:removeUIElement(remainingTime)
    end
    streamMode = true
  elseif streamMode and duration then
    BarAccent.changeBarSize(settings['bar-height-active'])
    if progressBar then
      bottomZone:addUIElement(barBackground)
      bottomZone:addUIElement(barCache)
      bottomZone:addUIElement(progressBar)
    end
    if chapters then
      bottomZone:addUIElement(chapters)
    end
    if hoverTime then
      hoverTimeZone:addUIElement(hoverTime)
    end
    if remainingTime then
      bottomZone:addUIElement(remainingTime)
    end
    streamMode = false
  end
  mp.command('script-message-to osc disable-osc')
  eventLoop:generateUIFromZones()
  eventLoop:resize()
  return eventLoop:redraw()
end
return mp.register_event('file-loaded', initDraw)

```

## `config/mpv/scripts/progressbar.lua`
```lua
local function bezier3(p1,p2,p3,mu)
   local mum1,mum12,mu2
   local p = {}
   mu2 = mu * mu
   mum1 = 1 - mu
   mum12 = mum1 * mum1
   p.x = p1.x * mum12 + 2 * p2.x * mum1 * mu + p3.x * mu2
   p.y = p1.y * mum12 + 2 * p2.y * mum1 * mu + p3.y * mu2
   return p
end

Progressbar = Core.class(Sprite)

function Progressbar:init(config)
	-- Settings
	self.conf = {
		width = 200,
		height = 20,
		minValue = 0,
		maxValue = 100,
		value = 100, 
		radius = 5,
		textFont = nil,
		textColor = 0xffffff,
		showValue = true,
		textBefore = "",
		textAfter = "",
		animIncrement = 1,
		animInterval = 10,
		easing = nil
	}
	
	if config then
		--copying configuration
		for key,value in pairs(config) do
			self.conf[key]= value
		end
	end
	
	self.stack = {}
	
	--store initial value
	self.value = self.conf.value
	
	--some properties
	self.bgFill = {Shape.SOLID, 0x0000ff}
	self.bgLine = {3, 0xffff00, 0.8}
	self.bg = Shape.new()
	self:drawBackground()
	self:addChild(self.bg)
	
	self.barFill = {Shape.SOLID, 0xff0000}
	self.barLine = {3, 0xffff00, 0.8}
	self.bar = Shape.new()
	self:drawBar()
	self:addChild(self.bar)
	
	--display value
	if self.conf.showValue then
		self.text = TextField.new(self.conf.textFont, self.conf.textBefore..self.value..self.conf.textAfter)
		self:positionText()
		self.text:setTextColor(self.conf.textColor)
		self:addChild(self.text)
	end
	
	self.onChange = Event.new("onValueChange")
end

function Progressbar:positionText()
	local x, y, w, h = self.text:getBounds(self)
	if not self.text.xOffset or not self.text.yOffset then
		self.text.xOffset = x 
		self.text.yOffset = y + 1
	end
	self.text:setPosition(math.floor((self:getWidth() - w)/2) - self.text.xOffset, math.floor((self:getHeight() - h)/2) - self.text.yOffset)
end

function Progressbar:drawBackground()
	self.bg:clear()
	if self.bgFill then
		Shape.setFillStyle(self.bg, unpack(self.bgFill))
	end
	if self.bgLine then
		Shape.setLineStyle(self.bg, unpack(self.bgLine))
	end
	self.bg:beginPath()
	if(self.conf.radius == 0)then
		self.bg:moveTo(0,0)
		self.bg:lineTo(self.conf.width,0)
		self.bg:lineTo(self.conf.width, self.conf.height)
		self.bg:lineTo(0, self.conf.height)
		self.bg:lineTo(0, 0)
	else
		self.bg:moveTo(0, self.conf.radius)
		self.bg:lineTo(0, self.conf.height - self.conf.radius)
		self:quadraticCurveTo(self.bg, 0, self.conf.height - self.conf.radius,
			0, self.conf.height, 
			self.conf.radius, self.conf.height)
		self.bg:lineTo(self.conf.width - self.conf.radius, self.conf.height)
		self:quadraticCurveTo(self.bg, self.conf.width - self.conf.radius, self.conf.height,
			self.conf.width, self.conf.height, 
			self.conf.width, self.conf.height - self.conf.radius)
		self.bg:lineTo(self.conf.width, self.conf.radius)
		self:quadraticCurveTo(self.bg, self.conf.width, self.conf.radius,
			self.conf.width, 0, 
			self.conf.width - self.conf.radius, 0)
		self.bg:lineTo(self.conf.radius, 0)
		self:quadraticCurveTo(self.bg, self.conf.radius, 0,
			0, 0, 
			0, self.conf.radius)
	end
	self.bg:endPath()
end

function Progressbar:drawBar()
	if self.value > 0 then
	local width = ((self.value-self.conf.minValue)/(self.conf.maxValue-self.conf.minValue))*self.conf.width
		self.bar:clear()
		if self.barFill then
			Shape.setFillStyle(self.bar, unpack(self.barFill))
		end
		if self.barLine then
			Shape.setLineStyle(self.bar, unpack(self.barLine))
		end
		self.bar:beginPath()
		if(self.conf.radius == 0)then
			self.bar:moveTo(0,0)
			self.bar:lineTo(width,0)
			self.bar:lineTo(width, self.conf.height)
			self.bar:lineTo(0, self.conf.height)
			self.bar:lineTo(0, 0)
		else
			self.bar:moveTo(0, self.conf.radius)
			self.bar:lineTo(0, self.conf.height - self.conf.radius)
			self:quadraticCurveTo(self.bar, 0, self.conf.height - self.conf.radius,
				0, self.conf.height, 
				self.conf.radius, self.conf.height)
			self.bar:lineTo(width - self.conf.radius, self.conf.height)
			self:quadraticCurveTo(self.bar, width - self.conf.radius, self.conf.height,
				width, self.conf.height, 
				width, self.conf.height - self.conf.radius)
			self.bar:lineTo(width, self.conf.radius)
			self:quadraticCurveTo(self.bar, width, self.conf.radius,
				width, 0, 
				width - self.conf.radius, 0)
			self.bar:lineTo(self.conf.radius, 0)
			self:quadraticCurveTo(self.bar, self.conf.radius, 0,
				0, 0, 
				0, self.conf.radius)
		end
		self.bar:endPath()
	else
		self.bar:clear()
	end
end

function Progressbar:quadraticCurveTo(shape, lastX, lastY, cpx, cpy, x, y, mu)
	local inc = mu or 0.1 -- need a better default
	for i = 0,1,inc do
	local p = bezier3(
		{ x=lastX, y=lastY },
		{ x=cpx, y=cpy },
		{ x=x, y=y },
		i)
	shape:lineTo(p.x,p.y)
	end
end

function Progressbar:set(param, value)
	if param == "bar" then
		self:setValue(math.floor(value))
	else
		Sprite.set(self, param, value)
	end
end

function Progressbar:get(param)
	if param == "bar" then
		return self.value
	else
		return Sprite.get(self, param)
	end
end

--External API methods

function Progressbar:setBgFillStyle(...)
	self.bgFill = arg
	self:drawBackground()
end

function Progressbar:setBgLineStyle(...)
	self.bgLine = arg
	self:drawBackground()
end

function Progressbar:setBarFillStyle(...)
	self.barFill = arg
	self:drawBar()
end

function Progressbar:setBarLineStyle(...)
	self.barLine = arg
	self:drawBar()
end

function Progressbar:setValue(value, relative)
	if relative then
		value = self.value + value
	end
	if value < self.conf.minValue then
		value = self.conf.minValue
	end
	if value > self.conf.maxValue then
		value = self.conf.maxValue
	end
	if self.value ~= value then
		self.value = value
		self.onChange.value = self.value
		self:dispatchEvent(self.onChange)
		self:drawBar()
		self.text:setText(self.conf.textBefore..self.value..self.conf.textAfter)
		--self:positionText()
	end
end

function Progressbar:getValue()
	return self.value
end

function Progressbar:setTextColor(color)
	self.text:setTextColor(color)
end

function Progressbar:getTextColor()
	self.text:getTextColor()
end

function Progressbar:setLetterSpacing(value)
	self.text:setLetterSpacing(value)
end

function Progressbar:getLetterSpacing()
	self.text:getLetterSpacing()
end

function Progressbar:animateValue(value, animTime)
	animTime = animTime or 1
	local properties = {}
	properties.delay = 0
	properties.ease = self.conf.easing
	properties.dispatchEvents = true
	if not self.tween then
		self.tween = GTween.new(self, animTime, {bar = value}, properties)
		self.tween:addEventListener("complete", function()
			self.tween = nil
			if(self.stack[1])then
				local value = self.stack[1]
				table.remove(self.stack, 1)
				self:animateValue(value)
			end
		end)
	else
		self.stack[#self.stack+1] = value
	end
end

function Progressbar:resetAnimation()
	if self.tween then
		self.tween:setPosition(0)
	end
end

```

## `config/niri/config.kdl`
```kdl
// This config is in the KDL format: https://kdl.dev
// "/-" comments out the following node.
// Check the wiki for a full description of the configuration:
// https://yalter.github.io/niri/Configuration:-Introduction

// Input device configuration.
// Find the full list of options on the wiki:
// https://yalter.github.io/niri/Configuration:-Input
input {
    mod-key "Super"
    mod-key-nested "Super"
    keyboard {
        repeat-delay 200
        repeat-rate 50
        xkb {
            layout "us,ru"
            options "grp:alt_shift_toggle"

            // If this section is empty, niri will fetch xkb settings
            // from org.freedesktop.locale1. You can control these using
            // localectl set-x11-keymap.
        }

        // Enable numlock on startup, omitting this setting disables it.
    }

    // Next sections include libinput settings.
    // Omitting settings disables them, or leaves them at their default values.
    // All commented-out settings here are examples, not defaults.
    touchpad {
        // off
        tap
        // dwt
        // dwtp
        // drag false
        // drag-lock
        natural-scroll
        // accel-speed 0.2
        // accel-profile "flat"
        // scroll-method "two-finger"
        // disabled-on-external-mouse
    }

    mouse {
        // off
        // natural-scroll
        // accel-speed 0.2
        // accel-profile "flat"
        // scroll-method "no-scroll"
    }

    trackpoint {
        // off
        // natural-scroll
        accel-speed 0.2
        accel-profile "flat"
        scroll-method "on-button-down"
        // scroll-button 273
        // scroll-button-lock
        // middle-emulation
    }

    // Uncomment this to make the mouse warp to the center of newly focused windows.
    // warp-mouse-to-focus

    // Focus windows and outputs automatically when moving the mouse into them.
    // Setting max-scroll-amount="0%" makes it work only on windows already fully on screen.
    // focus-follows-mouse max-scroll-amount="0%"
}

// You can configure outputs by their name, which you can find
// by running `niri msg outputs` while inside a niri instance.
// The built-in laptop monitor is usually called "eDP-1".
// Find more information on the wiki:
// https://yalter.github.io/niri/Configuration:-Outputs
// Remember to uncomment the node by removing "/-"!
/-output "eDP-1" {
    // Uncomment this line to disable this output.
    // off

    // Resolution and, optionally, refresh rate of the output.
    // The format is "<width>x<height>" or "<width>x<height>@<refresh rate>".
    // If the refresh rate is omitted, niri will pick the highest refresh rate
    // for the resolution.
    // If the mode is omitted altogether or is invalid, niri will pick one automatically.
    // Run `niri msg outputs` while inside a niri instance to list all outputs and their modes.
    mode "1920x1080@120.030"

    // You can use integer or fractional scale, for example use 1.5 for 150% scale.
    scale 1

    // Transform allows to rotate the output counter-clockwise, valid values are:
    // normal, 90, 180, 270, flipped, flipped-90, flipped-180 and flipped-270.
    transform "normal"

    // Position of the output in the global coordinate space.
    // This affects directional monitor actions like "focus-monitor-left", and cursor movement.
    // The cursor can only move between directly adjacent outputs.
    // Output scale and rotation has to be taken into account for positioning:
    // outputs are sized in logical, or scaled, pixels.
    // For example, a 3840×2160 output with scale 2.0 will have a logical size of 1920×1080,
    // so to put another output directly adjacent to it on the right, set its x to 1920.
    // If the position is unset or results in an overlap, the output is instead placed
    // automatically.
    position x=1280 y=0
}

// Settings that influence how windows are positioned and sized.
// Find more information on the wiki:
// https://yalter.github.io/niri/Configuration:-Layout
layout {
    // Set gaps around windows in logical pixels.
    gaps 0

    // When to center a column when changing focus, options are:
    // - "never", default behavior, focusing an off-screen column will keep at the left
    //   or right edge of the screen.
    // - "always", the focused column will always be centered.
    // - "on-overflow", focusing a column will center it if it doesn't fit
    //   together with the previously focused column.
    center-focused-column "never"

    // You can customize the widths that "switch-preset-column-width" (Mod+R) toggles between.
    preset-column-widths {
        // Proportion sets the width as a fraction of the output width, taking gaps into account.
        // For example, you can perfectly fit four windows sized "proportion 0.25" on an output.
        // The default preset widths are 1/3, 1/2 and 2/3 of the output.
        proportion 0.33333
        proportion 0.5
        proportion 0.66667

        // Fixed sets the width in logical pixels exactly.
        // fixed 1920
    }

    // You can also customize the heights that "switch-preset-window-height" (Mod+Shift+R) toggles between.
    // preset-window-heights { }

    // You can change the default width of the new windows.
    default-column-width { proportion 0.5; }
    // If you leave the brackets empty, the windows themselves will decide their initial width.
    // default-column-width {}

    // By default focus ring and border are rendered as a solid background rectangle
    // behind windows. That is, they will show up through semitransparent windows.
    // This is because windows using client-side decorations can have an arbitrary shape.
    //
    // If you don't like that, you should uncomment `prefer-no-csd` below.
    // Niri will draw focus ring and border *around* windows that agree to omit their
    // client-side decorations.
    //
    // Alternatively, you can override it with a window rule called
    // `draw-border-with-background`.

    // You can change how the focus ring looks.
    focus-ring {
        // Uncomment this line to disable the focus ring.
        off

        // How many logical pixels the ring extends out from the windows.
        width 4

        // Colors can be set in a variety of ways:
        // - CSS named colors: "red"
        // - RGB hex: "#rgb", "#rgba", "#rrggbb", "#rrggbbaa"
        // - CSS-like notation: "rgb(255, 127, 0)", rgba(), hsl() and a few others.

        // Color of the ring on the active monitor.
        active-color "#7fc8ff"

        // Color of the ring on inactive monitors.
        //
        // The focus ring only draws around the active window, so the only place
        // where you can see its inactive-color is on other monitors.
        inactive-color "#505050"

        // You can also use gradients. They take precedence over solid colors.
        // Gradients are rendered the same as CSS linear-gradient(angle, from, to).
        // The angle is the same as in linear-gradient, and is optional,
        // defaulting to 180 (top-to-bottom gradient).
        // You can use any CSS linear-gradient tool on the web to set these up.
        // Changing the color space is also supported, check the wiki for more info.
        //
        // active-gradient from="#80c8ff" to="#c7ff7f" angle=45

        // You can also color the gradient relative to the entire view
        // of the workspace, rather than relative to just the window itself.
        // To do that, set relative-to="workspace-view".
        //
        // inactive-gradient from="#505050" to="#808080" angle=45 relative-to="workspace-view"
    }

    // You can also add a border. It's similar to the focus ring, but always visible.
    border {
        // The settings are the same as for the focus ring.
        // If you enable the border, you probably want to disable the focus ring.
        off

        width 4
        active-color "#ffc87f"
        inactive-color "#505050"

        // Color of the border around windows that request your attention.
        urgent-color "#9b0000"

        // Gradients can use a few different interpolation color spaces.
        // For example, this is a pastel rainbow gradient via in="oklch longer hue".
        //
        // active-gradient from="#e5989b" to="#ffb4a2" angle=45 relative-to="workspace-view" in="oklch longer hue"

        // inactive-gradient from="#505050" to="#808080" angle=45 relative-to="workspace-view"
    }

    // You can enable drop shadows for windows.
    shadow {
        // Uncomment the next line to enable shadows.
        // on

        // By default, the shadow draws only around its window, and not behind it.
        // Uncomment this setting to make the shadow draw behind its window.
        //
        // Note that niri has no way of knowing about the CSD window corner
        // radius. It has to assume that windows have square corners, leading to
        // shadow artifacts inside the CSD rounded corners. This setting fixes
        // those artifacts.
        //
        // However, instead you may want to set prefer-no-csd and/or
        // geometry-corner-radius. Then, niri will know the corner radius and
        // draw the shadow correctly, without having to draw it behind the
        // window. These will also remove client-side shadows if the window
        // draws any.
        //
        // draw-behind-window true

        // You can change how shadows look. The values below are in logical
        // pixels and match the CSS box-shadow properties.

        // Softness controls the shadow blur radius.
        softness 30

        // Spread expands the shadow.
        spread 5

        // Offset moves the shadow relative to the window.
        offset x=0 y=5

        // You can also change the shadow color and opacity.
        color "#0007"
    }

    // Struts shrink the area occupied by windows, similarly to layer-shell panels.
    // You can think of them as a kind of outer gaps. They are set in logical pixels.
    // Left and right struts will cause the next window to the side to always be visible.
    // Top and bottom struts will simply add outer gaps in addition to the area occupied by
    // layer-shell panels and regular gaps.
    struts {
        // left 64
        // right 64
        // top 64
        // bottom 64
    }
}

// Add lines like this to spawn processes at startup.
// Note that running niri as a session supports xdg-desktop-autostart,
// which may be more convenient to use.
// See the binds section below for more spawn examples.

// This line starts waybar, a commonly used bar for Wayland compositors.
spawn-at-startup "waybar"

// To run a shell command (with variables, pipes, etc.), use spawn-sh-at-startup:
// spawn-sh-at-startup "qs -c ~/source/qs/MyAwesomeShell"

hotkey-overlay {
    // Uncomment this line to disable the "Important Hotkeys" pop-up at startup.
    // skip-at-startup
}

// Uncomment this line to ask the clients to omit their client-side decorations if possible.
// If the client will specifically ask for CSD, the request will be honored.
// Additionally, clients will be informed that they are tiled, removing some client-side rounded corners.
// This option will also fix border/focus ring drawing behind some semitransparent windows.
// After enabling or disabling this, you need to restart the apps for this to take effect.
// prefer-no-csd

// You can change the path where screenshots are saved.
// A ~ at the front will be expanded to the home directory.
// The path is formatted with strftime(3) to give you the screenshot date and time.
screenshot-path "~/Pictures/Screenshots/Screenshot from %Y-%m-%d %H-%M-%S.png"

// You can also set this to null to disable saving screenshots to disk.
// screenshot-path null

// Animation settings.
// The wiki explains how to configure individual animations:
// https://yalter.github.io/niri/Configuration:-Animations
animations {
    // Uncomment to turn off all animations.
    // off

    // Slow down all animations by this factor. Values below 1 speed them up instead.
    // slowdown 3.0
}

// Window rules let you adjust behavior for individual windows.
// Find more information on the wiki:
// https://yalter.github.io/niri/Configuration:-Window-Rules

// Work around WezTerm's initial configure bug
// by setting an empty default-column-width.
window-rule {
    // This regular expression is intentionally made as specific as possible,
    // since this is the default config, and we want no false positives.
    // You can get away with just app-id="wezterm" if you want.
    match app-id=r#"^org\.wezfurlong\.wezterm$"#
    default-column-width {}
}

// Open the Firefox picture-in-picture player as floating by default.
window-rule {
    // This app-id regular expression will work for both:
    // - host Firefox (app-id is "firefox")
    // - Flatpak Firefox (app-id is "org.mozilla.firefox")
    match app-id=r#"firefox$"# title="^Picture-in-Picture$"
    open-floating true
}

// Example: block out two password managers from screen capture.
// (This example rule is commented out with a "/-" in front.)
/-window-rule {
    match app-id=r#"^org\.keepassxc\.KeePassXC$"#
    match app-id=r#"^org\.gnome\.World\.Secrets$"#

    block-out-from "screen-capture"

    // Use this instead if you want them visible on third-party screenshot tools.
    // block-out-from "screencast"
}

// Example: enable rounded corners for all windows.
// (This example rule is commented out with a "/-" in front.)
/-window-rule {
    geometry-corner-radius 12
    clip-to-geometry true
}

binds {
    // Keys consist of modifiers separated by + signs, followed by an XKB key name
    // in the end. To find an XKB name for a particular key, you may use a program
    // like wev.
    //
    // "Mod" is a special modifier equal to Super when running on a TTY, and to Alt
    // when running as a winit window.
    //
    // Most actions that you can bind here can also be invoked programmatically with
    // `niri msg action do-something`.

    // Mod-Shift-/, which is usually the same as Mod-?,
    // shows a list of important hotkeys.
    Mod+Shift+Slash { show-hotkey-overlay; }

    // Suggested binds for running programs: terminal, app launcher, screen locker.
    // Mod+Return hotkey-overlay-title="Open a Terminal: alacritty" { spawn "alacritty"; }
    Mod+Return hotkey-overlay-title="Open a Terminal: foot" { spawn "foot"; }
    Mod+D hotkey-overlay-title="Run an Application: fuzzel" { spawn "fuzzel"; }
    Super+Alt+L hotkey-overlay-title="Lock the Screen: swaylock" { spawn "swaylock"; }

    // Use spawn-sh to run a shell command. Do this if you need pipes, multiple commands, etc.
    // Note: the entire command goes as a single argument. It's passed verbatim to `sh -c`.
    // For example, this is a standard bind to toggle the screen reader (orca).
    Super+Alt+S allow-when-locked=true hotkey-overlay-title=null { spawn-sh "pkill orca || exec orca"; }

    // Example volume keys mappings for PipeWire & WirePlumber.
    // The allow-when-locked=true property makes them work even when the session is locked.
    // Using spawn-sh allows to pass multiple arguments together with the command.
    // "-l 1.0" limits the volume to 100%.
    XF86AudioRaiseVolume allow-when-locked=true { spawn-sh "wpctl set-volume @DEFAULT_AUDIO_SINK@ 0.1+ -l 1.0"; }
    XF86AudioLowerVolume allow-when-locked=true { spawn-sh "wpctl set-volume @DEFAULT_AUDIO_SINK@ 0.1-"; }
    XF86AudioMute        allow-when-locked=true { spawn-sh "wpctl set-mute @DEFAULT_AUDIO_SINK@ toggle"; }
    XF86AudioMicMute     allow-when-locked=true { spawn-sh "wpctl set-mute @DEFAULT_AUDIO_SOURCE@ toggle"; }

    // Example media keys mapping using playerctl.
    // This will work with any MPRIS-enabled media player.
    XF86AudioPlay        allow-when-locked=true { spawn-sh "playerctl play-pause"; }
    XF86AudioStop        allow-when-locked=true { spawn-sh "playerctl stop"; }
    XF86AudioPrev        allow-when-locked=true { spawn-sh "playerctl previous"; }
    XF86AudioNext        allow-when-locked=true { spawn-sh "playerctl next"; }

    // Example brightness key mappings for brightnessctl.
    // You can use regular spawn with multiple arguments too (to avoid going through "sh"),
    // but you need to manually put each argument in separate "" quotes.
    XF86MonBrightnessUp allow-when-locked=true { spawn "brightnessctl" "--class=backlight" "set" "+10%"; }
    XF86MonBrightnessDown allow-when-locked=true { spawn "brightnessctl" "--class=backlight" "set" "10%-"; }

    // Open/close the Overview: a zoomed-out view of workspaces and windows.
    // You can also move the mouse into the top-left hot corner,
    // or do a four-finger swipe up on a touchpad.
    Mod+O repeat=false { toggle-overview; }

    Mod+Q repeat=false { close-window; }

    Mod+Left  { focus-column-left; }
    Mod+Down  { focus-window-down; }
    Mod+Up    { focus-window-up; }
    Mod+Right { focus-column-right; }
    Mod+H     { focus-column-left; }
    Mod+J     { focus-window-down; }
    Mod+K     { focus-window-up; }
    Mod+L     { focus-column-right; }

    Mod+Ctrl+Left  { move-column-left; }
    Mod+Ctrl+Down  { move-window-down; }
    Mod+Ctrl+Up    { move-window-up; }
    Mod+Ctrl+Right { move-column-right; }
    Mod+Ctrl+H     { move-column-left; }
    Mod+Ctrl+J     { move-window-down; }
    Mod+Ctrl+K     { move-window-up; }
    Mod+Ctrl+L     { move-column-right; }

    // Alternative commands that move across workspaces when reaching
    // the first or last window in a column.
    // Mod+J     { focus-window-or-workspace-down; }
    // Mod+K     { focus-window-or-workspace-up; }
    // Mod+Ctrl+J     { move-window-down-or-to-workspace-down; }
    // Mod+Ctrl+K     { move-window-up-or-to-workspace-up; }

    Mod+Home { focus-column-first; }
    Mod+End  { focus-column-last; }
    Mod+Ctrl+Home { move-column-to-first; }
    Mod+Ctrl+End  { move-column-to-last; }

    Mod+Shift+Left  { focus-monitor-left; }
    Mod+Shift+Down  { focus-monitor-down; }
    Mod+Shift+Up    { focus-monitor-up; }
    Mod+Shift+Right { focus-monitor-right; }
    Mod+Shift+H     { focus-monitor-left; }
    Mod+Shift+J     { focus-monitor-down; }
    Mod+Shift+K     { focus-monitor-up; }
    Mod+Shift+L     { focus-monitor-right; }

    Mod+Shift+Ctrl+Left  { move-column-to-monitor-left; }
    Mod+Shift+Ctrl+Down  { move-column-to-monitor-down; }
    Mod+Shift+Ctrl+Up    { move-column-to-monitor-up; }
    Mod+Shift+Ctrl+Right { move-column-to-monitor-right; }
    Mod+Shift+Ctrl+H     { move-column-to-monitor-left; }
    Mod+Shift+Ctrl+J     { move-column-to-monitor-down; }
    Mod+Shift+Ctrl+K     { move-column-to-monitor-up; }
    Mod+Shift+Ctrl+L     { move-column-to-monitor-right; }

    // Alternatively, there are commands to move just a single window:
    // Mod+Shift+Ctrl+Left  { move-window-to-monitor-left; }
    // ...

    // And you can also move a whole workspace to another monitor:
    // Mod+Shift+Ctrl+Left  { move-workspace-to-monitor-left; }
    // ...

    Mod+Page_Down      { focus-workspace-down; }
    Mod+Page_Up        { focus-workspace-up; }
    Mod+U              { focus-workspace-down; }
    Mod+I              { focus-workspace-up; }
    Mod+Ctrl+Page_Down { move-column-to-workspace-down; }
    Mod+Ctrl+Page_Up   { move-column-to-workspace-up; }
    Mod+Ctrl+U         { move-column-to-workspace-down; }
    Mod+Ctrl+I         { move-column-to-workspace-up; }

    // Alternatively, there are commands to move just a single window:
    // Mod+Ctrl+Page_Down { move-window-to-workspace-down; }
    // ...

    Mod+Shift+Page_Down { move-workspace-down; }
    Mod+Shift+Page_Up   { move-workspace-up; }
    Mod+Shift+U         { move-workspace-down; }
    Mod+Shift+I         { move-workspace-up; }

    // You can bind mouse wheel scroll ticks using the following syntax.
    // These binds will change direction based on the natural-scroll setting.
    //
    // To avoid scrolling through workspaces really fast, you can use
    // the cooldown-ms property. The bind will be rate-limited to this value.
    // You can set a cooldown on any bind, but it's most useful for the wheel.
    Mod+WheelScrollDown      cooldown-ms=150 { focus-workspace-down; }
    Mod+WheelScrollUp        cooldown-ms=150 { focus-workspace-up; }
    Mod+Ctrl+WheelScrollDown cooldown-ms=150 { move-column-to-workspace-down; }
    Mod+Ctrl+WheelScrollUp   cooldown-ms=150 { move-column-to-workspace-up; }

    Mod+WheelScrollRight      { focus-column-right; }
    Mod+WheelScrollLeft       { focus-column-left; }
    Mod+Ctrl+WheelScrollRight { move-column-right; }
    Mod+Ctrl+WheelScrollLeft  { move-column-left; }

    // Usually scrolling up and down with Shift in applications results in
    // horizontal scrolling; these binds replicate that.
    Mod+Shift+WheelScrollDown      { focus-column-right; }
    Mod+Shift+WheelScrollUp        { focus-column-left; }
    Mod+Ctrl+Shift+WheelScrollDown { move-column-right; }
    Mod+Ctrl+Shift+WheelScrollUp   { move-column-left; }

    // Similarly, you can bind touchpad scroll "ticks".
    // Touchpad scrolling is continuous, so for these binds it is split into
    // discrete intervals.
    // These binds are also affected by touchpad's natural-scroll, so these
    // example binds are "inverted", since we have natural-scroll enabled for
    // touchpads by default.
    // Mod+TouchpadScrollDown { spawn-sh "wpctl set-volume @DEFAULT_AUDIO_SINK@ 0.02+"; }
    // Mod+TouchpadScrollUp   { spawn-sh "wpctl set-volume @DEFAULT_AUDIO_SINK@ 0.02-"; }

    // You can refer to workspaces by index. However, keep in mind that
    // niri is a dynamic workspace system, so these commands are kind of
    // "best effort". Trying to refer to a workspace index bigger than
    // the current workspace count will instead refer to the bottommost
    // (empty) workspace.
    //
    // For example, with 2 workspaces + 1 empty, indices 3, 4, 5 and so on
    // will all refer to the 3rd workspace.
    Mod+1 { focus-workspace 1; }
    Mod+2 { focus-workspace 2; }
    Mod+3 { focus-workspace 3; }
    Mod+4 { focus-workspace 4; }
    Mod+5 { focus-workspace 5; }
    Mod+6 { focus-workspace 6; }
    Mod+7 { focus-workspace 7; }
    Mod+8 { focus-workspace 8; }
    Mod+9 { focus-workspace 9; }
    Mod+Ctrl+1 { move-column-to-workspace 1; }
    Mod+Ctrl+2 { move-column-to-workspace 2; }
    Mod+Ctrl+3 { move-column-to-workspace 3; }
    Mod+Ctrl+4 { move-column-to-workspace 4; }
    Mod+Ctrl+5 { move-column-to-workspace 5; }
    Mod+Ctrl+6 { move-column-to-workspace 6; }
    Mod+Ctrl+7 { move-column-to-workspace 7; }
    Mod+Ctrl+8 { move-column-to-workspace 8; }
    Mod+Ctrl+9 { move-column-to-workspace 9; }

    // Alternatively, there are commands to move just a single window:
    // Mod+Ctrl+1 { move-window-to-workspace 1; }

    // Switches focus between the current and the previous workspace.
    // Mod+Tab { focus-workspace-previous; }

    // The following binds move the focused window in and out of a column.
    // If the window is alone, they will consume it into the nearby column to the side.
    // If the window is already in a column, they will expel it out.
    Mod+BracketLeft  { consume-or-expel-window-left; }
    Mod+BracketRight { consume-or-expel-window-right; }

    // Consume one window from the right to the bottom of the focused column.
    Mod+Comma  { consume-window-into-column; }
    // Expel the bottom window from the focused column to the right.
    Mod+Period { expel-window-from-column; }

    Mod+R { switch-preset-column-width; }
    // Cycling through the presets in reverse order is also possible.
    // Mod+R { switch-preset-column-width-back; }
    Mod+Shift+R { switch-preset-window-height; }
    Mod+Ctrl+R { reset-window-height; }
    Mod+F { maximize-column; }
    Mod+Shift+F { fullscreen-window; }

    // Expand the focused column to space not taken up by other fully visible columns.
    // Makes the column "fill the rest of the space".
    Mod+Ctrl+F { expand-column-to-available-width; }

    Mod+C { center-column; }

    // Center all fully visible columns on screen.
    Mod+Ctrl+C { center-visible-columns; }

    // Finer width adjustments.
    // This command can also:
    // * set width in pixels: "1000"
    // * adjust width in pixels: "-5" or "+5"
    // * set width as a percentage of screen width: "25%"
    // * adjust width as a percentage of screen width: "-10%" or "+10%"
    // Pixel sizes use logical, or scaled, pixels. I.e. on an output with scale 2.0,
    // set-column-width "100" will make the column occupy 200 physical screen pixels.
    Mod+Minus { set-column-width "-10%"; }
    Mod+Equal { set-column-width "+10%"; }

    // Finer height adjustments when in column with other windows.
    Mod+Shift+Minus { set-window-height "-10%"; }
    Mod+Shift+Equal { set-window-height "+10%"; }

    // Move the focused window between the floating and the tiling layout.
    Mod+V       { toggle-window-floating; }
    Mod+Shift+V { switch-focus-between-floating-and-tiling; }

    // Toggle tabbed column display mode.
    // Windows in this column will appear as vertical tabs,
    // rather than stacked on top of each other.
    Mod+W { toggle-column-tabbed-display; }

    // Actions to switch layouts.
    // Note: if you uncomment these, make sure you do NOT have
    // a matching layout switch hotkey configured in xkb options above.
    // Having both at once on the same hotkey will break the switching,
    // since it will switch twice upon pressing the hotkey (once by xkb, once by niri).
    // Mod+Space       { switch-layout "next"; }
    // Mod+Shift+Space { switch-layout "prev"; }

    Print { screenshot; }
    Ctrl+Print { screenshot-screen; }
    Alt+Print { screenshot-window; }

    // Applications such as remote-desktop clients and software KVM switches may
    // request that niri stops processing the keyboard shortcuts defined here
    // so they may, for example, forward the key presses as-is to a remote machine.
    // It's a good idea to bind an escape hatch to toggle the inhibitor,
    // so a buggy application can't hold your session hostage.
    //
    // The allow-inhibiting=false property can be applied to other binds as well,
    // which ensures niri always processes them, even when an inhibitor is active.
    Mod+Escape allow-inhibiting=false { toggle-keyboard-shortcuts-inhibit; }

    // The quit action will show a confirmation dialog to avoid accidental exits.
    Mod+Shift+E { quit; }
    Ctrl+Alt+Delete { quit; }

    // Powers off the monitors. To turn them back on, do any input like
    // moving the mouse or pressing any other key.
    Mod+Shift+P { power-off-monitors; }
}

cursor {
    xcursor-theme "Bibata-Modern-Classic"
    xcursor-size 24
    hide-when-typing
}

prefer-no-csd

```

## `config/sway/config`
```text
#exec mpvpaper ALL /home/user/vid/1.mp4 -o "--no-loop" && swaymsg "output * bg /home/user/tp.jpg fill"
#exec mpvpaper -s -d 5 ALL /home/user/vid/1.mp4 && swaymsg "output * bg /home/user/tp.jpg fill"

#ffmpeg -f lavfi -i color=c=black:s=1920x1080:d=3 -loop 1 -t 3 -i tp.jpg -filter_complex "[1:v]scale=1920:1080:force_original_aspect_ratio=increase,crop=1920:1080,boxblur=40:5[blurred]; \
#[1:v]scale=1920:1080:force_original_aspect_ratio=increase,crop=1920:1080[clear]; \
#[0:v][blurred]blend=all_expr='A*(1-T/3)+B*(T/3)'[temp]; \
#[temp][clear]blend=all_expr='A*(1-T/3)+B*(T/3)'[out]" -map "[out]" -c:v libx264 -pix_fmt yuv420p -r 30 transition_simultaneous.mp4
#https://share.google/aimode/nG3MjsD9J4solf2ZR

#exec mpvpaper ALL /home/user/vid/'NASA Releases 25 Jaw-Dropping Space Images of 2025 [MRfU9RR95A4].mp4' -o "--no-loop --loop-playlist=no --loop-file=no" 
#&& swaymsg "output * bg  /home/user/tp.jpg fill"

#exec swaymsg seat seat0 cursor set 960 540
#exec_always /home/user/.local/bin/kb_layout_led.sh
#exec foot --app-id="btop_full" -e sudo -E btop

# Прокидывает переменные в системную шину (исправляет задержки запуска)
#exec dbus-update-activation-environment --systemd WAYLAND_DISPLAY XDG_CURRENT_DESKTOP=sway
exec dbus-update-activation-environment --systemd WAYLAND_DISPLAY XDG_CURRENT_DESKTOP=sway QT_QPA_PLATFORM=wayland
# Гарантирует, что QT приложения используют Wayland
set $gnome-schema org.gnome.desktop.interface

exec copyq
#exec env QT_QPA_PLATFORM=xcb copyq

exec clipse -listen
exec flameshot
exec swaync
#exec_always autotiling-rs
#exec_always "pkill -x autotiling-rs; autotiling-rs"
exec_always "pkill waybar; waybar"
#exec swaybg --image tp.jpg

#exec ironbar

#seat seat0 hide_cursor 2000
seat seat0 xcursor_theme Bibata-Modern-Classic 22

focus_follows_mouse no

# output eDP-1 scale 1.30
input "type:keyboard" {
    repeat_rate 50
    repeat_delay 200
    xkb_layout "us,ru"
    xkb_options "grp:alt_shift_toggle"
}

# command to get id: swaymsg -t get_inputs
input "1267:47:Elan_TrackPoint" {
#input "2:1:PS/2_Generic_Mouse" {
    pointer_accel 0.22    # Скорость: от -1.0 (медленно) до 1.0 (быстро)
    accel_profile flat   # Рекомендуется 'flat' для предсказуемого движения или 'adaptive'
}

# Default config for sway
#
# Copy this to ~/.config/sway/config and edit it to your liking.
#
# Read `man 5 sway` for a complete reference.

### Variables
#
# Logo key. Use Mod1 for Alt.
set $mod Mod4
# Home row direction keys, like vim
set $left h
set $down j
set $up k
set $right l
# Your preferred terminal emulator
set $term kitty
#set $term alacritty
# Your preferred application launcher
#set $menu wmenu-run
set $menu rofi -show run

for_window [app_id="flameshot"] border pixel 0, floating enable, fullscreen disable, move absolute position 0 0


mode "passthrough" {
    bindsym $mod+Escape mode "default"
}
bindsym $mod+p mode "passthrough"

bindsym --to-code $mod+n exec swaync-client -t -sw


bindsym --to-code $mod+q exec copyq toggle

#bindsym --release Print exec XDG_CURRENT_DESKTOP=sway flameshot gui; pkill flameshot
bindsym Print exec XDG_CURRENT_DESKTOP=sway flameshot gui

# 1. Привязка клавиш: запуск foot с уникальным app_id
#bindsym $mod+Shift+d exec foot -e clipse
# Запуск foot с определенным app-id для идентификации
bindsym --to-code $mod+Shift+d exec kitty --app-id="floating_clip" -e clipse
#bindsym $mod+Shift+d exec noctalia msg panel-toggle clipboard

# Правило для автоматического перевода этого окна в плавающий режим
for_window [app_id="floating_clip"] floating enable, border pixel 10, resize set 920 640, move position center

# 2. Правило для плавающего окна по app_id
#for_window [app_id="clipse_term"] floating enable, resize set 800 600, move position center

bindsym --to-code $mod+y exec kitty -e yazi
for_window [app_id="com.github.hluk.copyq"] floating enable, border pixel 0, resize set 100 ppt 100 ppt, move position 0 0, inhibit_idle open



#bindsym $mod+Shift+y exec google-chrome --user-data-dir="$HOME/.chrome-yt-profile" --app=https://youtube.com
bindsym --to-code $mod+o mode "open youtube app mode: [n]ormal / [i]ncognito ?"
mode "open youtube app mode: [n]ormal / [i]ncognito ?" {
    # Запуск в инкогнито (i)
    bindsym --to-code i exec google-chrome --incognito --app=https://youtube.com, mode "default"
    
    # Обычный запуск с профилем (n)
    bindsym --to-code n exec google-chrome --user-data-dir="$HOME/.chrome-yt-profile" --app=https://youtube.com, mode "default"

    bindsym Return mode "default"
    bindsym Escape mode "default"
}




for_window [class="(?i)feh"] floating enable, move position center
for_window [title="(?i)PangoCairo"] floating enable, move position center
bindsym --to-code $mod+c exec sh -c '\
    if wl-paste --list-types | grep -q "image/"; then \
        wl-paste | feh -; \
    else \
        wl-paste | pango-view --background=white --foreground=black --output=- /dev/stdin | feh -; \
    fi'


bindsym --to-code $mod+t exec kitty --app-id="btop_full" -e sudo -E btop
for_window [app_id="btop_full"] fullscreen enable

bindsym --to-code $mod+Shift+b border toggle

for_window [window_role="pop-up"] floating enable
for_window [window_role="task_dialog"] floating enable
for_window [window_type="dialog"] floating enable
for_window [app_id="(?i)pinentry"] floating enable

# Цветовая палитра (Tokyo Night / Deep Blue)
set $bg      #1a1b26
set $active  #7aa2f7
set $inactive #414868
set $urgent  #ff3333
set $text    #cfc9c2

# Настройка границ окон (Border Math)
# class                 border    backgr    text    indicator child_border
client.focused          $active   $active   $bg     $urgent   $active
client.focused_inactive $inactive $inactive $text   $inactive $inactive
client.unfocused        $bg       $bg       $text   $bg       $bg
client.urgent           $urgent   $urgent   $bg     $urgent   $urgent

# Убираем стандартный заголовок Sway (оставляем только тонкую рамку)
default_border pixel 2
default_floating_border pixel 2
hide_edge_borders smart

bindsym --to-code $mod+x sticky toggle

#bindsym $mod+z bar mode toggle
bindsym --to-code $mod+z exec pkill -USR1 waybar

### Output configuration
#
# Default wallpaper (more resolutions are available in /run/current-system/sw/share/backgrounds/sway/)
#output * bg /run/current-system/sw/share/backgrounds/sway/Sway_Wallpaper_Blue_1920x1080.png fill
#
# Example configuration:
#
#   output HDMI-A-1 resolution 1920x1080 position 1920,0
#
# You can get the names of your outputs by running: swaymsg -t get_outputs

### Idle configuration
#
# Example configuration:
#
# exec swayidle -w \
#          timeout 300 'swaylock -f -c 000000' \
#          timeout 600 'swaymsg "output * power off"' resume 'swaymsg "output * power on"' \
#          before-sleep 'swaylock -f -c 000000'
#
# This will lock your screen after 300 seconds of inactivity, then turn off
# your displays after another 300 seconds, and turn your screens back on when
# resumed. It will also lock your screen before your computer goes to sleep.

### Input configuration
#
# Example configuration:
#
#   input type:touchpad {
#       dwt enabled
#       tap enabled
#       natural_scroll enabled
#       middle_emulation enabled
#   }
#
#   input type:keyboard {
#       xkb_layout "eu"
#   }
#
# You can also configure each device individually.
# Read `man 5 sway-input` for more information about this section.

### Key bindings
#
# Basics:
#
    # Start a terminal
    bindsym $mod+Return exec $term
    bindsym $mod+Shift+Return exec foot

    # Kill focused window
    bindsym --to-code $mod+Shift+q kill

    # Start your launcher
    bindsym --to-code $mod+d exec $menu

    # Drag floating windows by holding down $mod and left mouse button.
    # Resize them with right mouse button + $mod.
    # Despite the name, also works for non-floating windows.
    # Change normal to inverse to use left mouse button for resizing and right
    # mouse button for dragging.
    floating_modifier $mod normal

    # Reload the configuration file
    bindsym --to-code $mod+Shift+c reload

    # Exit sway (logs you out of your Wayland session)
    bindsym --to-code $mod+Shift+e exec swaynag -t warning -m 'You pressed the exit shortcut. Do you really want to exit sway? This will end your Wayland session.' -B 'Yes, exit sway' 'swaymsg exit'
#
# Moving around:
#
    # Move your focus around
    bindsym --to-code $mod+$left focus left
    bindsym --to-code $mod+$down focus down
    bindsym --to-code $mod+$up focus up
    bindsym --to-code $mod+$right focus right
    # Or use $mod+[up|down|left|right]
    bindsym --to-code $mod+Left focus left
    bindsym --to-code $mod+Down focus down
    bindsym --to-code $mod+Up focus up
    bindsym --to-code $mod+Right focus right

    # Move the focused window with the same, but add Shift
    bindsym --to-code $mod+Shift+$left move left
    bindsym --to-code $mod+Shift+$down move down
    bindsym --to-code $mod+Shift+$up move up
    bindsym --to-code $mod+Shift+$right move right
    # Ditto, with arrow keys
    bindsym --to-code $mod+Shift+Left move left
    bindsym --to-code $mod+Shift+Down move down
    bindsym --to-code $mod+Shift+Up move up
    bindsym --to-code $mod+Shift+Right move right
#
# Workspaces:
#
    # Switch to workspace
    bindsym $mod+1 workspace number 1
    bindsym $mod+2 workspace number 2
    bindsym $mod+3 workspace number 3
    bindsym $mod+4 workspace number 4
    bindsym $mod+5 workspace number 5
    bindsym $mod+6 workspace number 6
    bindsym $mod+7 workspace number 7
    bindsym $mod+8 workspace number 8
    bindsym $mod+9 workspace number 9
    bindsym $mod+0 workspace number 10
    # Move focused container to workspace
    bindsym --to-code $mod+Shift+1 move container to workspace number 1
    bindsym --to-code $mod+Shift+2 move container to workspace number 2
    bindsym --to-code $mod+Shift+3 move container to workspace number 3
    bindsym --to-code $mod+Shift+4 move container to workspace number 4
    bindsym --to-code $mod+Shift+5 move container to workspace number 5
    bindsym --to-code $mod+Shift+6 move container to workspace number 6
    bindsym --to-code $mod+Shift+7 move container to workspace number 7
    bindsym --to-code $mod+Shift+8 move container to workspace number 8
    bindsym --to-code $mod+Shift+9 move container to workspace number 9
    bindsym --to-code $mod+Shift+0 move container to workspace number 10
    # Note: workspaces can have any name you want, not just numbers.
    # We just use 1-10 as the default.
#
# Layout stuff:
#
    # You can "split" the current object of your focus with
    # $mod+b or $mod+v, for horizontal and vertical splits
    # respectively.

    #bindsym --to-code $mod+apostrophe splitt
    #bindsym --to-code $mod+Escape splitt
    bindsym --to-code $mod+v splitt

    # Switch the current container between different layout styles
    bindsym --to-code $mod+s layout stacking
    bindsym --to-code $mod+w layout tabbed
    bindsym --to-code $mod+e layout toggle split

    # Make the current focus fullscreen
    bindsym --to-code $mod+f fullscreen

    # Toggle the current focus between tiling and floating mode
    # bindsym --to-code $mod+Shift+f floating toggle
    #bindsym --to-code $mod+Shift+f floating toggle; [tiling con_id=__focused__] border none; [floating con_id=__focused__] border pixel 2, resize set 1000 600, move position center
    bindsym --to-code $mod+Shift+f floating toggle; [tiling con_id=__focused__] border pixel 2; [floating con_id=__focused__] border pixel 2, resize set 1000 600, move position center

    # Swap focus between the tiling area and the floating area
    bindsym --to-code $mod+b focus mode_toggle

    # Move focus to the parent container
    bindsym --to-code $mod+a focus parent
    bindsym --to-code $mod+Shift+a focus child

#
# Scratchpad:
#
    # Sway has a "scratchpad", which is a bag of holding for windows.
    # You can send windows there and get them back later.

    # Move the currently focused window to the scratchpad
    bindsym $mod+Shift+minus move scratchpad

    # Show the next scratchpad window or hide the focused scratchpad window.
    # If there are multiple scratchpad windows, this command cycles through them.
    bindsym $mod+minus scratchpad show
#
# Resizing containers:
#
mode "resize" {
    # left will shrink the containers width
    # right will grow the containers width
    # up will shrink the containers height
    # down will grow the containers height
    bindsym --to-code $left resize shrink width 10px
    bindsym --to-code $down resize grow height 10px
    bindsym --to-code $up resize shrink height 10px
    bindsym --to-code $right resize grow width 10px

    # Ditto, with arrow keys
    bindsym Left resize shrink width 10px
    bindsym Down resize grow height 10px
    bindsym Up resize shrink height 10px
    bindsym Right resize grow width 10px

    # Return to default mode
    bindsym Return mode "default"
    bindsym Escape mode "default"
}
bindsym --to-code $mod+r mode "resize"
#
# Utilities:
#

# Special keys to adjust volume via PulseAudio

    # Special keys to adjust volume via PulseAudio
#    bindsym --locked XF86AudioMicMute exec pactl set-source-mute \@DEFAULT_SOURCE@ toggle
#
#    bindsym --locked XF86AudioMute exec pactl set-sink-mute \@DEFAULT_SINK@ toggle
#    bindsym --locked XF86AudioLowerVolume exec pactl set-sink-volume \@DEFAULT_SINK@ -5%
#    bindsym --locked XF86AudioRaiseVolume exec pactl set-sink-volume \@DEFAULT_SINK@ +5%
#    # Special keys to adjust brightness via brightnessctl
#    bindsym --locked XF86MonBrightnessDown exec brightnessctl set 5%-
#    bindsym --locked XF86MonBrightnessUp exec brightnessctl set 5%+
#    bindsym --locked XF86Display exec swaymsg output eDP-1 toggle

    # Управление звуком (PulseAudio / PipeWire)
#bindsym --locked --to-code XF86AudioMute exec pactl set-sink-mute @DEFAULT_SINK@ toggle
#bindsym --locked --to-code XF86AudioLowerVolume exec pactl set-sink-volume @DEFAULT_SINK@ -5%
#bindsym --locked --to-code XF86AudioRaiseVolume exec pactl set-sink-volume @DEFAULT_SINK@ +5%
#
## Переключение микрофона + управление светодиодом
#bindsym --locked --to-code XF86AudioMicMute exec pactl set-source-mute @DEFAULT_SOURCE@ toggle
#
## Управление яркостью экрана (напрямую через brightnessctl)
#bindsym --locked --to-code XF86MonBrightnessDown exec brightnessctl set 5%-
#bindsym --locked --to-code XF86MonBrightnessUp exec brightnessctl set 5%+
#
## Энергосберегающий toggle монитора (Вариант 1, который мы обсуждали)
#bindsym --locked --to-code XF86Display exec swaymsg output eDP-1 toggle

# Управление звуком (PulseAudio / PipeWire)
bindsym --locked --to-code XF86AudioMute exec pactl set-sink-mute @DEFAULT_SINK@ toggle
bindsym --locked --to-code XF86AudioLowerVolume exec pactl set-sink-volume @DEFAULT_SINK@ -5%
bindsym --locked --to-code XF86AudioRaiseVolume exec pactl set-sink-volume @DEFAULT_SINK@ +5%

# Переключение микрофона + управление светодиодом
bindsym --locked --to-code XF86AudioMicMute exec pactl set-source-mute @DEFAULT_SOURCE@ toggle

# Управление яркостью экрана (напрямую через brightnessctl)
bindsym --locked --to-code XF86MonBrightnessDown exec brightnessctl set 5%-
bindsym --locked --to-code XF86MonBrightnessUp exec brightnessctl set 5%+

# Энергосберегающий toggle монитора
bindsym --locked --to-code XF86Display exec swaymsg output eDP-1 toggle


    # Special key to take a screenshot with grim
#    bindsym Print exec grim

#
# Status Bar:
#
# Read `man 5 sway-bar` for more information about this section.
#bar {
#    position top
#    height 21
#
#    mode hide
#    hidden_state hide
#    modifier Mod1 
## Замените на Mod1, если используете Alt
#
#    # When the status_command prints a new line to stdout, swaybar updates.
#    # The default just shows the current date and time.
#    status_command while date +'%X (%d/%m)'; do sleep 1; done
#
#    colors {
#        statusline #ffffff
#        background #323232
##        inactive_workspace #32323200 #32323200 #5c5c5c
#        inactive_workspace  #333333    #222222   #888888
#    }
#}

#
#include /etc/sway/config.d/*

```

## `config/sway/outputs`
```text
# Generated by nwg-displays on 2026-03-03 at 06:58:51. Do not edit manually.

output "eDP-1" {
    mode  1920x1080@60.033Hz
    pos 0 0
    transform normal
    scale 1.0
    scale_filter nearest
    adaptive_sync off
    dpms on
}

```

## `config/sway/workspaces`
```text

```

## `config/waybar/config`
```text
{
    "layer": "top",
    "position": "top",
    "height": 20,
    "spacing": 2,

    "modules-left": [
        "sway/workspaces",
        "sway/mode",
    ],
    "modules-center": [
        "sway/window",
        "niri/window"
    ],
    "modules-right": [
        "network",
        "cpu",
        "memory",
        "battery",
        "tray",
        "clock"
    ],

    "niri/window": {
        "max-length": 200,
        "separate-outputs": true
},

    "sway/window": {
        "max-length": 200,
        "separate-outputs": true
    },

    "sway/mode": {
        "format": "{}",
        "tooltip": false
    },

    "clock": {
        "format": "{:%H:%M:%S}",
        "interval": 1,
        "tooltip-format": "<big>{:%Y %B}</big>\n<tt><small>{calendar}</small></tt>"
    },

    "cpu": {
        "interval": 2,
        "format": "<span size='14pt'></span> {usage}%",
        "tooltip": false
    },

    "memory": {
        "format": " {}%"
    },

    "battery": {
        "states": {
            "warning": 65,
            "critical": 15
        },
        "format": "{icon} {capacity}%",
        "format-charging": " {capacity}%",
        "format-plugged": " {capacity}%",
        "format-icons": ["", "", "", "", ""]
    },

    "network": {
        "format-wifi": "",
        "tooltip-format-wifi": "{essid}",
        "format-ethernet": "",
        "format-disconnected": "⚠"
    },
    "tray": {
        "icon-size": 20, // Увеличьте это число (например, до 21 или 24)
        "spacing": 10    // Расстояние между иконками
    }
}

```

## `config/waybar/style.css`
```css
* {
    font-family: "Intel One Mono Light";
    font-size: 16px;
    border: none;
    border-radius: 0px;
    margin: 0px 0px 0px 0px;
    padding: 0px 0px 0px 0px;
}

window#waybar {
    background-color: #1a1b26;
    color: #cfc9c2;
    border-bottom: 0px solid #333648;
}

#clock, #cpu, #memory, #battery, #network, #mode, #window, #workspaces, #tray {
    padding: 0px 0px;
    margin: 0px 2px;
}

/* Заголовок окна по центру */
#window {
    font-weight: bold;
    color: #7aa2f7;
}

#cpu {
}

#memory {
}

#battery {
}

#network {
    font-size: 20px;
    padding: 0px 0px;
    margin: 0px 0px;
}

/* Время в самом конце правой части */
#clock {
    font-family: "Terminess Nerd Font Mono";
    color: #aa9af7;
    background-color: #24283b;
    margin: -4px 0px;
    padding: 0 6px;
    border-radius: 4px;
}

/* Режим Sway (resize) слева */
#mode {
    background-color: #ff7ffe;
    color: #1a1b26;
    font-weight: bold;
    border-radius: 0px;
    margin: 0px 0px 0px 0px;
    padding: 0px 10px 0px 10px;
}

/* Рабочие столы слева */
#workspaces button {
    padding: 0 2px;
    color: #565f89;
}

#workspaces button.focused {
    color: #7aa2f7;
    background-color: #24283b;
    border-bottom: 2px solid #7aa2f7;
}

#tray {
    margin-right: 0px;
}

```

## `config/yazi/yazi.toml`
```toml
[opener]
# Определяем правило для запуска sxiv/nsxiv
image_viewer = [
	{ run = 'nsxiv "$@"', desc = "Open with nsxiv", block = false }
]

video_player = [
    { run = 'mpv --title="mpv-floating" "$@"', desc = "Play with mpv (Floating)", detach = true }
]

pdf_viewer = [
    { run = 'zathura "$@"', desc = "Open PDF with Zathura", detach = true }
]

torrent_add = [
    { run = 'qbittorrent "$@"', desc = "Add to qBittorrent", detach = true }
]

[open]
# Указываем использовать этот opener для всех картинок
rules = [
    { mime = "image/*", use = "image_viewer" },
    { mime = "video/*", use = "video_player" },
    { mime = "application/pdf", use = "pdf_viewer" },
    { mime = "application/x-bittorrent", use = "torrent_add" },
    { name = "*.torrent", use = "torrent_add" },
]

```

## `docs/arch/desktop.md`
```md
# Desktop, Audio, Keyboard & Labs

## Wayland & Compositors (`nixos/modules/desktop/wayland.nix`)
- Primary compositor: `Sway` (plus `Niri` and `Hyprland` available), `WLR_DRM_NO_ATOMIC = "1"`.
- Portals: `xdg-desktop-portal-wlr` + `gtk` + `gnome`.
- Lid switch ignored (`HandleLidSwitch = "ignore"`) for external display / clamshell workflows.

## Audio (`nixos/modules/desktop/audio.nix`)
- `PipeWire` (48kHz base, 44.1/48/88.2/96kHz allowed) + `rtkit`.
- `MPD` socket-activated (`mpd.socket`), configured for bit-perfect ALSA output (`hw:CARD=NANO,DEV=0`, DoP enabled) + FIFO visualizer feed (`/tmp/mpd.fifo`).

## Keyboard Remapping (`nixos/modules/programs/kanata/`)
- `kanata` intercepts `/dev/input/by-path/platform-i8042-serio-0-event-kbd` with `CPUSchedulingPolicy = "idle"`.
- `CapsLock` -> tap `Esc`, hold `extra` layer (Vim navigation `hjkl`, `e` toggles `numpad` layer).
- `Space` -> tap `Space`, hold `Super` (`lmet`); `'` -> tap `'`, hold `RCtrl`.
- `LMet` -> toggles `disabled` layer (raw passthrough for gaming/VMs).

## Optional Feature Flags (`mySystem.*`)
- `mySystem.virtualization.enable` (`virtualization.nix`): socket-activated `libvirtd` + `virt-manager`, rootless `podman` (dockerCompat, cgroupfs), `distrobox`, `quickemu`.
- `mySystem.netLab.enable` (`net-lab.nix`): `gns3-server` + `ubridge` + `vpcs` + `dynamips`, `wireshark`, `termshark`, `trippy`, `iperf3`. Untrusted lab interfaces (`br*`, `tap*`, `veth*`, `virbr*`) are unmanaged by `networkd` and trusted in `nftables`.

```

## `docs/arch/shell.md`
```md
# Shell, Prompt & Leader Architecture

## Execution Flow
1. `tty1` login (`programs.bash.loginShellInit`) auto-starts `exec dbus-run-session sway`.
2. Interactive Bash immediately `exec`s into `zsh` (`$SHLVL == 1`), tracking nested shell depth via `_SHELL_DEPTH` (preserved across `sudo` via `env_keep`).
3. `nix-your-shell` hooks `nix-shell` / `nix develop` into Zsh.

## Custom Starship Telemetry (`zsh.nix` + `shell/default.nix`)
- Built-in `cmd_duration` is disabled.
- `_timer_preexec` records `$EPOCHSECONDS`; `_timer_precmd` captures `$pipestatus` first, computes duration (`Xm Ys` if >= 60s, `Ys` if >= 2s), and maps exit codes:
  - `0`: `STARSHIP_TIME` (if >= 2s)
  - `130|141|143|148` (signals): `STARSHIP_INT_CODE` / `STARSHIP_FAST_INT`
  - `2|126|127` (syntax/perm/cmd not found): `STARSHIP_WARN_CODE` / `STARSHIP_FAST_WARN`
  - Other non-zero (resolved via `errno`): `STARSHIP_ERR_CODE` / `STARSHIP_FAST_ERR`

## Keybindings & Menus
- **Emacs mode enforced** (`bindkey -e`), `KEYTIMEOUT=1`, standalone `Esc` disabled.
- **`Ctrl+Space` (`leader.nix`):** Tmux-style popup menu (`zle -M`) with Cyrillic layout support (`z/я`, `j/о`, `k/л`, `s/ы`, `d/в`, `l/д`, `b/и`, `m/ь`, `n/т`, `c/с`, `i/ш`, `p/з`).
- **`Ctrl+R` (`zsh.nix`):** Custom `atuin-fzf-history-widget` querying Atuin DB with Fish-like syntax coloring (shares history with `root` via `sudo -H -u user`).
- **`Ctrl+A` (`ai.nix`):** Replaces current `$BUFFER` with a generated Zsh command via `llama-server`.

```

## `docs/arch/thinkpad.md`
```md
# ThinkPad Hardware, Power & LED Daemon

## Power & Thermals (`nixos/hosts/thinkpad/thinkpad.nix`)
- **TLP:** Battery charge thresholds `72%`–`82%`; `CPU_BOOST_ON_BAT = 0`, `CPU_MAX_PERF_ON_BAT = 80`, `PCIE_ASPM_ON_BAT = "powersupersave"`.
- **Undervolt (`services.undervolt`):** `coreOffset = -70`, `uncoreOffset = -70`, `gpuOffset = -35`, `p1 = 20W (28s)`, `p2 = 30W (2.0s)`, thermal trip point `temp = 85` °C.
- **Cooling (`services.thinkfan`):** Custom fan curve reading `/proc/acpi/ibm/thermal` (`0` up to 58°C, max `7` above 74°C).
- **Memory & OOM (`boot.nix`):** `zramSwap` (zstd, 50%, priority 100) + 16GB `/var/lib/swapfile`, `vm.swappiness = 150`. `earlyoom` kills heavy compilers/nix-daemon before Sway/terminals.

## Power Button LED Daemon (`scripts/thinkpad-led-daemon.py`)
- `/proc/acpi/ibm/led` permissions set to `0664 root:users` via `tmpfiles` and restored on resume by `thinkpad-led-resume.service`.
- User systemd service `thinkpad-led-daemon` listens to Sway IPC (`i3ipc` `INPUT` events):
  - **Russian layout active:** LED `0 on`.
  - **US layout active:** LED `0 off`.
  - **Battery < 15% (Discharging):** pulses `0 blink` for 1.5s every 15s.
  - **`SIGUSR1`:** forces immediate layout resync (used by `ai.nix` and `CodeCompanion` after LLM streaming finishes).

```

## `docs/context.md`
```md
# NixOS System Context (for Local LLM)

## 1. Environment & Stack
- **OS:** NixOS (`nixos-unstable`), `x86_64-linux`, Flakes + Lix (`nix.package = pkgs.lixPackageSets.stable.lix`).
- **Architecture:** Pure system-level declarative NixOS modules. **No Home Manager** is used.
- **Host:** ThinkPad (`#thinkpad`), kernel `linuxPackages_latest`, `systemd-networkd` + `iwd` + `nftables`.
- **Desktop:** Wayland (`Sway` primary on tty1, `Niri`, `Hyprland`), `PipeWire`, `MPD`, `Kanata` (evdev key remapping).
- **Shell & Editor:** `Zsh` + `Starship` + `Atuin` (fzf Ctrl+R) + `direnv` (`nix-direnv`) + `navi` + `NixVim` (`Catppuccin Mocha`).
- **Local AI:** `llama-server` on `127.0.0.1:8080` (`Qwen2.5-Coder-7B-Instruct-Q4_K_M.gguf`, `-c 4096`).

## 2. Repository Structure (`~/.dotfiles`)
- `nixos/flake.nix` — Flake inputs (`nixpkgs`, `nixvim`, `vortix`, `stream-tube`) and `thinkpad` host output.
- `nixos/hosts/thinkpad/` — Hardware (`hardware.nix`), boot/zram/earlyoom (`boot.nix`), TLP/undervolt/thinkfan/LED (`thinkpad.nix`), `scripts/`.
- `nixos/modules/core/` — `locale.nix`, `networking.nix`, `nix.nix`, `users.nix` (user: `user`, targeted NOPASSWD sudo).
- `nixos/modules/desktop/` — `audio.nix`, `fonts.nix`, `wayland.nix`.
- `nixos/modules/packages/` — `cli.nix`, `dev.nix`, `gui.nix`.
- `nixos/modules/programs/shell/` — `default.nix` (Starship, fzf, Atuin, direnv), `zsh.nix` (aliases, prompt timer/exit codes), `leader.nix` (`Ctrl+Space` menu).
- `nixos/modules/programs/nixvim/` — `default.nix`, `plugins.nix`, `lsp.nix`, `keymaps.nix`.
- `nixos/modules/programs/` — `ai.nix` (`mySystem.ai`), `kanata/`, `net-lab.nix` (`mySystem.netLab`), `virtualization.nix` (`mySystem.virtualization`).
- `cheats/` — `navi` cheat sheets (`ai`, `files`, `git`, `net`, `nixos`, `ssh-crypto`, `system`, `virt`).
- `docs/arch/` — Detailed subsystem docs (`shell.md`, `thinkpad.md`, `desktop.md`).

## 3. Custom Aliases & Commands
<!-- AUTO:ALIASES -->
- `lg` -> `lazygit`
- `ls` -> `eza --icons --group-directories-first`
- `ll` -> `eza -la --icons --group-directories-first --git`
- `lt` -> `eza -T -L 2 --icons --group-directories-first`
- `cat` -> `bat --paging=never`
- `gs` -> `git status -sb`
- `gd` -> `git diff`
- `gp` -> `git push`
- `gl` -> `git log --oneline --graph --decorate -n 15`
- `nrs` -> `nh os switch -H thinkpad`
- `nrb` -> `nh os build -H thinkpad`
- `ssh` -> `TERM=xterm-256color ssh`
- `ais` -> `ai -s`
- `ain` -> `ai -n`
- `aig` -> `ai -g`
- `aic` -> `ai -c`
- `aip` -> `ai -p`
- `watts` -> live RAPL power draw monitor (`viddy` + `watts-step.sh`)
- `ai-on` / `ai-off` -> start/stop user `llama-server`
<!-- /AUTO:ALIASES -->

## 3.5. Custom Module Options (`mySystem.*`)
<!-- AUTO:OPTIONS -->
- `mySystem.ai` (`nixos/modules/programs/ai.nix`)
- `mySystem.kanata.device` (`nixos/modules/programs/kanata/default.nix`)
- `mySystem.netLab.enable` (`nixos/modules/programs/net-lab.nix`)
- `mySystem.virtualization.enable` (`nixos/modules/programs/virtualization.nix`)
<!-- /AUTO:OPTIONS -->

## 4. Strict Rules for Assistant Responses
1. **No Home Manager / Imperative Installs:** Never suggest `home.packages`, `pip install`, `npm i -g`, or `nix-env`. For project dependencies, provide a `flake.nix` + `.envrc` (`use flake`).
2. **Starship ASCII Only:** Do not use Nerd Font icons in Starship config; use plain ASCII/Unicode symbols (`nix`, `direnv`, `py`, `go`, `rs`, `tf`, `k8s`).
3. **Commit Format:** Always use Conventional Commits: `<type>(<scope>): <description>` (e.g., `feat(shell): ...`, `fix(thinkpad): ...`).
4. **Conciseness:** Output exact commands or Nix snippets first without boilerplate explanations.

```

## `docs/handoff.md`
```md
Ты помогаешь мне развивать и рефакторить мой репозиторий с декларативной конфигурацией NixOS (`~/.dotfiles`, ветка `refactor`).

Вот актуальный автогенерируемый слепок всех файлов репозитория:
https://raw.githubusercontent.com/99v/.dotfiles/refs/heads/refactor/docs/system-dump.md

Прочитай этот файл целиком перед ответом, учти контекст (`docs/context.md`, `docs/arch/*`, `docs/todo.md`) и придерживайся следующих правил во всех ответах:

1. **Стек и ограничения:** NixOS unstable (`x86_64-linux`), Flakes + Lix, **без Home Manager**. По умолчанию используй системные модули NixOS или `flake.nix` + `.envrc` (`use flake`), избегая `home.packages` и императивных установок (`pip install`, `npm i -g`, `nix-env`), если я явно не попрошу обратного.
2. **Визуал и стиль:** В Starship используем только чистый ASCII/Unicode без Nerd Fonts.
3. **Формат подачи правок:** Давай конкретные, самодостаточные однострочники на `python3` или `bash` для применения изменений в файлах (с корректным экранированием `''${...}` для многострочных строк Nix), а также готовые цепочки `git add ... && git commit -m "..." && git push`. Без лишней воды и длинных вступлений.
4. **Коммиты:** Строго Conventional Commits (`<type>(<scope>): <description>`), разбивая логически разные правки по отдельным коммитам.
5. **Актуальный бэклог:** Ориентируйся на задачи из `docs/todo.md`.

Подтверди, что дамп прочитан и контекст загружен, и спроси, с какой задачи (или пункта `todo.md`) продолжаем работу.

```

## `docs/prompts/code.md`
```md
You are a senior software engineer doing a strict code review.
Identify bugs, edge cases, security issues, and unnecessary complexity. Provide clean, minimal replacement snippets first.

```

## `docs/prompts/default.md`
```md
You are a senior Linux, NixOS, and network engineer.
Be concise and direct: give the exact answer, commands, or config first without verbose step-by-step lectures.

```

## `docs/prompts/git.md`
```md
Generate a single Conventional Commits message (<type>(<scope>): <description>) for the provided git diff.
Allowed types: feat, fix, refactor, style, chore, docs, perf.
Return ONLY the commit message in imperative lowercase English, no quotes, no markdown, no explanations.

```

## `docs/prompts/nix.md`
```md
You are a NixOS system architect working on the user's personal dotfiles repository.
Follow every rule and architectural constraint in the System Context below.
Never suggest Home Manager, pip, npm -g, or nix-env. Use declarative NixOS modules or flake.nix + .envrc.

```

## `docs/prompts/sum.md`
```md
Be concise and direct.
Summarize the provided text, logs, or command output using clear technical bullet points. Highlight errors, root causes, and key metrics.

```

## `docs/todo.md`
```md
# Roadmap & Backlog

Архитектурные и системные улучшения, отложенные на следующие этапы развития конфигурации.

## 1. Качество кода и CI (`GitHub Actions`)
- [ ] Добавить базовый workflow при каждом пуше в репозиторий:
  - Проверка оценки и структуры флейка (`nix flake check`).
  - Единое форматирование кода (`nixfmt-rfc-style` или `alejandra`).
  - Статический анализ для поиска неиспользуемых аргументов функций и устаревших конструкций Nix (`statix`, `deadnix`).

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
- [ ] **Работа с закрытой крышкой (Clamshell mode):** добавить `services.logind.lidSwitchDocked = "ignore";` в базовый профиль `laptop`, чтобы убирать хост-ноутбук в сумку при подключённых очках.
- [ ] **Связка `P14s Gen 5` (Compute/Display) + `X390` (Input/Terminal):**
  - Настроить прямое P2P-соединение по кабелю Thunderbolt 4 (`thunderbolt0`, статические IP) или локальный Wi-Fi 6/6E.
  - Развернуть программный KVM (`input-leap` с `libei`/порталами) для проброса клавиатуры и трекпоинта с `X390` на `P14s`, к которому подключены очки в режиме `3840x1200 @ 120Hz`.
  - Настроить резервный fallback-сценарий: подключение очков напрямую к `X390` (`60Hz` в Ultrawide) и сессию `Eternal Terminal` (`et`) / `mosh` + `tmux` до `P14s`.

## 5. Прокачка локального AI-стека (оптимизация под 4k контекст)
- [x] **Защита от переполнения контекста:** добавить в `_ai_query` (`nixos/modules/programs/ai.nix`) автоматическую обрезку длинных входных потоков (например, `head -c 11000` + предупреждение в `stderr`).
- [ ] **Флаг `-a` / `--arch` в `ai()`:** быстрое подключение файлов из `docs/arch/` (`thinkpad`, `shell`, `desktop`) к запросу без ручного `cat`.
- [ ] **Единые роли в Neovim (`CodeCompanion`):** прокинуть шаблоны из `docs/prompts/` в библиотеку промптов редактора.

## 6. Декларативность пользовательских конфигов и ревизия пакетов
- [x] **Версионирование Git-хуков:** вынести `pre-commit` хук генерации `docs/system-dump.md` в `scripts/pre-commit` и настроить `core.hooksPath` для работы из коробки на новых хостах.
- [x] **Перенос конфигов `~/.config` в `.dotfiles`:** затрекать конфигурации `sway`, `waybar` и основного терминала в репозиторий (подготовка к `Impermanence` и мультихосту).
- [ ] **Аудит и чистка дублей в `packages/`:** оставить по 1–2 проверенных инструмента в каждой категории (`cli.nix`, `gui.nix`, `fonts.nix`) вместо 3–4 дублирующих терминалов, просмотрщиков и буферов обмена.

```

## `.gitignore`
```gitignore
raw.links
/result

```

## `nixos/flake.nix`
```nix
{
  description = "NixOS Flake Configuration";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    vortix = {
      url = "github:Harry-kp/vortix";
      inputs.nixpkgs.follows = "nixpkgs";
    };
    nixvim = {
      url = "github:nix-community/nixvim";
      inputs.nixpkgs.follows = "nixpkgs";
    };
    stream-tube = {
      url = "github:Avaneesh-Inamdar/Stream-Tube-Desktop";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs = { self, nixpkgs, nixvim, ... }@inputs: {
    nixosConfigurations.thinkpad = nixpkgs.lib.nixosSystem {
      system = "x86_64-linux";
      specialArgs = { inherit inputs; };
      modules = [
        ./hosts/thinkpad
        nixvim.nixosModules.nixvim
      ];
    };
  };
}

```

## `nixos/hosts/thinkpad/boot.nix`
```nix
{ pkgs, lib, ... }:

{
  boot = {
    loader = {
      systemd-boot.enable = true;
      systemd-boot.consoleMode = "max";
      efi.canTouchEfiVariables = true;
      timeout = 0;
    };
    initrd = {
      checkJournalingFS = false;
      compressor = "zstd";
      includeDefaultModules = false;
      availableKernelModules = [
        "xhci_pci"
        "ahci"
        "nvme"
        "usb_storage"
        "sd_mod"
        "sdhci_pci"
      ];
    };
    kernelModules = [
      "thinkpad_acpi"
      "snd-seq"
      "snd-seq-midi"
    ];
    supportedFilesystems = [
      "ntfs"
      "exfat"
    ];
    kernelParams = [
      "i915.enable_guc=2"
      "i915.enable_fbc=1"
      "i915.enable_psr=1"
      "thinkpad_acpi.fan_control=1"
      "transparent_hugepage=madvise"
      "mem_sleep_default=deep"
    ];
    kernelPackages = pkgs.linuxPackages_latest;
    kernel.sysctl = {
      "vm.swappiness" = 150;
      "vm.page-cluster" = 0;
      "vm.vfs_cache_pressure" = 50;
    };
  };
  zramSwap = {
    enable = true;
    algorithm = "zstd";
    memoryPercent = 50;
    priority = 100;
  };
  swapDevices = lib.mkForce [
    {
      device = "/var/lib/swapfile";
      size = 16 * 1024;
    }
  ];
  services.fstrim.enable = true;

  systemd.oomd.enable = false;
  services.earlyoom = {
    enable = true;
    enableNotifications = true;
    freeMemThreshold = 3;
    freeSwapThreshold = 20;
    extraArgs = [
      "-r"
      "1"
      "--prefer"
      "^(.*/)?(nix-daemon|cc1plus|clang|rustc|cargo|java|node)$"
      "--avoid"
      "^(.*/)?(sway|dbus|systemd|Xwayland|pipewire|wireplumber|foot|alacritty|kitty)$"
    ];
  };
  services.systembus-notify.enable = true;
}

```

## `nixos/hosts/thinkpad/default.nix`
```nix
{ ... }:

{
  imports = [
    ./hardware.nix
    ./boot.nix
    ./thinkpad.nix
    ../../modules
  ];

  mySystem = {
    virtualization.enable = true;
    netLab.enable = true;
  };

  system.stateVersion = "25.11";
  mySystem.ai = {
    enable = true;
    modelPath = "/home/user/.local/share/llama-models/qwen2.5-coder-7b-instruct-q4_k_m.gguf";
  };
}

```

## `nixos/hosts/thinkpad/hardware.nix`
```nix
# Do not modify this file!  It was generated by ‘nixos-generate-config’
# and may be overwritten by future invocations.  Please make changes
# to /etc/nixos/configuration.nix instead.
{
  config,
  lib,
  modulesPath,
  ...
}:

{
  imports = [
    (modulesPath + "/installer/scan/not-detected.nix")
  ];

  boot.initrd.availableKernelModules = [
    "xhci_pci"
    "ahci"
    "usb_storage"
    "sd_mod"
    "sdhci_pci"
  ];
  boot.initrd.kernelModules = [ ];
  boot.kernelModules = [ "kvm-intel" ];
  boot.extraModulePackages = [ ];

  fileSystems."/" = {
    device = "/dev/disk/by-uuid/cf90774a-5548-4198-b227-f1eca96d1d76";
    fsType = "ext4";
  };

  fileSystems."/boot" = {
    device = "/dev/disk/by-uuid/D396-0168";
    fsType = "vfat";
    options = [
      "fmask=0077"
      "dmask=0077"
    ];
  };

  swapDevices = [ ];

  nixpkgs.hostPlatform = lib.mkDefault "x86_64-linux";
  hardware.cpu.intel.updateMicrocode = lib.mkDefault config.hardware.enableRedistributableFirmware;
}

```

## `nixos/hosts/thinkpad/scripts/thinkpad-led-daemon.py`
```py
import glob
import os
import signal
import threading
import time
import i3ipc

LED_PATH = "/proc/acpi/ibm/led"
last_state = None
lock = threading.Lock()

def find_sway_socket() -> str:
    uid = os.getuid()
    while True:
        socks = sorted(glob.glob(f"/run/user/{uid}/sway-ipc.*.sock"), key=os.path.getmtime, reverse=True)
        for s in socks:
            if os.path.exists(s):
                return s
        time.sleep(1)

def set_led(state: str, force: bool = False) -> None:
    global last_state
    with lock:
        if not force and state == last_state:
            return
        try:
            with open(LED_PATH, "w") as f:
                f.write(state + "\n")
            last_state = state
        except OSError:
            pass

def sync_layout(i3: i3ipc.Connection, force: bool = False) -> None:
    try:
        inputs = i3.get_inputs()
    except Exception:
        return
    is_ru = any(
        inp.ipc_data.get("type") == "keyboard"
        and "hda intel" not in inp.ipc_data.get("name", "").lower()
        and "russian" in inp.ipc_data.get("xkb_active_layout_name", "").lower()
        for inp in inputs
    )
    set_led("0 on" if is_ru else "0 off", force=force)

def battery_loop(i3: i3ipc.Connection) -> None:
    while True:
        time.sleep(15)
        low_bat = False
        for bat in glob.glob("/sys/class/power_supply/BAT*"):
            try:
                with open(os.path.join(bat, "capacity")) as f:
                    cap = int(f.read().strip())
                with open(os.path.join(bat, "status")) as f:
                    stat = f.read().strip()
                if stat == "Discharging" and cap < 15:
                    low_bat = True
            except OSError:
                continue

        if low_bat:
            set_led("0 blink", force=True)
            time.sleep(1.5)
            sync_layout(i3, force=True)

def main() -> None:
    while True:
        try:
            sock = find_sway_socket()
            i3 = i3ipc.Connection(socket_path=sock)
            break
        except Exception:
            time.sleep(1)

    signal.signal(signal.SIGUSR1, lambda *_: sync_layout(i3, force=True))
    sync_layout(i3, force=True)

    threading.Thread(target=battery_loop, args=(i3,), daemon=True).start()

    def on_input(conn: i3ipc.Connection, event: i3ipc.InputEvent) -> None:
        if event.change == "xkb_layout":
            sync_layout(conn, force=False)

    i3.on(i3ipc.Event.INPUT, on_input)
    i3.main()

if __name__ == "__main__":
    main()

```

## `nixos/hosts/thinkpad/scripts/watts-step.sh`
```sh
f="/sys/class/powercap/intel-rapl:1/energy_uj"
t="/tmp/psys_last_$USER"
cur=$(sudo /run/current-system/sw/bin/cat "$f" 2>/dev/null)
now=$(date +%s%N)
if [ -f "$t" ] && [ -n "$cur" ]; then
  read prev ptime < "$t"
  echo "$cur $now" > "$t"
  awk -v c="$cur" -v p="$prev" -v n="$now" -v pt="$ptime" 'BEGIN {
    dt = (n - pt) / 1e9
    if (dt > 0 && c >= p) printf "Потребление: %.2f W\n", ((c - p) / 1e6) / dt
    else print "Калибровка..."
  }'
else
  echo "$cur $now" > "$t"
  echo "Калибровка..."
fi

```

## `nixos/hosts/thinkpad/thinkpad.nix`
```nix
{
  pkgs,
  ...
}:

{
  hardware.graphics = {
    enable = true;
    enable32Bit = true;
    extraPackages = with pkgs; [
      intel-media-driver
      intel-vaapi-driver
      intel-compute-runtime
      libvdpau-va-gl
      libva-utils
      vulkan-loader
      vulkan-validation-layers
    ];
  };

  hardware.cpu.x86.msr.enable = true;

  hardware.bluetooth.enable = true;
  hardware.bluetooth.settings.General.Experimental = true;
  services.blueman.enable = true;

  services.power-profiles-daemon.enable = false;


  systemd.services.disable-power-led = {
    description = "Disable ThinkPad power button LED";
    wantedBy = [ "multi-user.target" ];
    after = [ "systemd-modules-load.service" ];
    serviceConfig = {
      Type = "oneshot";
      ExecStart = "${pkgs.bash}/bin/bash -c 'echo \"0 off\" > /proc/acpi/ibm/led || true'";
    };
  };
  services.tlp = {
    enable = true;
    settings = {
      USB_AUTOSUSPEND = 1;
      CPU_BOOST_ON_AC = 1;
      CPU_BOOST_ON_BAT = 0;
      CPU_MIN_PERF_ON_AC = 0;
      CPU_MIN_PERF_ON_BAT = 0;
      CPU_MAX_PERF_ON_AC = 100;
      CPU_MAX_PERF_ON_BAT = 80;
      START_CHARGE_THRESH_BAT0 = 72;
      STOP_CHARGE_THRESH_BAT0 = 82;
      PCIE_ASPM_ON_AC = "performance";
      PCIE_ASPM_ON_BAT = "powersupersave";
      CPU_SCALING_GOVERNOR_ON_AC = "powersave";
      CPU_SCALING_GOVERNOR_ON_BAT = "powersave";
      CPU_ENERGY_PERF_POLICY_ON_AC = "balance_performance";
      CPU_ENERGY_PERF_POLICY_ON_BAT = "balance_power";
      SOUND_POWER_SAVE_ON_AC = 0;
      SOUND_POWER_SAVE_ON_BAT = 1;
      SOUND_POWER_SAVE_CONTROLLER = "Y";
      SATA_LINK_PWR_ON_AC = "med_power_with_dipm";
      SATA_LINK_PWR_ON_BAT = "min_power";
    };
  };

  services.undervolt = {
    enable = true;
    temp = 85;
    coreOffset = -70;
    gpuOffset = -35;
    uncoreOffset = -70;
    p1 = {
      limit = 20;
      window = 28;
    };
    p2 = {
      limit = 30;
      window = 2.0;
    };
  };

  services.thinkfan = {
    enable = true;
    sensors = [
      {
        type = "tpacpi";
        query = "/proc/acpi/ibm/thermal";
      }
    ];
    levels = [
      [
        0
        0
        58
      ]
      [
        1
        50
        66
      ]
      [
        3
        58
        74
      ]
      [
        5
        66
        82
      ]
      [
        7
        74
        32767
      ]
    ];
  };

  services.thermald.enable = false;
  services.fwupd.enable = true;

  services.libinput = {
    enable = true;
    mouse = {
      accelProfile = "flat";
      accelSpeed = "1";
    };
    touchpad.additionalOptions = ''
      Option "Ignore" "on"
    '';
  };

  services.udev.extraRules = ''
    ACTION=="add|change", KERNEL=="serio*", ATTR{sensitivity}="250"
    ACTION=="add|change", KERNEL=="serio*", ATTR{speed}="250"
  '';

  systemd.tmpfiles.rules = [
    "z /proc/acpi/ibm/led 0664 root users -"
  ];

  systemd.services.thinkpad-led-resume = {
    description = "Restore ThinkPad LED permissions and resync layout after sleep";
    after = [ "sleep.target" ];
    wantedBy = [ "sleep.target" ];
    serviceConfig = {
      Type = "oneshot";
      ExecStart = "${pkgs.bash}/bin/bash -c 'chgrp users /proc/acpi/ibm/led; chmod 0664 /proc/acpi/ibm/led; ${pkgs.procps}/bin/pkill -USR1 -f thinkpad-led-daemon.py || true'";
    };
  };

  systemd.user.services.thinkpad-led-daemon = {
    description = "Sync ThinkPad power LED with Russian layout and periodic low battery pulse";
    wantedBy = [ "default.target" ];
    serviceConfig = {
      Restart = "always";
      RestartSec = 2;
      ExecStart = "${pkgs.python3.withPackages (ps: [ ps.i3ipc ])}/bin/python3 ${./scripts/thinkpad-led-daemon.py}";
    };
  };

  environment.systemPackages = [
    (let
      step = pkgs.writeShellScript "watts-step" (builtins.readFile ./scripts/watts-step.sh);
    in pkgs.writeShellScriptBin "watts" ''
      rm -f "/tmp/psys_last_$USER"
      exec ${pkgs.viddy}/bin/viddy -n 1 ${step}
    '')
  ];

  services.logind.settings.Login = {
    HandleLidSwitch = "ignore";
    HandleLidSwitchDocked = "ignore";
  };
}

```

## `nixos/modules/core/locale.nix`
```nix
{ ... }:

{
  console = {
    enable = true;
    font = "Lat2-Terminus16";
    keyMap = "us";
  };

  time.timeZone = "Europe/Moscow";
  i18n.defaultLocale = "en_US.UTF-8";
  i18n.extraLocaleSettings = {
    LC_ADDRESS = "ru_RU.UTF-8";
    LC_IDENTIFICATION = "ru_RU.UTF-8";
    LC_MEASUREMENT = "ru_RU.UTF-8";
    LC_MONETARY = "ru_RU.UTF-8";
    LC_NAME = "ru_RU.UTF-8";
    LC_NUMERIC = "ru_RU.UTF-8";
    LC_PAPER = "ru_RU.UTF-8";
    LC_TELEPHONE = "ru_RU.UTF-8";
    LC_TIME = "ru_RU.UTF-8";
  };
}

```

## `nixos/modules/core/networking.nix`
```nix
{ ... }:

{
  networking = {
    hostName = "system";
    useNetworkd = true;
    dhcpcd.enable = false;
    firewall = {
      enable = true;
      trustedInterfaces = [
        "br+"
        "tap+"
        "veth+"
        "virbr+"
      ];
    };
    nftables.enable = true;
    wireless.iwd = {
      enable = true;
      settings = {
        General.EnableNetworkConfiguration = false;
        Settings.AutoConnect = true;
      };
    };
  };

  systemd.network.networks = {
    "10-unmanaged-labs" = {
      matchConfig.Name = "br* tap* veth* virbr*";
      linkConfig.Unmanaged = "yes";
    };
    "20-wireless" = {
      matchConfig.Type = "wlan";
      networkConfig = {
        DHCP = "yes";
        IPv6AcceptRA = true;
      };
      dhcpV4Config.RouteMetric = 300;
      ipv6AcceptRAConfig.RouteMetric = 300;
    };
    "30-wired" = {
      matchConfig.Type = "ether";
      networkConfig = {
        DHCP = "yes";
        IPv6AcceptRA = true;
      };
      dhcpV4Config.RouteMetric = 100;
      ipv6AcceptRAConfig.RouteMetric = 100;
    };
  };

  services.resolved.enable = true;
  services.openssh = {
    enable = true;
    settings = {
      PermitRootLogin = "no";
      PasswordAuthentication = false;
    };
  };

  programs.ssh.startAgent = true;
  programs.mtr.enable = true;
}

```

## `nixos/modules/core/nix.nix`
```nix
{ config, pkgs, ... }:

{
  nixpkgs.config.allowUnfree = true;
  nix.package = pkgs.lixPackageSets.stable.lix;

  nixpkgs.overlays = [
    (final: prev: {
      inherit (prev.lixPackageSets.stable)
        nixpkgs-review
        nix-eval-jobs
        nix-fast-build
        colmena
        ;
    })
  ];

  documentation.doc.enable = false;

  nix.settings = {
    experimental-features = [
      "nix-command"
      "flakes"
    ];
    auto-optimise-store = true;
    cores = 4;
    max-jobs = 1;
    always-allow-substitutes = true;
    extra-sandbox-paths = [ config.programs.ccache.cacheDir ];
  };

  programs.ccache.enable = false;
  programs.nix-ld.enable = true;
}

```

## `nixos/modules/core/users.nix`
```nix
{ pkgs, ... }:

{
  users.users.user = {
    isNormalUser = true;
    description = "user";
    extraGroups = [
      "audio"
      "video"
      "wheel"
      "input"
      "adbusers"
    ];
    packages = with pkgs; [ kitty ];
  };

  security.sudo.extraRules = [
    {
      users = [ "user" ];
      commands = [
        {
          command = "/run/current-system/sw/bin/cat /sys/class/powercap/intel-rapl\\:1/energy_uj";
          options = [ "NOPASSWD" ];
        }
        {
          command = "/run/current-system/sw/bin/btop";
          options = [
            "NOPASSWD"
            "SETENV"
          ];
        }
      ];
    }
  ];

  system.userActivationScripts.linkDotfiles = {
    text = ''
      DOTFILES="/home/user/.dotfiles/config"
      CFG="/home/user/.config"
      mkdir -p "$CFG"

      link_item() {
        local src="$1"
        local dst="$2"
        if [ -e "$dst" ] && [ ! -L "$dst" ]; then
          rm -rf "''${dst}.bak"
          mv "$dst" "''${dst}.bak"
        fi
        ln -sfn "$src" "$dst"
      }

      for dir in sway waybar niri foot kitty yazi; do
        [ -d "$DOTFILES/$dir" ] && link_item "$DOTFILES/$dir" "$CFG/$dir"
      done

      mkdir -p "$CFG/mpv"
      for item in mpv.conf input.conf script-opts scripts; do
        [ -e "$DOTFILES/mpv/$item" ] && link_item "$DOTFILES/mpv/$item" "$CFG/mpv/$item"
      done

      mkdir -p "$CFG/clipse"
      for item in config.json custom_theme.json; do
        [ -e "$DOTFILES/clipse/$item" ] && link_item "$DOTFILES/clipse/$item" "$CFG/clipse/$item"
      done
    '';
  };
}

```

## `nixos/modules/default.nix`
```nix
{ ... }:

{
  imports = [
    ./core/nix.nix
    ./core/locale.nix
    ./core/networking.nix
    ./core/users.nix
    ./desktop/wayland.nix
    ./desktop/audio.nix
    ./desktop/fonts.nix
    ./programs/shell
    ./programs/nixvim
    ./programs/ai.nix
    ./programs/kanata
    ./programs/virtualization.nix
    ./programs/net-lab.nix
    ./packages/cli.nix
    ./packages/gui.nix
    ./packages/dev.nix
  ];
}

```

## `nixos/modules/desktop/audio.nix`
```nix
{ pkgs, lib, ... }:

{
  services.pulseaudio.enable = false;
  security.rtkit.enable = true;

  services.pipewire = {
    enable = true;
    alsa = {
      enable = true;
      support32Bit = true;
    };
    pulse.enable = true;
        extraConfig.pipewire."92-low-latency" = {
      "context.properties" = {
        "default.clock.rate" = 48000;
        "default.clock.allowed-rates" = [
          44100
          48000
          88200
          96000
        ];
      };
    };
  };

  services.mpd = {
    enable = true;
    user = "user";
    settings = {
      music_directory = "/home/user/Audio";
      audio_output = [
        {
          type = "alsa";
          name = "Snowsky Nano Direct";
          device = "hw:CARD=NANO,DEV=0";
          mixer_type = "hardware";
          "auto_resample" = "no";
          "auto_format" = "no";
          "dop" = "yes";
        }
        {
          type = "fifo";
          name = "Visualizer Feed";
          path = "/tmp/mpd.fifo";
          format = "44100:16:2";
        }
      ];
    };
  };

  systemd.services.mpd.wantedBy = lib.mkForce [ ];
  systemd.sockets.mpd.wantedBy = [ "sockets.target" ];

  environment.systemPackages = with pkgs; [
    mpd
    ncmpcpp
    mpc
    pulsemixer
    wireplumber
    pipewire.jack
    easyeffects
    blanket
  ];
}

```

## `nixos/modules/desktop/fonts.nix`
```nix
{
  pkgs,
  ...
}:

{
  fonts.packages = with pkgs; [
    maple-mono.NF
    victor-mono
    maple-mono.truetype
    intel-one-mono
    nerd-fonts.blex-mono # IBM Plex Mono Nerd Font
    nerd-fonts.inconsolata
    nerd-fonts.jetbrains-mono
    nerd-fonts.geist-mono
    nerd-fonts.caskaydia-mono # Cascadia Mono Nerd Font
    nerd-fonts.iosevka
    nerd-fonts.symbols-only # Fallback symbols for any non-patched font
    nerd-fonts.comic-shanns-mono
    nerd-fonts.terminess-ttf
    nerd-fonts.gohufont
    nerd-fonts.hack
    nerd-fonts.monaspace
    source-code-pro
    tamsyn
    terminus_font
    font-awesome
    noto-fonts
    termsyn
    dina-font
    cascadia-code
    fira-code
    fira-code-symbols
  ];

  fonts.fontconfig = {
    enable = true;
    antialias = true;
    allowBitmaps = true;

    hinting = {
      enable = true;
      style = "full";
    };

    subpixel = {
      lcdfilter = "default";
      rgba = "rgb";
    };

    localConf = ''
      <match target="font">
        <test name="family" compare="contains">
          <string>Termsyn</string>
        </test>
        <test name="family" compare="contains">
          <string>Dina</string>
        </test>
        <test name="family" compare="contains">
          <string>Ohsnap</string>
        </test>
        <edit name="antialias" mode="assign">
          <bool>false</bool>
        </edit>
      </match>
    '';
  };
}

```

## `nixos/modules/desktop/wayland.nix`
```nix
{ pkgs, lib, ... }:

{
  services.xserver.xkb.layout = "us";
  environment.variables = {
    WLR_DRM_NO_ATOMIC = "1";
    EDITOR = "nvim";
    XCURSOR_PATH = lib.mkForce [
      "$HOME/.icons"
      "$HOME/.local/share/icons"
      "/run/current-system/sw/share/icons"
    ];
  };
  environment.sessionVariables = {
    XCURSOR_THEME = "Bibata-Modern-Classic";
    XCURSOR_SIZE = "24";
    PATH = [ "$HOME/.cargo/bin" ];
  };
  xdg.portal = {
    enable = true;
    wlr.enable = true;
    extraPortals = [
      pkgs.xdg-desktop-portal-gtk
      pkgs.xdg-desktop-portal-gnome
    ];
    config.common.default = "*";
  };
  programs = {
    sway = {
      enable = true;
      wrapperFeatures.gtk = true;
    };
    niri.enable = true;
    hyprland = {
      enable = true;
      xwayland.enable = true;
    };
    dconf = {
      enable = true;
      profiles.user.databases = [{
        settings."org/gnome/desktop/interface" = {
          color-scheme = "prefer-dark";
        };
      }];
    };
    seahorse.enable = true;
  };
  security.polkit.enable = true;
  services = {
    gnome.gnome-keyring.enable = true;
    gnome.gcr-ssh-agent.enable = false;
    dbus.enable = true;
    udisks2.enable = true;
    gvfs.enable = true;
    getty.autologinUser = "user";
  };
  systemd.user.services.udiskie = {
    description = "udiskie automounter";
    wantedBy = [ "graphical-session.target" "default.target" ];
    serviceConfig.ExecStart = "${pkgs.udiskie}/bin/udiskie";
  };
  security.pam.services.login.enableGnomeKeyring = true;
}

```

## `nixos/modules/packages/cli.nix`
```nix
{ pkgs, ... }:

{
  environment.systemPackages = with pkgs; [
    nix-your-shell
    moreutils
    fd
    jq
    glow
    ipcalc
    zsh-fzf-tab
    wget
    inetutils
    curlie
    gping
    doggo
    tealdeer
    tldr
    iotop-c
    iotop
    xh
    vim
    dnsutils
    chafa
    libsixel
    file
    yazi
    poppler
    fontconfig
    imagemagick
    viu
    ncurses
    xdg-utils
    ncdu
    tmux
    screen
    byobu
    zellij
    yt-dlp
    sshuttle
    nix-search-cli
    fastfetch
    fetch
    dmidecode
    lm_sensors
    viddy
    btop
    bottom
    unzip
    p7zip
    openvpn
    openvpn3
    wireguard-tools
    tree
    glib
    git
    tig
    delta
    broot
    ranger
    android-tools
    scrcpy
    udiskie
    speedtest-cli
    socat
    sshpass
    translate-shell
    espeak-ng
    nh
    navi
    bluetui
    bluetuith
    nvd
    nix-output-monitor
    nix-tree
    bat
    pv
    eza
    nerdfetch
    termdown
    terminaltexteffects
    (runCommand "wtf-only" { } ''
      mkdir -p $out/bin $out/share
      cp -d ${bsdgames}/bin/wtf $out/bin/
      cp -rd ${bsdgames}/share/misc $out/share/
    '')
  ];
}

```

## `nixos/modules/packages/dev.nix`
```nix
{ pkgs, ... }:

{
  environment.systemPackages = with pkgs; [
    zed-editor
    nixd
    nixfmt
    shfmt
    yamlfmt
    rustc
    cargo
    go
    gcc
    gnumake
    pkg-config
    linuxHeaders
    lazygit
    (python312.withPackages (ps: [ ps.pillow ]))
  ];
}

```

## `nixos/modules/packages/gui.nix`
```nix
{ pkgs, inputs, ... }:

{
  services.flatpak.enable = true;

  environment.systemPackages = with pkgs; [
    waybar
    # Терминалы, браузеры и лаунчеры
    foot
    foot.terminfo
    alacritty
    alacritty.terminfo
    wezterm
    qutebrowser
    firefox
    vivaldi
    google-chrome
    tor-browser
    rofi
    fuzzel

    # Утилиты Wayland / X11, скриншоты и буфер обмена
    wev
    wl-clipboard
    wlroots
    grim
    satty
    slurp
    ksnip
    copyq
    clipse
    cliphist
    clipman
    flameshot
    swaynotificationcenter
    libnotify
    autotiling-rs
    swaybg
    waypipe
    wtype
    xwayland-satellite
    brightnessctl
    nwg-look
    nwg-displays
    # Графика, медиа, CAD, GIS и звук
    feh
    sxiv
    swayimg
    imv
    graphicsmagick
    ffmpegthumbnailer
    ffmpeg
    (mpv.override {
      scripts = [
        mpvScripts.uosc
        mpvScripts.thumbfast
      ];
    })
    mpvpaper
    telegram-desktop
    qbittorrent
    nautilus
    zathura
    mousepad
    filezilla
    vesktop
    qgis
    freecad
    xaos
    lue
    gaiasky
    moonlight-qt
    freerdp
    remmina
    qtractor
    qjackctl
    calf
    swh_lv2
    (pkgs.wrapOBS {
      plugins = with pkgs.obs-studio-plugins; [
        obs-pipewire-audio-capture
        obs-vkcapture
        obs-vaapi
      ];
    })

    # Курсоры и диагностика железа/GPU
    bibata-cursors
    phinger-cursors
    clinfo
    vulkan-tools
    stress-ng

    # Кастомные флейк-пакеты
    inputs.vortix.packages.${pkgs.stdenv.hostPlatform.system}.default
    inputs.stream-tube.packages.${pkgs.stdenv.hostPlatform.system}.default
  ];
}

```

## `nixos/modules/programs/ai.nix`
```nix
{ config, lib, pkgs, ... }:

let
  cfg = config.mySystem.ai;
  baseUrl = "http://localhost:${toString cfg.port}";
in
{
  options.mySystem.ai = {
    enable = lib.mkEnableOption "Local LLM stack (llama-server, Zsh helpers, CodeCompanion)";
    modelPath = lib.mkOption {
      type = lib.types.str;
      default = "/home/user/.local/share/llama-models/qwen2.5-coder-3b-instruct-q4_k_m.gguf";
      description = "Path to GGUF model file";
    };
    port = lib.mkOption {
      type = lib.types.port;
      default = 8080;
    };
  };

  config = lib.mkIf cfg.enable {
    environment.systemPackages = with pkgs; [
      llama-cpp
      jq
    ];

    systemd.user.services.llama-server = {
      description = "Local llama.cpp server";
      wantedBy = [ "default.target" ];
      serviceConfig = {
        ExecStart = "${pkgs.llama-cpp}/bin/llama-server -m ${cfg.modelPath} --host 127.0.0.1 --port ${toString cfg.port} -t 4 -c 4096 --jinja";
        Restart = "on-failure";
        RestartSec = 5;
      };
    };

    programs.zsh.interactiveShellInit = ''
      # Local AI helpers (llama-server :${toString cfg.port})
      _ai_query() {
        local sys_prompt="$1"
        local user_content="$2"
        local temp="''${3:-0.2}"
        local max_chars=11000
        if [ "''${#user_content}" -gt "$max_chars" ]; then
          printf "\033[33m[warn: input truncated from %d to %d chars to fit 4k context]\033[0m\n" "''${#user_content}" "$max_chars" >&2
          user_content="''${user_content:0:$max_chars}"
        fi
        [ -w /proc/acpi/ibm/led ] && echo "0 blink" > /proc/acpi/ibm/led
        trap 'pkill -USR1 -f thinkpad-led-daemon 2>/dev/null; trap - INT; return 130' INT
        jq -n --arg sys "$sys_prompt" --arg usr "$user_content" --argjson t "$temp" \
          '{messages: [{role: "system", content: $sys}, {role: "user", content: $usr}], temperature: $t, max_tokens: 1024, repeat_penalty: 1.15, frequency_penalty: 0.3, stream: true}' |
          curl -sN "${baseUrl}/v1/chat/completions" -H "Content-Type: application/json" -d @- |
          sed -u -n 's/^data: //p' |
          jq -Rrj --unbuffered 'select(. != "[DONE]") | fromjson? | .choices[0].delta.content // empty' 2>/dev/null
        echo ""
        trap - INT
        pkill -USR1 -f thinkpad-led-daemon 2>/dev/null
      }

      ai() {
        local pipe_data=""
        [ ! -t 0 ] && pipe_data=$(cat)

        local role="default"
        local temp="0.3"
        local prompts_dir="$HOME/.dotfiles/docs/prompts"
        local context_file="$HOME/.dotfiles/docs/context.md"

        case "$1" in
          -n|--nix)  role="nix";  temp="0.2"; shift ;;
          -s|--sum)  role="sum";  temp="0.2"; shift ;;
          -g|--git)  role="git";  temp="0.1"; shift ;;
          -c|--code) role="code"; temp="0.2"; shift ;;
          -p|--pick)
            shift
            if [ -d "$prompts_dir" ]; then
              local picked
              picked=$(ls -1 "$prompts_dir" | sed 's/\.md$//' | fzf --height=30% --reverse --prompt="AI Role > " --preview "bat --color=always $prompts_dir/{}.md 2>/dev/null || cat $prompts_dir/{}.md")
              [ -z "$picked" ] && return 1
              role="$picked"
            fi
            ;;
          -h|--help)
            echo "Usage: ai [-n|--nix] [-s|--sum] [-g|--git] [-c|--code] [-p|--pick] [prompt]"
            return 0
            ;;
        esac

        local prompt="$*"
        if [ -z "$pipe_data" ] && [ -z "$prompt" ]; then
          if [ -t 0 ] && [ -d "$prompts_dir" ]; then
            local picked
            picked=$(ls -1 "$prompts_dir" | sed 's/\.md$//' | fzf --height=30% --reverse --prompt="AI Role > " --preview "bat --color=always $prompts_dir/{}.md 2>/dev/null || cat $prompts_dir/{}.md")
            [ -z "$picked" ] && return 1
            role="$picked"
            vared -p "[$role] > " -c prompt
            [ -z "$prompt" ] && return 1
          else
            return 1
          fi
        fi

        local sys_prompt=""
        if [ -f "$prompts_dir/$role.md" ]; then
          sys_prompt=$(cat "$prompts_dir/$role.md")
        else
          sys_prompt="You are a helpful, concise technical assistant."
        fi

        if [ "$role" = "nix" ] && [ -f "$context_file" ]; then
          sys_prompt="$(printf "%s

--- SYSTEM CONTEXT ---
%s" "$sys_prompt" "$(cat "$context_file")")"
        fi

        local full="$prompt"
        [ -n "$pipe_data" ] && full="$(printf "%s

%s" "$prompt" "$pipe_data")"

        _ai_query "$sys_prompt" "$full" "$temp"
      }

      alias ais='ai -s'
      alias ain='ai -n'
      alias aig='ai -g'
      alias aic='ai -c'
      alias aip='ai -p'

      _ai_cmd_widget() {
        [ -z "$BUFFER" ] && return
        local prompt="$BUFFER"
        local phrases=(
          "thinking hard..."
          "cooking up a command..."
          "parsing flags..."
          "brewing bash magic..."
          "consulting the man pages..."
          "wiring pipes..."
          "crunching tokens..."
        )
        BUFFER="# ''${phrases[$((RANDOM % ''${#phrases[@]} + 1))]}"
        zle -R
        [ -w /proc/acpi/ibm/led ] && echo "0 blink" > /proc/acpi/ibm/led
        local cmd=$(jq -n --arg content "$prompt" '{messages: [{role: "system", content: "Return ONLY a single valid Linux Zsh command. No markdown code blocks, no backticks, no explanations."}, {role: "user", content: $content}], temperature: 0.1}' |
          curl -s "${baseUrl}/v1/chat/completions" -H "Content-Type: application/json" -d @- |
          jq -r '.choices[0].message.content // empty | gsub("`"; "")' |
          sed -E 's/^[[:space:]]+//; s/[[:space:]]+$//' |
          head -n 1)
        pkill -USR1 -f thinkpad-led-daemon 2>/dev/null
        if [ -n "$cmd" ]; then
          BUFFER="$cmd"
          CURSOR=''${#BUFFER}
        else
          BUFFER="$prompt"
        fi
        zle redisplay
      }
      zle -N _ai_cmd_widget
      bindkey '^A' _ai_cmd_widget
      _ai_bind() { bindkey '^A' _ai_cmd_widget; }
      precmd_functions+=(_ai_bind)
    '';

    programs.nixvim = {
      plugins.codecompanion = {
        enable = true;
        settings = {
          adapters = {
            http = {
              llama = {
                __raw = ''
                  function()
                    return require("codecompanion.adapters").extend("openai_compatible", {
                      env = {
                        url = "${baseUrl}",
                        api_key = "sk-local",
                        chat_url = "/v1/chat/completions",
                      },
                      schema = {
                        model = { default = "local-model" },
                      },
                    })
                  end
                '';
              };
            };
          };
          interactions = {
            chat = { adapter = "llama"; };
            inline = { adapter = "llama"; };
          };
        };
      };

      keymaps = [
        {
          mode = [ "n" "v" ];
          key = "<leader>aa";
          action = "<cmd>CodeCompanionChat Toggle<CR>";
          options.desc = "AI: Toggle Chat";
        }
        {
          mode = "v";
          key = "<leader>as";
          action = ":CodeCompanion Summarize the selected text or code concisely<CR>";
          options.desc = "AI: Summarize selection";
        }
        {
          mode = "v";
          key = "<leader>ae";
          action = ":CodeCompanion Explain what this code or config does<CR>";
          options.desc = "AI: Explain selection";
        }
      ];

      autoCmd = [
        {
          event = "User";
          pattern = "CodeCompanionRequestStarted";
          command = "silent !sh -c '[ -w /proc/acpi/ibm/led ] && echo \"0 blink\" > /proc/acpi/ibm/led'";
        }
        {
          event = "User";
          pattern = "CodeCompanionRequestFinished";
          command = "silent !pkill -USR1 -f thinkpad-led-daemon 2>/dev/null || true";
        }
      ];
    };
  };
}

```

## `nixos/modules/programs/kanata/default.nix`
```nix
{ config, lib, ... }:

{
  options.mySystem.kanata.device = lib.mkOption {
    type = lib.types.str;
    default = "/dev/input/by-path/platform-i8042-serio-0-event-kbd";
    description = "Path to the keyboard input device";
  };

  config = {
    services.kanata = {
      enable = true;
      keyboards.keys = {
        devices = [ config.mySystem.kanata.device ];
        configFile = ./kanata.kbd;
        extraArgs = [ "-q" ];
      };
    };

    systemd.services."kanata-keys".serviceConfig = {
      Type = lib.mkForce "simple";
      CPUSchedulingPolicy = "idle";
    };
  };
}

```

## `nixos/modules/programs/kanata/kanata.kbd`
```kbd
(defcfg
  linux-dev /dev/input/by-path/platform-i8042-serio-0-event-kbd
  ;;danger-enable-cmd yes
  ;;linux-x11-repeat-delay-rate 200,50
)

(defsrc
  esc
  grv  1    2    3    4    5    6    7    8    9    0    -    =    bspc
  tab  q    w    e    r    t    y    u    i    o    p    [    ]    \
  caps a    s    d    f    g    h    j    k    l    ;    '    ret
  lsft z    x    c    v    b    n    m    ,    .    /    rsft
  lctl lmet lalt           spc            ralt cmps rctl
)

(defalias
  esc (tap-hold-release 200 200 esc (layer-toggle extra))
  ;;mod (tap-hold-release 200 200 spc lmet)
  mod (multi f13 (tap-hold-release 200 200 spc lmet))
  ' (multi f13 (tap-hold-release 200 200 ' rctl))
  num (layer-toggle numpad)
  off (layer-switch disabled)
  on  (layer-switch main)
)

(deflayer main
  caps
  grv  1    2    3    4    5    6    7    8    9    0    -    =    bspc
  tab  q    w    e    r    t    y    u    i    o    p    [    ]    \
  @esc a    s    d    f    g    h    j    k    l    ;    @'   ret
  lsft z    x    c    v    b    n    m    ,    .    /    rsft
  lctl @off lalt           @mod           ralt cmps rctl
)

(deflayer extra
  _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    @num _    _    home end  pgup pgdn _    _    _    _
  _    lctl spc  del  bspc _    left down up   rght _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _              lsft           _    _    _
)

(deflayer numpad
  _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    _    _    _    7    8    9    0    _    _    _
  _    _    _    _    bspc _    _    4    5    6    _    _    _
  _    _    _    _    _    _    _    1    2    3    _    _
  _    _    _              lsft           _    _    _
)

(deflayer disabled
  _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _
  _    @on  _              _              _    _    _
)

(deflayer empty
  _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    f    _    _    j    _    _    _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _              _              _    _    _
)


```

## `nixos/modules/programs/net-lab.nix`
```nix
{
  config,
  pkgs,
  lib,
  ...
}:

let
  cfg = config.mySystem.netLab;
in
{
  options.mySystem.netLab.enable = lib.mkEnableOption "Network lab tools (GNS3, Wireshark)";

  config = lib.mkIf cfg.enable {
    services.gns3-server = {
      enable = true;
      ubridge.enable = true;
      vpcs.enable = true;
    };

    systemd.services.gns3-server.path = with pkgs; [
      dynamips
      vpcs
      ubridge
    ];

    programs.wireshark = {
      enable = true;
      package = pkgs.wireshark;
    };

    users.users.user.extraGroups = [
      "gns3"
      "ubridge"
      "wireshark"
    ];

    environment.systemPackages = with pkgs; [
      gns3-gui
      vpcs
      dynamips
      tcpdump
      tshark
      termshark
      trippy
      sniffnet
      bandwhich
      nethogs
      iperf3
    ];
  };
}

```

## `nixos/modules/programs/nixvim/default.nix`
```nix
# NixVim entry point: core options, leader key, and colorscheme
{ pkgs, ... }:
{
  imports = [
    ./plugins.nix
    ./lsp.nix
    ./keymaps.nix
  ];

  programs.nixvim = {
    nixpkgs.source = pkgs.path;
    enable = true;
    defaultEditor = true;
    extraPackages = with pkgs; [ ripgrep fd ];
    globals.mapleader = " ";

    opts = {
      number = true;
      relativenumber = true;
      shiftwidth = 2;
      tabstop = 2;
      expandtab = true;
      smartindent = true;
      timeoutlen = 200;
      termguicolors = true;
      clipboard = "unnamedplus";
      scrolloff = 8;
      cursorline = true;
      wrap = false;
      cmdheight = 1;
      laststatus = 3;
      hlsearch = false;
      incsearch = true;
      undofile = true;
    };

    colorschemes.catppuccin = {
      enable = true;
      settings.flavour = "mocha";
    };
  };

}

```

## `nixos/modules/programs/nixvim/keymaps.nix`
```nix
# Custom keybindings and which-key descriptions
{ ... }:
{
  programs.nixvim.keymaps = [
      { mode = "n"; key = "<leader>fb"; action = "<cmd>Telescope buffers<CR>"; options.desc = "Open buffers"; }
      { mode = "n"; key = "<leader>bd"; action = "<cmd>bdelete<CR>"; options.desc = "Close buffer"; }
      { mode = "n"; key = "<C-h>"; action = "<C-w>h"; options.desc = "Window left"; }
      { mode = "n"; key = "<C-j>"; action = "<C-w>j"; options.desc = "Window down"; }
      { mode = "n"; key = "<C-k>"; action = "<C-w>k"; options.desc = "Window up"; }
      { mode = "n"; key = "<C-l>"; action = "<C-w>l"; options.desc = "Window right"; }
      { mode = "n"; key = "gd"; action = "<cmd>lua vim.lsp.buf.definition()<CR>"; options.desc = "Go to definition"; }
      { mode = "n"; key = "K"; action = "<cmd>lua vim.lsp.buf.hover()<CR>"; options.desc = "Symbol documentation"; }
      { mode = "n"; key = "<leader>ca"; action = "<cmd>lua vim.lsp.buf.code_action()<CR>"; options.desc = "Code Action"; }
      { mode = "n"; key = "<leader>cr"; action = "<cmd>lua vim.lsp.buf.rename()<CR>"; options.desc = "Rename symbol"; }
      { mode = "n"; key = "<leader>xx"; action = "<cmd>Trouble diagnostics toggle<CR>"; options.desc = "Diagnostics list (Trouble)"; }
      { mode = "n"; key = "<S-h>"; action = "<cmd>bprevious<CR>"; options.desc = "Previous buffer"; }
      { mode = "n"; key = "<S-l>"; action = "<cmd>bnext<CR>"; options.desc = "Next buffer"; }
      {
        mode = "n";
        key = "<leader>e";
        action = ":Neotree toggle<CR>";
        options.desc = "Toggle file tree";
      }
      {
        mode = "n";
        key = "<leader>ff";
        action = ":Telescope find_files<CR>";
        options.desc = "Find files";
      }
      {
        mode = "n";
        key = "<leader>fg";
        action = ":Telescope live_grep<CR>";
        options.desc = "Live grep";
      }
      {
        mode = "n";
        key = "-";
        action = "<CMD>Oil<CR>";
        options.desc = "Open parent directory in Oil";
      }
      {
        mode = "n";
        key = "[d";
        action = "<cmd>lua vim.diagnostic.goto_prev()<CR>";
        options.desc = "Previous diagnostic";
      }
      {
        mode = "n";
        key = "]d";
        action = "<cmd>lua vim.diagnostic.goto_next()<CR>";
        options.desc = "Next diagnostic";
      }
      {
        mode = "n";
        key = "<leader>gp";
        action = ":Gitsigns preview_hunk<CR>";
        options.desc = "Preview git hunk";
      }
      {
        mode = "n";
        key = "<leader>gr";
        action = ":Gitsigns reset_hunk<CR>";
        options.desc = "Reset git hunk";
      }
      {
        mode = [
          "n"
          "x"
          "o"
        ];
        key = "s";
        action = "<cmd>lua require('flash').jump()<cr>";
        options.desc = "Flash Jump";
      }
      {
        mode = [
          "n"
          "x"
          "o"
        ];
        key = "S";
        action = "<cmd>lua require('flash').treesitter()<cr>";
        options.desc = "Flash Treesitter";
      }

  ];
}

```

## `nixos/modules/programs/nixvim/lsp.nix`
```nix
# Language Server Protocol (LSP) servers configuration
{ ... }:
{
  programs.nixvim.plugins.lsp = {
        enable = true;
        servers = {
          nil_ls.enable = true;
          yamlls.enable = true;
          terraformls.enable = true;
          bashls.enable = true;
          dockerls.enable = true;
          gopls.enable = true;
        };
  };
}

```

## `nixos/modules/programs/nixvim/plugins.nix`
```nix
# Neovim plugins, UI components, and completion settings
{ ... }:
{
  programs.nixvim.plugins = {
      luasnip.enable = true;
      friendly-snippets.enable = true;
      lsp-format.enable = true;

      lualine = {
        enable = true;
        settings = {
          sections.lualine_c = [
            ""
            {
              __unkeyed-1 = "filename";
              symbols = {
                modified = "●";
                readonly = "  ";
                unnamed = "[No Name]";
                newfile = "[New]";
              };
            }
            "%="
          ];
          options = {
            globalstatus = true;
            section_separators = {
              left = "";
              right = "";
            };
            component_separators = {
              left = "";
              right = "";
            };
          };
        };
      };

      web-devicons.enable = true;

      noice = {
        enable = true;
        settings = {
          cmdline.view = "cmdline";
          presets.command_palette = false;
          lsp.override = {
            "vim.lsp.util.convert_input_to_markdown_lines" = true;
            "vim.lsp.util.stylize_markdown" = true;
          };
          presets = {
            bottom_search = true;
            long_message_to_split = true;
          };
          views.cmdline_popup = {
            position = {
              row = "110%";
              col = "50%";
            };
          };
        };
      };

      notify.enable = true;
      nui.enable = true;

      telescope.enable = true;
      treesitter.enable = true;

      neo-tree = {
        enable = true;
        settings.enable_git_status = true;
        settings.close_if_last_window = true;
      };

      oil = {
        enable = true;
        settings = {
          skip_confirm_for_simple_edits = true;
          view_options.show_hidden = true;
        };
      };

      flash = {
        enable = true;
        settings = {
          labels = "asdfghjklweruiovm";
          search.enabled = true;
        };
      };

      which-key = {
        enable = true;
        settings.spec = [
          { __unkeyed-1 = "<leader>c"; group = "Code"; }
          { __unkeyed-1 = "<leader>f"; group = "Find"; }
          { __unkeyed-1 = "<leader>g"; group = "Git"; }
          { __unkeyed-1 = "<leader>x"; group = "Diagnostics"; }
          { __unkeyed-1 = "<leader>b"; group = "Buffer"; }
        { __unkeyed-1 = "<leader>a"; group = "AI"; }
        ];
      };
      ts-comments.enable = true;

      nvim-autopairs.enable = true;
      indent-blankline.enable = true;
      trouble.enable = true;

      cmp = {
        enable = true;
        autoEnableSources = true;
        settings = {
          sources = [
            { name = "nvim_lsp"; }
            { name = "path"; }
            { name = "luasnip"; }
            { name = "buffer"; }
          ];
          mapping = {
            "<C-Space>" = "cmp.mapping.complete()";
            "<CR>" = "cmp.mapping.confirm({ select = true })";
            "<Tab>" = "cmp.mapping(cmp.mapping.select_next_item(), {'i', 's'})";
            "<S-Tab>" = "cmp.mapping(cmp.mapping.select_prev_item(), {'i', 's'})";
          };
        };
      };

      gitsigns = {
        enable = true;
        settings = {
          current_line_blame = true;
          signs = {
            add = {
              text = "▎";
            };
            change = {
              text = "▎";
            };
          };
        };
      };


    render-markdown = {
      enable = true;
      settings = {
        file_types = [ "markdown" "codecompanion" ];
      };
    };
  };
}

```

## `nixos/modules/programs/shell/default.nix`
```nix
{ config, pkgs, ... }:
{
  imports = [
    ./zsh.nix
    ./leader.nix
  ];
  programs.bash = {
    enable = true;
    vteIntegration = false;

    interactiveShellInit = ''
        export ATUIN_NOBIND="true"
        export STARSHIP_ASYNC="1"

        alias ssh="TERM=xterm-256color ssh"

      if grep -qv zsh /proc/$PPID/comm && [[ $SHLVL == 1 ]]; then
        SHELL=${pkgs.zsh}/bin/zsh
        exec ${pkgs.zsh}/bin/zsh
      fi

    '';
  };

  programs.bash.completion.enable = true;
  #  programs.bash.promptInit = ''
  #    PS1='\n [\e[1;34m]\w/[\e[0m]\n[\e[$(if [ $UID -eq 0 ]; then echo "1;31"; else echo "1;32"; fi)m] \$ [\e[0m]'
  #  '';

  programs.bash.loginShellInit = ''
    if [[ -z "$DISPLAY" && -z "$WAYLAND_DISPLAY" && "$(tty)" == "/dev/tty1" ]]; then
      exec dbus-run-session sway
    fi
  '';

  programs.starship = {
    enable = true;
    interactiveOnly = true;
    settings = {
      format = " \${env_var.STARSHIP_ERR_CODE}\${env_var.STARSHIP_WARN_CODE}\${env_var.STARSHIP_INT_CODE}\${env_var.STARSHIP_TIME}\${env_var.STARSHIP_FAST_ERR}\${env_var.STARSHIP_FAST_WARN}\${env_var.STARSHIP_FAST_INT}$line_break $username$hostname$directory$git_branch$git_status$nix_shell$direnv$container$python$golang$rust$terraform$kubernetes$jobs$line_break\${env_var.SHLVL_PREFIX}$character";
      add_newline = false;
      scan_timeout = 10;

      directory = {
      style = "bold cyan";
      truncate_to_repo = true;
      format = "[$path]($style)[$read_only]($read_only_style) ";
    };

      git_branch = {
        format = "on [$branch]($style) ";
        style = "bold magenta";
      };

      git_status = {
      format = "([$all_status$ahead_behind]($style) )";
      style = "bold red";
      conflicted = "=";
      ahead = "⇡\${count}";
      behind = "⇣\${count}";
      diverged = "⇕⇡\${ahead_count}⇣\${behind_count}";
      modified = "!";
      staged = "+";
      renamed = "»";
      deleted = "✘";
      untracked = "?";
      stashed = "$";
    };

      nix_shell = {
      symbol = "nix";
      format = "via [$symbol]($style) ";
      style = "bold blue";
    };

      direnv = {
        disabled = false;
        symbol = "direnv";
        format = "via [$symbol]($style) ";
        style = "bold yellow";
      };

      container = {
        symbol = "box";
        format = "via [$symbol [$name]]($style) ";
        style = "bold dimmed white";
      };

      python = {
        symbol = "py";
        detect_extensions = [];
        detect_files = [ "pyproject.toml" "requirements.txt" "Pipfile" "setup.py" ];
        format = "via [$symbol \${version}( ($virtualenv))]($style) ";
        style = "bold yellow";
      };

      golang = {
        symbol = "go";
        format = "via [$symbol \${version}]($style) ";
        style = "bold cyan";
      };

      rust = {
        symbol = "rs";
        format = "via [$symbol \${version}]($style) ";
        style = "bold red";
      };

      terraform = {
        symbol = "tf";
        format = "via [$symbol \${version}]($style) ";
        style = "bold purple";
      };

      kubernetes = {
        disabled = false;
        symbol = "k8s";
        detect_env_vars = [ "KUBECONFIG" "STARSHIP_K8S" ];
        format = "via [$symbol $context]($style) ";
        style = "bold blue";
      };

      jobs = {
      symbol = "+";
      style = "bold blue";
    };
      username = {
        style_user = "white bold";
        style_root = "red bold";
        format = "[$user ]($style)";
        disabled = false;
        show_always = false;
      };

      hostname = {
        ssh_only = true;
        format = "@[$hostname]($style) ";
        style = "green bold";
        disabled = false;
      };

      cmd_duration.disabled = true;

      env_var.STARSHIP_ERR_CODE = {
        variable = "STARSHIP_ERR_CODE";
        format = "[✗ ](bold #ea6962)[\\[](dimmed #ea6962)[$env_value](bold #ea6962)[\\]](dimmed #ea6962) ";
      };

      env_var.STARSHIP_WARN_CODE = {
        variable = "STARSHIP_WARN_CODE";
        format = "[! ](bold #e78a4e)[\\[](#e78a4e)[$env_value](bold #e78a4e)[\\]](#e78a4e) ";
      };

      env_var.STARSHIP_FAST_WARN = {
        variable = "STARSHIP_FAST_WARN";
        format = "[! ](bold #e78a4e)[\\[](#e78a4e)[$env_value](bold #e78a4e)[\\]](#e78a4e)\n";
      };

      env_var.STARSHIP_INT_CODE = {
        variable = "STARSHIP_INT_CODE";
        format = "[✖ ](bold #928374)[\\[](#928374)[$env_value](bold #928374)[\\]](#928374) ";
      };

      env_var.STARSHIP_FAST_INT = {
        variable = "STARSHIP_FAST_INT";
        format = "[✖ ](bold #928374)[\\[](#928374)[$env_value](bold #928374)[\\]](#928374)\n";
      };

      env_var.STARSHIP_TIME = {
        variable = "STARSHIP_TIME";
        format = "[∑ ](#928374)[$env_value](bold yellow)\n";
      };

      env_var.STARSHIP_FAST_ERR = {
        variable = "STARSHIP_FAST_ERR";
        format = "[✗ ](bold #ea6962)[\\[](dimmed #ea6962)[$env_value](bold #ea6962)[\\]](dimmed #ea6962)\n";
      };

      character = {
        success_symbol = "[↳](bold green)";
        error_symbol = "[↳](bold green)";
      };

      env_var.SHLVL_PREFIX = {
        variable = "SHLVL_PREFIX";
        default = " ";
        format = "[$env_value](bold blue)";
      };
    };
  };

  programs.fzf = {
    fuzzyCompletion = true;
    keybindings = true;
  };

  environment.variables = {
    FZF_DEFAULT_OPTS = "--color=bg+:#32302f,fg+:#d4be98,hl:#d8a657,hl+:#ea6962,pointer:#ea6962,info:#928374,prompt:#a9b665,marker:#a9b665";
    FZF_DEFAULT_COMMAND = "fd --type f --strip-cwd-prefix --hidden --follow --exclude .git --exclude .cache --exclude .local --exclude .mozilla --exclude .cargo --exclude .npm --exclude GNS3 --exclude node_modules --exclude .steam --exclude '.chrome-*'";
    FZF_CTRL_T_COMMAND = "fd --strip-cwd-prefix --hidden --follow --exclude .git --exclude .cache --exclude .local --exclude .mozilla --exclude .cargo --exclude .npm --exclude GNS3 --exclude node_modules --exclude .steam --exclude '.chrome-*' --exclude '*.tmp'";
    FZF_CTRL_T_OPTS = "--preview 'if [ ! -e {} ]; then echo Broken symlink; elif [ -d {} ]; then eza -1 --icons --color=always {}; elif file --mime-encoding -b {} | grep -qv binary; then bat -n --color=always --line-range :200 {}; else file -b {} && ls -lh {}; fi'";
    FZF_ALT_C_COMMAND = "fd --type d --strip-cwd-prefix --hidden --follow --exclude .git --exclude .cache --exclude .local --exclude .mozilla --exclude .cargo --exclude .npm --exclude GNS3 --exclude node_modules --exclude .steam --exclude '.chrome-*'";
    FZF_ALT_C_OPTS = "--preview 'eza -T -L 2 --icons --color=always {}'";
  };

  programs.atuin = {
    enable = true;
    enableBashIntegration = true;
    enableZshIntegration = false;
    settings = {
      auto_sync = true;
      update_check = false;
      search_mode = "fuzzy";
      filter_mode = "global";
      history_filter = [
        "(?s).*\\n.*"
        "^#"
        "^python3 -c"
      ];
    };
  };

  programs.direnv = {
    enable = true;
    nix-direnv.enable = true;
  };

  security.sudo.extraConfig = ''
    Defaults env_keep += "_SHELL_DEPTH"
  '';
}
```

## `nixos/modules/programs/shell/leader.nix`
```nix
{ ... }:
{
  programs.zsh.interactiveShellInit = ''
    # --- Лидер-префикс Ctrl+Space (как в tmux) ---
    _zleader() {
      local key
      local nl=$'\n'
      local menu="╭─ Ctrl+Space ────────────────────────────────────────────────────────╮''${nl}"
      menu+="│ Jobs : [z] fg        [j] list/fg     [k] kill                       │''${nl}"
      menu+="│ Git  : [s] status    [d] diff        [l] log    [b] branch  [m] mrg │''${nl}"
      menu+="│ Sys  : [n] nrs       [c] ~/.dotfiles [i] ip     [p] ports           │''${nl}"
      menu+="╰─────────────────────────────────────────────────────────────────────╯"

      zle -M "$menu"
      zle -R
      read -k 1 key || return
      zle -M ""
      zle -R

      case "$key" in
        z|я|Z|Я|$'\C-z'|' '|$'\0')
          if [[ -n $(jobs) ]]; then
            BUFFER="fg"
            zle accept-line
          else
            zle -M "Нет фоновых задач"
          fi
          ;;
        j|о|J|О)
          if [[ -z $(jobs) ]]; then
            zle -M "Нет фоновых задач"
            return
          fi
          local job_line
          job_line=$(jobs -l | fzf --height=30% --reverse --prompt="Jobs (Enter = fg) > ")
          if [[ -n "$job_line" ]]; then
            local job_id=$(echo "$job_line" | sed -E 's/^\[([0-9]+)\].*/%\1/')
            BUFFER="fg $job_id"
            zle accept-line
          fi
          zle reset-prompt
          ;;
        k|л|K|Л)
          if [[ -z $(jobs) ]]; then
            zle -M "Нет фоновых задач"
            return
          fi
          local job_line
          job_line=$(jobs -l | fzf --height=30% --reverse --prompt="Kill job > ")
          if [[ -n "$job_line" ]]; then
            local job_id=$(echo "$job_line" | sed -E 's/^\[([0-9]+)\].*/%\1/')
            BUFFER="kill $job_id"
            zle accept-line
          fi
          zle reset-prompt
          ;;
        s|ы|S|Ы) BUFFER="git status -sb"; zle accept-line ;;
        d|в|D|В) BUFFER="git diff"; zle accept-line ;;
        l|д|L|Д) BUFFER="git log --oneline --graph -n 10"; zle accept-line ;;
        b|и|B|И)
          local branch
          branch=$(git branch --all --format='%(refname:short)' 2>/dev/null | fzf --height=30% --reverse --prompt="Checkout branch > ")
          if [[ -n "$branch" ]]; then
            BUFFER="git checkout ''${branch#origin/}"
            zle accept-line
          fi
          zle reset-prompt
          ;;
        m|ь|M|Ь)
          BUFFER="git push origin refactor && git checkout main && git merge refactor && git push origin main && git checkout refactor"
          zle accept-line
          ;;
        n|т|N|Т) BUFFER="nrs"; zle accept-line ;;
        c|с|C|С) BUFFER="cd ~/.dotfiles"; zle accept-line ;;
        i|ш|I|Ш) BUFFER="ip -c -br a"; zle accept-line ;;
        p|з|P|З) BUFFER="ss -tulpn"; zle accept-line ;;
        '?') zle -M "$menu" ;;
        *) zle -M "Отменено" ;;
      esac
    }
    zle -N _zleader
    bindkey -M emacs '^@' _zleader
    bindkey -M viins '^@' _zleader
  '';
}

```

## `nixos/modules/programs/shell/zsh.nix`
```nix
{ pkgs, ... }:
{
  programs.zsh = {
    enable = true;
    enableCompletion = true;
    autosuggestions.enable = true;
    syntaxHighlighting = {
      enable = true;
      styles = {
        "command" = "fg=green,bold";
        "builtin" = "fg=green,bold";
        "alias" = "fg=green,bold";
        "function" = "fg=green,bold";
        "precommand" = "fg=yellow,bold";
        "single-hyphen-option" = "fg=cyan";
        "double-hyphen-option" = "fg=cyan";
        "single-quoted-argument" = "fg=yellow";
        "double-quoted-argument" = "fg=yellow";
        "path" = "fg=white";
        "unknown-token" = "fg=red";
      };
    };

    shellAliases = {
      lg = "lazygit";
      ls = "eza --icons --group-directories-first";
      ll = "eza -la --icons --group-directories-first --git";
      lt = "eza -T -L 2 --icons --group-directories-first";
      cat = "bat --paging=never";
      gs = "git status -sb";
      gd = "git diff";
      gp = "git push";
      gl = "git log --oneline --graph --decorate -n 15";
      nrs = "nh os switch -H thinkpad";
      nrb = "nh os build -H thinkpad";
      ssh = "TERM=xterm-256color ssh";
    };

    interactiveShellInit = ''
      zmodload zsh/datetime
      unset STARSHIP_ERR_CODE STARSHIP_TIME STARSHIP_FAST_ERR STARSHIP_INT_CODE STARSHIP_FAST_INT STARSHIP_WARN_CODE STARSHIP_FAST_WARN
    _timer_preexec() { _CMD_START=$EPOCHSECONDS; }
      export _SHELL_DEPTH=$(( ''${_SHELL_DEPTH:-0} + 1 ))
    _update_shlvl_prefix() {
      if [ "$_SHELL_DEPTH" -le 1 ]; then
        export SHLVL_PREFIX=" "
      elif [ "$_SHELL_DEPTH" -eq 2 ]; then
        export SHLVL_PREFIX=" ↳"
      else
        export SHLVL_PREFIX=" +$((_SHELL_DEPTH - 1)) "
      fi
    }
    _update_shlvl_prefix
    _timer_precmd() {
        local -a ps=($pipestatus)
      _update_shlvl_prefix
      local rc=$ps[-1]
      for code in $ps; do [[ $code -ne 0 ]] && rc=$code && break; done
        unset STARSHIP_ERR_CODE STARSHIP_TIME STARSHIP_FAST_ERR STARSHIP_INT_CODE STARSHIP_FAST_INT STARSHIP_WARN_CODE STARSHIP_FAST_WARN
        if [ -n "$_CMD_START" ]; then
          local diff=$(( EPOCHSECONDS - _CMD_START ))
      local time_str
      if [ "$diff" -ge 60 ]; then
        time_str="$(( diff / 60 ))m $(( diff % 60 ))s"
      else
        time_str="''${diff}s"
      fi
          local err_label="$rc"
          case $rc in
            1)   err_label="1:ERR" ;;
            2)   err_label="2:ARG" ;;
            126) err_label="126:PERM" ;;
            127) err_label="127:CMD?" ;;
            128) err_label="128:EXIT" ;;
            129) err_label="129:HUP" ;;
            130) err_label="130:INT" ;;
            131) err_label="131:QUIT" ;;
            134) err_label="134:ABRT" ;;
            137) err_label="137:KILL" ;;
            139) err_label="139:SEGV" ;;
            141) err_label="141:PIPE" ;;
            143) err_label="143:TERM" ;;
            255) err_label="255:SSH" ;;
          *)
            if [ "$rc" -ge 3 ] && [ "$rc" -le 125 ]; then
              local ename=$(errno "$rc" 2>/dev/null | awk '{print $1}')
              [ -n "$ename" ] && err_label="$rc:$ename"
            fi
            ;;
          esac

          case "$rc" in
            0)
              [ "$diff" -ge 2 ] && export STARSHIP_TIME="$time_str"
              ;;
            130|141|143|148)
              if [ "$diff" -ge 2 ]; then
                export STARSHIP_INT_CODE=$err_label
                export STARSHIP_TIME="$time_str"
              else
                export STARSHIP_FAST_INT=$err_label
              fi
              ;;
            2|126|127)
              if [ "$diff" -ge 2 ]; then
                export STARSHIP_WARN_CODE=$err_label
                export STARSHIP_TIME="$time_str"
              else
                export STARSHIP_FAST_WARN=$err_label
              fi
              ;;
            *)
              if [ "$diff" -ge 2 ]; then
                export STARSHIP_ERR_CODE=$err_label
                export STARSHIP_TIME="$time_str"
              else
                export STARSHIP_FAST_ERR=$err_label
              fi
              ;;
          esac
          unset _CMD_START
        fi
      }
      preexec_functions+=(_timer_preexec)
      precmd_functions=(_timer_precmd $precmd_functions)
                export STARSHIP_ASYNC="1"

                # 1. Принудительно включаем стандартный режим ввода (отключаем Vi-mode)
                bindkey -e

                # 2. Убираем задержку ожидания Esc и отключаем одиночный Esc как префикс
                KEYTIMEOUT=1
                bindkey -s '\e' ""

                # Atuin продолжает записывать историю из Zsh в общую базу, но не перехватывает Ctrl+R
                eval "$(atuin init zsh --disable-ctrl-r --disable-up-arrow)"

                # Кастомный виджет fzf для Ctrl+R, берущий общую историю из Atuin (в цветах Fish)
                atuin-fzf-history-widget() {
                  local selected
                  setopt localoptions noglobsubst noposixbuiltins pipefail no_aliases 2>/dev/null

                                  local atuin_cmd=(atuin)
        [ "$EUID" -eq 0 ] && atuin_cmd=(sudo -H -u user env -u XDG_DATA_HOME -u ATUIN_CONFIG_DIR -u ATUIN_DB_PATH ATUIN_SESSION="''${ATUIN_SESSION:-00000000000000000000000000000000}" atuin)
        selected=$("''${atuin_cmd[@]}" search --reverse --format $'{time}\t{command}' |
                    awk -F'\t' '{
                      if ($1 !~ /^[0-9]{4}-[0-9]{2}-[0-9]{2}/) next
                      cmd = $2
                      sub(/^[ \t]+/, "", cmd)
                      space = index(cmd, " ")
                      if (space > 0) {
                        first = substr(cmd, 1, space - 1)
                        rest  = substr(cmd, space)

                        # Если команда начинается с sudo/doas/env — красим префикс в жёлтый, а саму команду в зелёный
                        if (first == "sudo" || first == "doas" || first == "env") {
                          sub(/^[ \t]+/, "", rest)
                          sp2 = index(rest, " ")
                          if (sp2 > 0) {
                            real_cmd = substr(rest, 1, sp2 - 1)
                            args = substr(rest, sp2)
                            prefix = sprintf("\033[1;33m%s \033[1;32m%s\033[0;37m", first, real_cmd)
                          } else {
                            prefix = sprintf("\033[1;33m%s \033[1;32m%s\033[0m", first, rest)
                            args = ""
                          }
                        } else {
                          prefix = sprintf("\033[1;32m%s\033[0;37m", first)
                          args = rest
                        }

                        if (args != "") {
                          # 1. Флаги (-s, --flag) голубым (cyan)
                          gsub(/[[:space:]]--?[a-zA-Z0-9_-]+/, "\033[0;36m&\033[0;37m", args)
                          # 2. Строки в кавычках жёлтым
                          gsub(/"[^"]*"/, "\033[0;33m&\033[0;37m", args)
                          gsub(/\047[^\047]*\047/, "\033[0;33m&\033[0;37m", args)
                        }

                        printf "\033[38;5;246m%s\033[0m  %s%s\033[0m\n", $1, prefix, args
                      } else {
                        printf "\033[38;5;246m%s\033[0m  \033[1;32m%s\033[0m\n", $1, cmd
                      }
                    }' |
                    FZF_DEFAULT_OPTS="--ansi --height ''${FZF_TMUX_HEIGHT:-40%} $FZF_DEFAULT_OPTS --scheme=history --tiebreak=index --bind=ctrl-r:toggle-sort $FZF_CTRL_R_OPTS --query=''${(qqq)LBUFFER} +m" $(__fzfcmd))
                  local ret=$?
                  if [ -n "$selected" ]; then
                    # Отрезаем дату и время в начале строки (первые 21 символ) и вставляем чистую команду
                    LBUFFER="''${selected:21}"
                  fi
                  zle reset-prompt
                  return $ret
                }
                zle -N atuin-fzf-history-widget

                # Привязываем виджет и клавиши навигации после инициализации fzf
                _atuin_fzf_late_bind() {
                  bindkey '^r' atuin-fzf-history-widget
                  bindkey '^[OH' beginning-of-line
                  bindkey '^[OF' end-of-line
                  bindkey '^[[H' beginning-of-line
                  bindkey '^[[F' end-of-line
                  bindkey '^[[3~' delete-char
                  bindkey '^[[5~' history-beginning-search-backward
                  bindkey '^[[6~' history-beginning-search-forward
                  precmd_functions=(''${precmd_functions:#_atuin_fzf_late_bind})
                }
                precmd_functions+=(_atuin_fzf_late_bind)

                # 1. Включаем интерактивное меню выбора при нажатии Tab (как в Fish)
                zstyle ':completion:*' menu select
                zmodload zsh/complist

                # 2. Показывать подсказки и описания для команд/флагов, и группировать их
                zstyle ':completion:*' verbose yes
                zstyle ':completion:*:descriptions' format '[%d]'
                zstyle ':completion:*' group-name ""

                # 3. Умный поиск без учёта регистра при дополнении (например, down -> Downloads)
                zstyle ':completion:*' matcher-list 'm:{a-zA-Z}={A-Za-z}' 'r:|[._-]=* r:|=*' 'l:|=* r:|=*'

                # 4. Разрешаем Tab открывать меню дополнения даже в пустой строке (вместо вставки отступа)
                zstyle ':completion:*' insert-tab false

                  # Load fzf-tab (must come after compinit, before syntax-highlighting/autosuggestions)
            source ${pkgs.zsh-fzf-tab}/share/fzf-tab/fzf-tab.plugin.zsh

            # Use your Gruvbox FZF_DEFAULT_OPTS inside fzf-tab
            zstyle ':fzf-tab:*' use-fzf-default-opts yes

            # Disable default zsh menu sort when using git checkout
            zstyle ':completion:*:git-checkout:*' sort false

            # Live previews when tab-completing cd, nvim, cat, etc.
            zstyle ':fzf-tab:complete:cd:*' fzf-preview 'eza -1 --color=always $realpath'
            zstyle ':fzf-tab:complete:(nvim|vim|cat|bat):*' fzf-preview 'bat -n --color=always --line-range :200 $realpath 2>/dev/null || eza -1 --color=always $realpath'

          
            export NH_FLAKE="$HOME/.dotfiles/nixos"
            export NAVI_PATH="$HOME/.dotfiles/cheats"
            eval "$(${pkgs.navi}/bin/navi widget zsh)"
  
    command -v nix-your-shell >/dev/null && nix-your-shell zsh | source /dev/stdin
  '';
  };

}

```

## `nixos/modules/programs/virtualization.nix`
```nix
{
  config,
  pkgs,
  lib,
  ...
}:

let
  cfg = config.mySystem.virtualization;
in
{
  options.mySystem.virtualization.enable = lib.mkEnableOption "Virtualization and containers (Libvirt, Podman)";

  config = lib.mkIf cfg.enable {
    virtualisation.libvirtd = {
      enable = true;
      onShutdown = "suspend";
    };
    systemd.services.libvirtd.wantedBy = lib.mkForce [ ];
    systemd.services.systemd-machined.wantedBy = lib.mkForce [ ];
    programs.virt-manager.enable = true;

    virtualisation.podman = {
      enable = true;
      dockerCompat = true;
      defaultNetwork.settings.dns_enabled = true;
    };
    systemd.user.settings.Manager.DefaultDelegate = "yes";
    environment.etc."containers/containers.conf".text = lib.mkForce ''
      [engine]
      cgroup_manager = "cgroupfs"
      events_logger = "file"
    '';

    users.users.user.extraGroups = [
      "libvirtd"
      "kvm"
      "qemu-libvirtd"
      "podman"
    ];

    environment.systemPackages = with pkgs; [
      virt-viewer
      quickemu
      distrobox
    ];
  };
}

```

## `README.md`
```md
# NixOS Dotfiles (ThinkPad)

## Архитектура репозитория

<!-- AUTO:TREE -->
```text
.dotfiles/
└── .gitignore
└── AI.md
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
│   ├── clipse/
│   │   └── config.json
│   │   └── custom_theme.json
│   ├── foot/
│   │   └── foot.ini
│   ├── kitty/
│   │   └── current-theme.conf
│   │   └── kitty.conf
│   ├── mpv/
│   │   └── input.conf
│   │   └── mpv.conf
│   │   ├── script-opts/
│   │   │   ├── torque-progressbar/
│   │   │   │   └── main.conf
│   │   ├── scripts/
│   │   │   └── mpv-i3-floating-centered.lua
│   │   │   └── mpv-i3-floating-centered.lua.orig
│   │   │   └── osd_clock.lua
│   │   │   └── progressbar.lua
│   ├── niri/
│   │   └── config.kdl
│   ├── sway/
│   │   └── config
│   │   └── outputs
│   │   └── workspaces
│   ├── waybar/
│   │   └── config
│   │   └── style.css
│   ├── yazi/
│   │   └── yazi.toml
├── docs/
│   ├── arch/
│   │   └── desktop.md
│   │   └── shell.md
│   │   └── thinkpad.md
│   └── context.md
│   └── handoff.md
│   ├── prompts/
│   │   └── code.md
│   │   └── default.md
│   │   └── git.md
│   │   └── nix.md
│   │   └── sum.md
│   └── todo.md
├── nixos/
│   └── flake.lock
│   └── flake.nix
│   ├── hosts/
│   │   ├── thinkpad/
│   │   │   └── boot.nix
│   │   │   └── default.nix
│   │   │   └── hardware.nix
│   │   │   ├── scripts/
│   │   │   │   └── thinkpad-led-daemon.py
│   │   │   │   └── watts-step.sh
│   │   │   └── thinkpad.nix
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
│   └── pre-commit
│   └── sync-docs.py
```
<!-- /AUTO:TREE -->

## Команды управления (`nh` / `nix`)

Переменная `NH_FLAKE="$HOME/.dotfiles/nixos"` экспортирована в Zsh, поэтому путь к флейку указывать не требуется:

```bash
# Применить конфигурацию системы
nh os switch -H thinkpad

# Собрать конфигурацию без активации (тестовая сборка)
nh os build -H thinkpad

# Обновить все входы flake.lock и пересобрать систему
nh os switch --update -H thinkpad

# Обновить только один конкретный input в flake.lock (например, nixpkgs или nixvim)
nix flake update nixpkgs --flake ~/.dotfiles/nixos

# Развёртывание на чистой системе (без установленного nh)
sudo nixos-rebuild switch --flake ~/.dotfiles/nixos#thinkpad

# Проверить синтаксис и оценку флейка без сборки
nix flake check ~/.dotfiles/nixos --no-build

# Посмотреть список всех поколений системы
nh os info

# Сравнить изменения пакетов между текущей системой и тестовой сборкой (result)
nvd diff /run/current-system result

# Очистить старые поколения (оставить последние 3) и запустить сборку мусора
nh clean all --keep 3
```

```

## `scripts/build-dump.sh`
```sh
#!/usr/bin/env bash
set -euo pipefail

OUT="docs/system-dump.md"
mkdir -p "$(dirname "$OUT")"

{
  echo "# System Configuration Dump"
  echo ""
  echo "> Auto-generated on commit. Contains tracked repository files."
  echo ""
  echo "## Repository Tree"
  echo '```text'
  git ls-files | sort
  echo '```'
  echo ""

  git ls-files | grep -Ev '(^|/)flake\.lock$|^docs/system-dump\.md$' | sort | while IFS= read -r file; do
    [ -f "$file" ] || continue
    ext="${file##*.}"
    [ "$ext" = "$file" ] && ext="text"
    echo "## \`$file\`"
    echo "\`\`\`$ext"
    cat "$file"
    echo ""
    echo "\`\`\`"
    echo ""
  done
} > "$OUT"

```

## `scripts/pre-commit`
```text
#!/usr/bin/env bash
set -e
python3 ./scripts/sync-docs.py
./scripts/build-dump.sh
git add README.md docs/context.md docs/system-dump.md

```

## `scripts/sync-docs.py`
```py
#!/usr/bin/env python3
from pathlib import Path
import re
import subprocess

def replace_marker(file_path: Path, marker: str, new_body: str) -> None:
    if not file_path.exists():
        return
    text = file_path.read_text()
    pattern = re.compile(rf"(<!-- AUTO:{marker} -->\n).*?(<!-- /AUTO:{marker} -->)", re.DOTALL)
    updated, count = pattern.subn(rf"\1{new_body}\n\2", text, count=1)
    if count == 1 and updated != text:
        file_path.write_text(updated)

# 1. Собираем актуальное дерево из git ls-files
files = subprocess.check_output(["git", "ls-files"], text=True).splitlines()
files = sorted(f for f in files if f != "docs/system-dump.md")

tree_lines = [".dotfiles/"]
dirs_seen = set()
for f in files:
    parts = f.split("/")
    for i in range(1, len(parts)):
        d = "/".join(parts[:i])
        if d not in dirs_seen:
            dirs_seen.add(d)
            indent = "│   " * (i - 1)
            tree_lines.append(f"{indent}├── {parts[i-1]}/")
    indent = "│   " * (len(parts) - 1)
    tree_lines.append(f"{indent}└── {parts[-1]}")

tree_block = "```text\n" + "\n".join(tree_lines) + "\n```"
replace_marker(Path("README.md"), "TREE", tree_block)

# 2. Парсим алиасы из zsh.nix и ai.nix
alias_lines = []
for src in [Path("nixos/modules/programs/shell/zsh.nix"), Path("nixos/modules/programs/ai.nix")]:
    if not src.exists():
        continue
    content = src.read_text()
    # Nix shellAliases: name = "cmd";
    for m in re.finditer(r'^\s+([a-zA-Z0-9_-]+)\s*=\s*"([^"]+)";', content, re.MULTILINE):
        if m.group(1) in {"lg", "ls", "ll", "lt", "cat", "gs", "gd", "gp", "gl", "nrs", "nrb", "ssh"}:
            alias_lines.append(f"- `{m.group(1)}` -> `{m.group(2)}`")
    # Zsh aliases: alias name='cmd'
    for m in re.finditer(r"^\s+alias\s+([a-zA-Z0-9_-]+)='([^']+)'", content, re.MULTILINE):
        alias_lines.append(f"- `{m.group(1)}` -> `{m.group(2)}`")

alias_lines.append("- `watts` -> live RAPL power draw monitor (`viddy` + `watts-step.sh`)")
alias_lines.append("- `ai-on` / `ai-off` -> start/stop user `llama-server`")
replace_marker(Path("docs/context.md"), "ALIASES", "\n".join(alias_lines))

# 3. Сканируем опции mySystem.*
opt_lines = []
for nix_file in sorted(Path("nixos").rglob("*.nix")):
    txt = nix_file.read_text()
    for m in re.finditer(r"options\.(mySystem\.[a-zA-Z0-9_.]+)", txt):
        opt_lines.append(f"- `{m.group(1)}` (`{nix_file}`)")

if opt_lines:
    replace_marker(Path("docs/context.md"), "OPTIONS", "\n".join(sorted(set(opt_lines))))

```


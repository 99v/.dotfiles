# NixOS Dotfiles (ThinkPad)

## Архитектура репозитория

```text
.dotfiles/
├── AI.md                       # Документация по локальному AI-стеку (Zsh + Neovim)
├── cheats/                     # Интерактивные шпаргалки (navi)
├── docs/                       # База знаний для LLM, роли промптов, архитектура и TODO
│   ├── arch/                   # Детальные справки (shell.md, thinkpad.md, desktop.md)
│   ├── prompts/                # Шаблоны ролей для ai (-n, -s, -g, -c, -p)
│   ├── context.md              # Компактный паспорт системы для локальной модели
│   ├── system-dump.md          # Автогенерируемый при коммите слепок репозитория
│   └── todo.md                 # Роадмап и бэклог развития конфигурации
├── scripts/
│   └── build-dump.sh           # Скрипт сборки docs/system-dump.md
└── nixos/
    ├── flake.nix               # Входы (nixpkgs, nixvim, vortix, stream-tube) и outputs
    ├── flake.lock              # Зафиксированные версии зависимостей
    ├── hosts/thinkpad/         # Железо, ядро, TLP, undervolt, thinkfan и LED-демон
    └── modules/
        ├── core/               # locale, networking, nix/lix, users
        ├── desktop/            # wayland (Sway/Niri/Hyprland), pipewire/mpd, fonts
        ├── packages/           # cli, dev, gui
        └── programs/           # ai, kanata, net-lab, nixvim, shell, virtualization
```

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

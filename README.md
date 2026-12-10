# NixOS Dotfiles (ThinkPad)

## Архитектура репозитория

```text
.dotfiles/
├── cheats/                     # Интерактивные шпаргалки (navi)
│   ├── git.cheat               # Ветки, origin, stash и откаты
│   ├── net.cheat               # nftables, ss, tcpdump, termshark, iperf3
│   ├── nixos.cheat             # Сборка, обновление флейка, поиск пакетов и gc
│   ├── system.cheat            # networkctl, iwctl, kanata, логи и питание
│   └── virt.cheat              # Podman, Distrobox и Libvirt/virsh
└── nixos/
    ├── flake.nix               # Входы (nixpkgs, nixvim, kanata, etc.) и outputs
    ├── flake.lock              # Зафиксированные версии зависимостей
    ├── hosts/
    │   └── thinkpad/           # Конфигурация конкретного железа
    │       ├── default.nix     # Точка входа хоста
    │       ├── boot.nix        # Ядро, загрузчик systemd-boot, ZRAM и earlyoom
    │       ├── hardware.nix    # Файловые системы и аппаратные модули
    │       ├── thinkpad.nix    # Питание, TLP/throttled и трекпоинт
    │       └── scripts/        # ru-led-indicator.sh и watts-step.sh
    └── modules/
        ├── default.nix         # Агрегатор системных модулей
        ├── core/               # Базовая система
        │   ├── locale.nix      # Локаль, раскладки и часовой пояс
        │   ├── networking.nix  # systemd-networkd, iwd, resolved, nftables
        │   ├── nix.nix         # Настройки Nix/Lix, оверлеи и nix-ld
        │   └── users.nix       # Пользователь и точечные правила sudo NOPASSWD
        ├── desktop/            # Графическая подсистема
        │   ├── audio.nix       # PipeWire и MPD (прямой вывод ALSA)
        │   ├── fonts.nix       # Системные, моноширинные и растровые шрифты
        │   └── wayland.nix     # Sway, Hyprland, Niri, XDG-порталы и курсоры
        ├── packages/           # Наборы пакетов по назначению
        │   ├── cli.nix         # Современные CLI-утилиты (eza, bat, fd, rg, etc.)
        │   ├── dev.nix         # Инструменты разработки и Python-окружение
        │   └── gui.nix         # Графические приложения и утилиты Wayland
        └── programs/           # Декларативная настройка программ
            ├── kanata/         # Ремаппинг клавиатуры на уровне evdev
            ├── shell/          # Zsh, Bash, Starship, Atuin, fzf и navi
            ├── net-lab.nix     # Сетевые лаборатории (GNS3, Wireshark, tcpdump)
            ├── nixvim.nix      # Neovim на базе NixVim (LSP, Telescope, Treesitter)
            └── virtualization.nix # Libvirt/KVM, Podman и Distrobox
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

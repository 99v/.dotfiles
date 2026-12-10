# .dotfiles (NixOS)

Модульная конфигурация **NixOS (Flakes)** для ноутбука ThinkPad, построенная с использованием [Lix](https://lix.systems), [Nixvim](https://github.com) и Wayland-окружения (Sway / Niri / Hyprland).

## Структура репозитория

```text
.dotfiles/
├── cheats/                  # Интерактивные шпаргалки для navi
│   ├── git.cheat
│   ├── nixos.cheat
│   └── system.cheat
└── nixos/
    ├── flake.nix            # Точка входа Flake и внешние зависимости
    ├── flake.lock           # Зафиксированные ревизии входов
    ├── hosts/
    │   └── thinkpad/        # Конфигурация конкретного хоста
    │       ├── default.nix  # Профиль хоста и включение фича-модулей
    │       ├── boot.nix     # Загрузчик systemd-boot, ZRAM, swapfile, earlyoom
    │       ├── hardware.nix # Разметка дисков и базовые модули ядра
    │       └── thinkpad.nix # TLP, undervolt, thinkfan, i915, Bluetooth, libinput
    └── modules/
        ├── default.nix      # Агрегатор всех системных модулей
        ├── core/            # Базовая система
        │   ├── locale.nix   # Часовой пояс, раскладка и локали
        │   ├── networking.nix # systemd-networkd, iwd, nftables firewall, SSH
        │   ├── nix.nix      # Настройки Lix/Nix, оверлеи и nix-ld
        │   └── users.nix    # Пользователь, группы и правила sudo
        ├── desktop/         # Графика и мультимедиа
        │   ├── audio.nix    # PipeWire (low-latency + JACK), MPD + FIFO
        │   ├── fonts.nix    # Шрифты (Nerd Fonts, bitmap) и fontconfig
        │   └── wayland.nix  # Композиторы, XDG Portals, курсоры, autologin
        ├── packages/        # Списки пакетов по назначению
        │   ├── cli.nix      # Консольные утилиты (yazi, zellij, btop, nh, navi и др.)
        │   ├── dev.nix      # Инструменты разработки, LSP и форматтеры
        │   └── gui.nix      # Графические приложения, браузеры, медиа и CAD
        └── programs/        # Настроенные программы и сервисы
            ├── kanata/      # Переназначение клавиш на уровне ввода (Home Row / слои)
            │   ├── default.nix
            │   └── kanata.kbd
            ├── net-lab.nix  # Сетевая лаборатория (GNS3, Dynamips, VPCS, Wireshark)
            ├── nixvim.nix   # Декларативный Neovim (Catppuccin, LSP, Telescope, Oil, Flash)
            ├── shell/       # Оболочки и окружение терминала
            │   ├── default.nix # Bash, Starship, Atuin, fzf
            │   └── zsh.nix  # Zsh, fzf-tab, подсветка синтаксиса, виджеты истории
            └── virtualization.nix # Libvirt/KVM, virt-manager, Podman, Distrobox
```

## Ключевые особенности

* **Ядро и пакетный менеджер:** Используется альтернативная реализация `Lix` и актуальное ядро `linuxPackages_latest`.
* **Оптимизация ThinkPad:** Настроены профили энергосбережения `TLP`, андервольтинг CPU/GPU, управление кулером через `thinkfan` (`tpacpi`), глубокий сон (`mem_sleep_default=deep`), а также связка `zram` + `swapfile` под контролем `earlyoom`.
* **Сеть и лаборатория:** Сетевой стек работает без NetworkManager на связке `systemd-networkd` + `iwd` + `systemd-resolved` и фаерволе `nftables`. Модуль `netLab` разворачивает сервер `GNS3` и настраивает `Wireshark` для захвата трафика без прав `root`.
* **Терминал и клавиатура:** Низкоуровневый ремаппинг клавиатуры через `kanata` (слои навигации и numpad), интерактивная история команд `atuin` + `fzf` в Zsh и шпаргалки `navi` по `Ctrl+G`.

## Основные команды

```bash
# Применить конфигурацию (через nh с прогресс-баром nom)
nh os switch -H thinkpad

# Применить конфигурацию с выводом объёмов загрузки
nh os switch -H thinkpad --no-nom

# Обновить зависимости (flake.lock) и пересобрать систему
nh os switch --update -H thinkpad

# Очистить старые поколения и мусор в /nix/store (оставить последние 3)
nh clean all --keep 3 --keep-since 7d

# Проверить граф зависимостей текущей системы
nix-tree /run/current-system
```

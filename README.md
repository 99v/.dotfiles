# NixOS Dotfiles (ThinkPad)

## Хосты

| Хост | Модель |
| :--- | :--- |
| **`thin`** | ThinkPad X390 |
| **`fat`** | ThinkPad P14s Gen 5 (AMD) |

## Архитектура репозитория

<!-- AUTO:TREE -->
<details>
<summary><b>Полное дерево файлов репозитория (нажмите, чтобы развернуть)</b></summary>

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
│   └── learn-net.md
│   ├── prompts/
│   │   └── code.md
│   │   └── default.md
│   │   └── git.md
│   │   └── nix.md
│   │   └── sum.md
│   └── runtime-thin-dump.md
│   └── system-dump.md
│   └── todo.md
│   └── tools.md
│   ├── wallpaper/
│   │   └── PROMPT.md
│   │   └── art_cmb.go
│   │   └── art_gw150914.go
│   │   └── art_m87.go
│   │   └── art_magnetar.go
│   │   └── art_pulsar_hud.go
│   │   └── art_voyager.go
├── nixos/
│   └── flake.lock
│   └── flake.nix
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
│   ├── __pycache__/
│   │   └── tp-tui-v2.cpython-312.pyc
│   │   └── tp-tui.cpython-312.pyc
│   └── build-dump.sh
│   └── build-runtime.sh
│   └── pre-commit
│   └── sync-docs.py
│   └── tp-tui.py
```

</details>
<!-- /AUTO:TREE -->

## Команды управления (`nh` / `nix`)

Переменная `NH_FLAKE="$HOME/.dotfiles/nixos"` экспортирована в Zsh, поэтому путь к флейку указывать не требуется:

```bash
# Применить конфигурацию системы
nh os switch -H $(hostname)

# Собрать конфигурацию без активации (тестовая сборка)
nh os build -H $(hostname)

# Обновить все входы flake.lock и пересобрать систему
nh os switch --update -H $(hostname)

# Обновить только один конкретный input в flake.lock (например, nixpkgs или nixvim)
nix flake update nixpkgs --flake ~/.dotfiles/nixos

# Развёртывание на чистой системе (без установленного nh)
sudo nixos-rebuild switch --flake ~/.dotfiles/nixos#fat  # или #thin

# Проверить синтаксис и оценку флейка без сборки
nix flake check ~/.dotfiles/nixos --no-build

# Посмотреть список всех поколений системы
nh os info

# Сравнить изменения пакетов между текущей системой и тестовой сборкой (result)
nvd diff /run/current-system result

# Очистить старые поколения (оставить последние 3) и запустить сборку мусора
nh clean all --keep 3
```

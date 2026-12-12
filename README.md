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
│   │   └── settings.ini
│   ├── gtk-4.0/
│   │   └── settings.ini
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
│   ├── sway/
│   │   └── config
│   │   └── outputs
│   ├── waybar/
│   │   └── config
│   │   ├── scripts/
│   │   │   └── audio-tooltip.py
│   │   │   └── bat-tooltip.py
│   │   │   └── cpu-tooltip.py
│   │   │   └── mem-tooltip.py
│   │   │   └── net-tooltip.py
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
│   └── system-dump.md
│   └── todo.md
│   └── tools.md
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

# NixOS System Context (for Local LLM)

## 1. Environment & Stack
- **OS:** NixOS (`nixos-unstable`), `x86_64-linux`, Flakes + Lix (`nix.package = pkgs.lixPackageSets.stable.lix`).
- **Architecture:** Pure system-level declarative NixOS modules. **No Home Manager** is used.
- **Hosts:** ThinkPad X390 (`#thin`) & P14s Gen 5 AMD (`#fat`), kernel `linuxPackages_latest`, `systemd-networkd` + `iwd` + `nftables`.
- **Desktop:** Wayland (`Sway` primary on tty1, `Niri`, `Hyprland`), `PipeWire`, `MPD`, `Kanata` (evdev key remapping).
- **Shell & Editor:** `Zsh` + `Starship` + `Atuin` (fzf Ctrl+R) + `direnv` (`nix-direnv`) + `navi` + `NixVim` (`Catppuccin Mocha`).
- **Local AI:** `llama-server` on `127.0.0.1:8080` (`Qwen2.5-Coder-7B` (`thin`, `-c 4096`) / `14B` (`fat`, `-c 16384`)).

## 2. Repository Structure (`~/.dotfiles`)
- `nixos/flake.nix` — Flake inputs (`nixpkgs`, `nixvim`, `vortix`, `stream-tube`) and `thinkpad` host output.
- `nixos/hosts/` — Shared laptop profile (`common-laptop.nix`), host configs (`thin/`, `fat/`), and `scripts/`.
- `nixos/modules/core/` — `locale.nix`, `networking.nix`, `nix.nix`, `users.nix` (user: `user`, declarative `programs.git` + `delta`, host-aware `linkDotfiles`).
- `nixos/modules/desktop/` — `audio.nix`, `fonts.nix`, `wayland.nix`.
- `nixos/modules/packages/` — `cli.nix`, `dev.nix`, `gui.nix`.
- `nixos/modules/programs/shell/` — `default.nix` (Starship, fzf, Atuin, direnv), `zsh.nix` (aliases, prompt timer/exit codes), `leader.nix` (`Ctrl+Space` menu).
- `nixos/modules/programs/nixvim/` — `default.nix`, `plugins.nix`, `lsp.nix`, `keymaps.nix`.
- `nixos/modules/programs/` — `ai.nix` (`mySystem.ai`), `kanata/`, `net-lab.nix` (`mySystem.netLab`), `virtualization.nix` (`mySystem.virtualization`).
- `config/` — Shared user dotfiles symlinked to `~/.config` + per-host overlays in `config/hosts/{thin,fat}/`.
- `cheats/` — `navi` cheat sheets (`ai`, `files`, `git`, `net`, `nixos`, `ssh-crypto`, `system`, `virt`).
- `docs/arch/` — Detailed subsystem docs (`shell.md`, `thinkpad.md`, `desktop.md`).
- `docs/runtime-thin-dump.md` — On-demand live system snapshot (`sys-snap` -> `scripts/build-runtime.sh`).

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
- `nrs` -> `nh os switch -H $(hostname)`
- `nrb` -> `nh os build -H $(hostname)`
- `ssh` -> `TERM=xterm-256color ssh`
- `ais` -> `ai -s`
- `ain` -> `ai -n`
- `aig` -> `ai -g`
- `aic` -> `ai -c`
- `aip` -> `ai -p`
- `ai-on` -> `systemctl --user start llama-server && pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true`
- `ai-off` -> `systemctl --user stop llama-server && pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true`
- `watts` -> live RAPL power draw monitor (`viddy` + `watts-step.sh`)
- `ai-on` / `ai-off` -> start/stop user `llama-server`
<!-- /AUTO:ALIASES -->

## 3.5. Custom Module Options (`mySystem.*`)
<!-- AUTO:OPTIONS -->
- `mySystem.ai` (`nixos/modules/programs/ai.nix`)
- `mySystem.kanata` (`nixos/modules/programs/kanata/default.nix`)
- `mySystem.netLab.enable` (`nixos/modules/programs/net-lab.nix`)
- `mySystem.user` (`nixos/modules/core/users.nix`)
- `mySystem.virtualization.enable` (`nixos/modules/programs/virtualization.nix`)
<!-- /AUTO:OPTIONS -->

## 4. Strict Rules for Assistant Responses
1. **No Home Manager / Imperative Installs:** Never suggest `home.packages`, `pip install`, `npm i -g`, or `nix-env`. Rely on standard Python or global system tools when sufficient; generate `flake.nix` + `.envrc` (`use flake`) only for isolated projects with specialized dependencies.
2. **Starship ASCII Only:** Do not use Nerd Font icons in Starship config; use plain ASCII/Unicode symbols (`nix`, `direnv`, `py`, `go`, `rs`, `tf`, `k8s`).
3. **Commit Format:** Always use Conventional Commits: `<type>(<scope>): <description>` (e.g., `feat(shell): ...`, `fix(thinkpad): ...`).
4. **Conciseness:** Output exact commands or Nix snippets first without boilerplate explanations.
5. **URL Splitting in Snippets:** Never write full URLs (`https://...`) as single literals inside code snippets; split domain/path into concatenated string parts (`"https://" + "sub." + "domain.tld" + "/path"`) so web filters do not mangle URLs.

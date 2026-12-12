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
- `nrs` -> `nh os switch -H thinkpad` (apply NixOS config; `NH_FLAKE="$HOME/.dotfiles/nixos"`).
- `nrb` -> `nh os build -H thinkpad` (test build).
- `gs` / `gd` / `gp` / `gl` / `lg` -> git shortcuts & `lazygit`.
- `watts` -> live RAPL power draw monitor (`viddy` + `watts-step.sh`).
- `ai-on` / `ai-off` -> start/stop user `llama-server` to free ~2.2+ GB RAM.

## 4. Strict Rules for Assistant Responses
1. **No Home Manager / Imperative Installs:** Never suggest `home.packages`, `pip install`, `npm i -g`, or `nix-env`. For project dependencies, provide a `flake.nix` + `.envrc` (`use flake`).
2. **Starship ASCII Only:** Do not use Nerd Font icons in Starship config; use plain ASCII/Unicode symbols (`nix`, `direnv`, `py`, `go`, `rs`, `tf`, `k8s`).
3. **Commit Format:** Always use Conventional Commits: `<type>(<scope>): <description>` (e.g., `feat(shell): ...`, `fix(thinkpad): ...`).
4. **Conciseness:** Output exact commands or Nix snippets first without boilerplate explanations.

# Project Context & Rules (`~/.dotfiles`)

> Declarative NixOS configuration (`nixos-unstable`, Flakes + Lix, **No Home Manager**) for `thin` (ThinkPad X390 Intel) and `fat` (ThinkPad P14s Gen 5 AMD).

## 1. Two-Host Topology & Placement Rules
- **`thin`** (`nixos/hosts/thin/default.nix`): ThinkPad X390 (Intel i5/i7, `i915`, `undervolt`, `trackpoint-smooth`, `llama-server` 7B `-c 8192`, TB4 `10.100.0.2/30`).
- **`fat`** (`nixos/hosts/fat/default.nix`): ThinkPad P14s Gen 5 AMD (Ryzen 7 PRO 8840HS + Radeon 780M, `amd_pstate=active`, `rocm`/`vulkan`, `steam`/`gamemode`, `llama-server` 14B `-c 16384`, TB4 `10.100.0.1/30`).
- **Placement Rule:** Put all shared laptop logic in `nixos/hosts/common-laptop.nix`; keep hardware, thermal, GPU, and host-specific IP rules strictly in `nixos/hosts/{thin,fat}/default.nix`.

## 2. Strict Architectural Guardrails
- **No Home Manager / Imperative Installs:** Never suggest `home.packages`, `pip install`, `npm i -g`, or `nix-env`. Use system NixOS modules (`nixos/modules/*`), `nixos/hosts/*`, or isolated `flake.nix` + `.envrc` in `~/ai/projects/*`.
- **Flake Git-Index Rule:** Nix/Lix Flakes only see files tracked by Git — always `git add` new files before running `nh os build` (`nrb`) or `nh os switch` (`nrs`).
- **Safe Verification:** Validate Nix changes via `nh os build -H $(hostname)` (`nrb`) before switching (`nrs`). Never touch `hardware.nix` without explicit confirmation.
- **Python Patching Guard (`assert`):** When modifying existing files via `python3 -c`, always verify the target anchor with `assert old_block in text` before writing, and avoid unrelated refactoring.
- **Starship ASCII Only:** Use plain ASCII/Unicode in `nixos/modules/programs/shell/default.nix` (no Nerd Font glyphs).
- **URL Splitting:** Never write full `https://...` literals inside code snippets; split domain/path into concatenated parts.

## 3. Anti-Hallucination Nixpkgs Options (`nixos-unstable`)
- **Graphics (replaces `hardware.opengl`):** `hardware.graphics.enable = true;`, `hardware.graphics.enable32Bit = true;`, `hardware.graphics.extraPackages = [ ... ];`
- **Display Manager (`ly`):** `services.displayManager.ly.enable = true;`
- **Input (`libinput`):** `services.libinput.enable = true;`, `services.libinput.mouse.*`, `services.libinput.touchpad.additionalOptions`
- **Power / TLP:** `services.tlp.enable = true;`, `services.power-profiles-daemon.enable = false;`

## 4. Fast Reload Map (No Reboot Required)
- `config/*` -> symlinked to `~/.config/*` via `userActivationScripts.linkDotfiles`:
  - Reload `sway`: `Mod+Shift+c` (or `swaymsg reload`)
  - Reload `waybar`: `pkill -SIGUSR2 -x .waybar-wrapped`
  - Signal custom Waybar modules: `pkill -RTMIN+12 -x .waybar-wrapped`
- `docs/context.md` -> full list of custom `mySystem.*` options and Zsh/AI aliases.
- `docs/arch/{desktop,shell,thinkpad}.md` -> deep subsystem docs.
- `docs/hardware-map.md` -> hardware device paths, interfaces, and thermals for `thin` & `fat`.
- `docs/todo.md` -> **BACKLOG ONLY** (never treat `[ ]` items as implemented code).

## 5. Commit Style
- Conventional Commits: `<type>(<scope>): <description>` (e.g., `feat(shell): ...`, `fix(thinkpad): ...`, `refactor(niri): ...`).

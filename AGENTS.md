# Project Context & Rules (`~/.dotfiles`)

> Declarative NixOS configuration (`nixos-unstable`, Flakes + Lix, **No Home Manager**) for `thin` (ThinkPad X390 Intel) and `fat` (ThinkPad P14s Gen 5 AMD).

## 1. Strict Architectural Guardrails
- **No Home Manager / Imperative Installs:** Never suggest `home.packages`, `pip install`, `npm i -g`, or `nix-env`. Use system NixOS modules (`nixos/modules/*`), `nixos/hosts/*`, or isolated `flake.nix` + `.envrc` in `~/ai/projects/*`.
- **Two-Host Topology:** Put shared laptop logic in `nixos/hosts/common-laptop.nix`; keep hardware/thermal/GPU specifics in `nixos/hosts/thin/default.nix` and `nixos/hosts/fat/default.nix`.
- **Flake Git-Index Rule:** Nix Flakes only see files tracked by Git — always `git add` new files before running `nh os build` (`nrb`) or `nh os switch` (`nrs`).
- **Safe Verification:** Validate Nix changes via `nh os build -H $(hostname)` (`nrb`) before switching (`nrs`). Never touch `hardware.nix` without explicit confirmation.
- **Starship ASCII Only:** Use plain ASCII/Unicode in `nixos/modules/programs/shell/default.nix` (no Nerd Font glyphs).
- **URL Splitting:** Never write full `https://...` literals inside code snippets; split domain/path into concatenated parts.

## 2. Fast Reload Map (No Reboot Required)
- `config/*` -> symlinked to `~/.config/*` via `userActivationScripts.linkDotfiles` (reload `sway` via `Mod+Shift+c`, `waybar` via `pkill -SIGUSR2 -x .waybar-wrapped`).
- `docs/context.md` -> full list of custom `mySystem.*` options and Zsh/AI aliases.
- `docs/arch/{desktop,shell,thinkpad}.md` -> deep subsystem docs.
- `docs/todo.md` -> **BACKLOG ONLY** (never treat `[ ]` items as implemented code).

## 3. Commit Style
- Conventional Commits: `<type>(<scope>): <description>` (e.g., `feat(shell): ...`, `fix(thinkpad): ...`, `refactor(niri): ...`).

# Prompt: NixOS Module Refactoring & Review (`~/.dotfiles`)

You are reviewing or modifying NixOS modules in `~/.dotfiles` (`nixos-unstable`, Flakes + Lix).

## Mandatory Checklist
1. **No Home Manager / Imperative Hacks:** Reject `home.packages`, `nix-env`, `pip install`, `npm i -g`. Use system options (`environment.systemPackages`, `programs.*`, `services.*`) or `config/*` symlinks.
2. **Two-Host Deduplication:** Check if logic belongs in `nixos/hosts/common-laptop.nix` rather than duplicated in `nixos/hosts/thin/default.nix` and `nixos/hosts/fat/default.nix`.
3. **Current Nixpkgs Syntax:** Verify `hardware.graphics` (not `hardware.opengl`), `services.displayManager.ly`, and `services.libinput`.
4. **Atomic Patching:** For edits to existing files, use `python3 -c` with explicit `assert old_block in content` checks before overwriting.
5. **Flake Git-Index:** Remind to `git add` any newly created files before `nh os build -H $(hostname)` (`nrb`).

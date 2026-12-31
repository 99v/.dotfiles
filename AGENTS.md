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
- **Sched-ext (`scx`):** `services.scx-loader.enable = true;` + `environment.etc."scx_loader.toml".text = lib.mkForce 'default_sched = "scx_lavd"';` (required because empty config fails activation)

## 4. Fast Reload Map (No Reboot Required)
- `config/*` -> symlinked to `~/.config/*` via `userActivationScripts.linkDotfiles`:
  - Reload `sway`: `Mod+Shift+c` (or `swaymsg reload`)
  - Reload `waybar`: `pkill -SIGUSR2 -x .waybar-wrapped`
  - Signal custom Waybar modules: `pkill -RTMIN+12 -x .waybar-wrapped`
- `docs/context.md` -> full list of custom `mySystem.*` options and Zsh/AI aliases.
- `docs/arch/{desktop,shell,thinkpad}.md` -> deep subsystem docs.
- `docs/hardware-map.md` -> hardware device paths, interfaces, and thermals for `thin` & `fat`.
- `docs/todo.md` -> **BACKLOG ONLY** (never treat `[ ]` items as implemented code).

## 5. Active Keybinds Summary (Sway & Niri)
<!-- AUTO:KEYBINDS -->
### Sway (`config/sway/config`)
- `$mod+Escape` -> `mode "default"`
- `$mod+p` -> `mode "passthrough"`
- `i` -> `exec google-chrome --incognito --app=https://youtube.com, mode "default"`
- `n` -> `exec google-chrome --user-data-dir="$HOME/.chrome-yt-profile" --app=https:/`
- `Return` -> `mode "default"`
- `Escape` -> `mode "default"`
- `$mod+o` -> `mode "yt: [n]ormal / [i]ncognito"`
- `$left` -> `resize shrink width 10px`
- `$down` -> `resize grow height 10px`
- `$up` -> `resize shrink height 10px`
- `$right` -> `resize grow width 10px`
- `Return` -> `mode "default"`
- `Escape` -> `mode "default"`
- `$mod+r` -> `mode "resize"`
- `$mod+Return` -> `exec $term`
- `$mod+Shift+Return` -> `exec foot`
- `$mod+d` -> `exec $menu`
- `Mod1+Tab` -> `workspace back_and_forth`
- `$mod+Tab` -> `exec rofi -show window`
- `$mod+n` -> `exec swaync-client -t -sw`
- `$mod+Shift+n` -> `exec swaync-client -d -sw`
- `$mod+Shift+d` -> `exec kitty --app-id="floating_clip" -e clipse`
- `$mod+y` -> `exec kitty -e yazi`
- `$mod+t` -> `exec kitty --app-id="btop_full" -e sudo -E btop`
- `Print` -> `exec XDG_CURRENT_DESKTOP=sway flameshot gui`
- `$mod+c` -> `exec sh -c 'if wl-paste --list-types | grep -q "image/"; then wl-paste | sw`
- `$mod+Shift+q` -> `kill`
- `$mod+Shift+c` -> `reload`
- `$mod+Shift+e` -> `exec swaynag -t warning -m 'You pressed the exit shortcut. Do you really wa`
- `$mod+Shift+b` -> `exec sh -c '[ "$(swaymsg -t get_tree | jq -r ".. | select(.focused? == true`
- `$mod+x` -> `sticky toggle`
- `$mod+z` -> `exec pkill -SIGUSR1 -x .waybar-wrapped`
- `$mod+$left` -> `focus left`
- `$mod+$down` -> `focus down`
- `$mod+$up` -> `focus up`
- `$mod+$right` -> `focus right`
- `$mod+Shift+$left` -> `move left`
- `$mod+Shift+$down` -> `move down`
- `$mod+Shift+$up` -> `move up`
- `$mod+Shift+$right` -> `move right`
- `$mod+v` -> `splitt`
- `$mod+s` -> `layout stacking`
- `$mod+w` -> `layout tabbed`
- `$mod+e` -> `layout toggle split`
- `$mod+f` -> `fullscreen`
- `$mod+Shift+f` -> `floating toggle; [tiling con_id=__focused__] border pixel 2; [floating con_`
- `$mod+b` -> `focus mode_toggle`
- `$mod+a` -> `focus parent`
- `$mod+Shift+a` -> `focus child`
- `$mod+Shift+minus` -> `move scratchpad`
- `$mod+minus` -> `scratchpad show`
- `$mod+grave` -> `exec swaymsg "[app_id=dropdown_term] scratchpad show" || kitty --app-id="dr`
- `XF86AudioMute` -> `exec sh -c 'wpctl set-mute @DEFAULT_AUDIO_SINK@ toggle && (wpctl get-volume`
- `XF86AudioLowerVolume` -> `exec sh -c 'wpctl set-volume @DEFAULT_AUDIO_SINK@ 5%-; [ -f /tmp/wb_vol_loc`
- `XF86AudioRaiseVolume` -> `exec sh -c 'wpctl set-volume -l 1.5 @DEFAULT_AUDIO_SINK@ 5%+; [ -f /tmp/wb_`
- `XF86AudioMicMute` -> `exec sh -c 'wpctl set-mute @DEFAULT_AUDIO_SOURCE@ toggle && (wpctl get-volu`
- `XF86Display` -> `exec swaymsg output eDP-1 toggle && pkill -RTMIN+10 -x .waybar-wrapped`

### Niri (`config/niri/config.kdl`)
- `Mod+Shift+Slash` -> `show-hotkey-overlay`
- `Mod+Return` -> `spawn "kitty"`
- `Mod+Shift+Return` -> `spawn "foot"`
- `Mod+D` -> `spawn "rofi" "-show" "drun"`
- `Mod+Tab` -> `focus-workspace-previous`
- `Mod+Shift+Tab` -> `spawn "rofi" "-show" "window"`
- `Mod+Shift+D` -> `spawn "kitty" "--app-id=floating_clip" "-e" "clipse"`
- `Mod+Y` -> `spawn "kitty" "-e" "yazi"`
- `Mod+T` -> `spawn "kitty" "--app-id=btop_full" "-e" "sudo" "-E" "btop"`
- `Mod+N` -> `spawn "swaync-client" "-t" "-sw"`
- `Mod+Shift+N` -> `spawn "swaync-client" "-d" "-sw"`
- `Mod+Z` -> `spawn-sh "kill -SIGUSR1 $(cat /tmp/waybar-niri.pid 2>/dev/null) 2>/dev/null`
- `Mod+Alt+C` -> `spawn-sh "if wl-paste --list-types | grep -q 'image/'`
- `XF86AudioRaiseVolume` -> `spawn-sh "wpctl set-volume -l 1.5 @DEFAULT_AUDIO_SINK@ 5%+ && kill -RTMIN+1`
- `XF86AudioLowerVolume` -> `spawn-sh "wpctl set-volume @DEFAULT_AUDIO_SINK@ 5%- && kill -RTMIN+10 $(cat`
- `XF86AudioMute` -> `spawn-sh "wpctl set-mute @DEFAULT_AUDIO_SINK@ toggle && (wpctl get-volume @`
- `XF86AudioMicMute` -> `spawn-sh "wpctl set-mute @DEFAULT_AUDIO_SOURCE@ toggle && (wpctl get-volume`
- `XF86Display` -> `spawn "niri" "msg" "output" "eDP-1" "off"`
- `Mod+O` -> `toggle-overview`
- `Mod+Shift+Q` -> `close-window`
- `Mod+H` -> `focus-column-left`
- `Mod+L` -> `focus-column-right`
- `Mod+J` -> `focus-window-or-workspace-down`
- `Mod+K` -> `focus-window-or-workspace-up`
- `Mod+Shift+H` -> `move-column-left`
- `Mod+Shift+L` -> `move-column-right`
- `Mod+Shift+J` -> `move-window-down-or-to-workspace-down`
- `Mod+Shift+K` -> `move-window-up-or-to-workspace-up`
- `Mod+Home` -> `focus-column-first`
- `Mod+End` -> `focus-column-last`
- `Mod+Ctrl+Home` -> `move-column-to-first`
- `Mod+Ctrl+End` -> `move-column-to-last`
- `Mod+U` -> `focus-workspace-down`
- `Mod+I` -> `focus-workspace-up`
- `Mod+Shift+U` -> `move-column-to-workspace-down`
- `Mod+Shift+I` -> `move-column-to-workspace-up`
- `Mod+C` -> `center-column`
- `Mod+Ctrl+C` -> `center-visible-columns`
- `Mod+R` -> `switch-preset-column-width`
- `Mod+Shift+R` -> `switch-preset-window-height`
- `Mod+Ctrl+R` -> `reset-window-height`
- `Mod+F` -> `maximize-column`
- `Mod+Shift+F` -> `fullscreen-window`
- `Mod+Ctrl+F` -> `expand-column-to-available-width`
- `Mod+Comma` -> `consume-window-into-column`
- `Mod+Period` -> `expel-window-from-column`
- `Mod+W` -> `toggle-column-tabbed-display`
- `Mod+V` -> `toggle-window-floating`
- `Mod+Shift+V` -> `switch-focus-between-floating-and-tiling`
- `Mod+Minus` -> `set-column-width "-10%"`
- `Mod+Equal` -> `set-column-width "+10%"`
- `Mod+Shift+Minus` -> `set-window-height "-10%"`
- `Mod+Shift+Equal` -> `set-window-height "+10%"`
- `Ctrl+Print` -> `screenshot-screen`
- `Alt+Print` -> `screenshot-window`
- `Mod+Escape` -> `toggle-keyboard-shortcuts-inhibit`
- `Mod+Shift+E` -> `quit`
- `Mod+Shift+P` -> `power-off-monitors`
<!-- /AUTO:KEYBINDS -->

## 6. Commit Style
- Conventional Commits: `<type>(<scope>): <description>` (e.g., `feat(shell): ...`, `fix(thinkpad): ...`, `refactor(niri): ...`).

- **Context Slicing (`pack`):** Prefer `pack . -u` (auto-Manifest above 12k tokens) or targeted `pack . -F -u -f <full_path> -x "<cmd>"` (`man pack`).
- **Explicit Full Paths & Binary-Safe Reads:** Always use explicit full paths (`/home/user/.dotfiles/...`, `/home/user/ai/projects/...`) in commands instead of assuming `cwd`. When reading repository files in Python scripts, handle `UnicodeDecodeError` to skip binary archives/backups.

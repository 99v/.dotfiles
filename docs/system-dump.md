# System Configuration Dump

> Auto-generated on commit. Contains NixOS modules, scripts, cheats, and docs.

## Repository Tree
```text
AGENTS.md
AI.md
.aipack
cheats/ai.cheat
cheats/files.cheat
cheats/git.cheat
cheats/net.cheat
cheats/nixos.cheat
cheats/ssh-crypto.cheat
cheats/system.cheat
cheats/virt.cheat
CLAUDE.md
config/aichat/config.yaml
config/autostart/blueman.desktop
config/autostart/remmina-applet.desktop
config/btop/btop.conf
config/clipse/config.json
config/clipse/custom_theme.json
config/flameshot/flameshot.ini
config/foot/foot.ini
config/gtk-3.0/gtk.css
config/gtk-3.0/settings.ini
config/gtk-4.0/settings.ini
config/hosts/fat/sway/outputs
config/hosts/thin/sway/outputs
config/imv/config
config/kitty/kitty.conf
config/lazygit/config.yml
config/mimeapps.list
config/mpv/input.conf
config/mpv/mpv.conf
config/mpv/script-opts/torque-progressbar/main.conf
config/mpv/scripts/osd_clock.lua
config/niri/config.kdl
config/rofi/config.rasi
config/rofi/tokyo-night.rasi
config/sway/config
config/swaync/config.json
config/swaync/style.css
config/waybar/config
config/waybar/nix-snowflake.svg
config/waybar/style.css
config/yazi/keymap.toml
config/yazi/theme.toml
config/yazi/yazi.toml
docs/arch/desktop.md
docs/arch/shell.md
docs/arch/thinkpad.md
docs/config-dump.md
docs/context.md
docs/handoff-config.md
docs/handoff.md
docs/hardware-map.md
docs/prompts/nix.md
docs/prompts/refactor-nix.md
docs/runtime-thin-dump.md
docs/system-dump.md
docs/todo.md
docs/tools.md
flake.lock
flake.nix
.github/workflows/ci.yml
.gitignore
nixos/hosts/common-laptop.nix
nixos/hosts/fat/default.nix
nixos/hosts/fat/hardware.nix
nixos/hosts/fat/kanata.kbd
nixos/hosts/scripts/thinkpad-daemon.go
nixos/hosts/scripts/trackpoint-smooth.c
nixos/hosts/scripts/watts-step.sh
nixos/hosts/thin/default.nix
nixos/hosts/thin/hardware.nix
nixos/hosts/thin/kanata.kbd
nixos/modules/core/locale.nix
nixos/modules/core/networking.nix
nixos/modules/core/nix.nix
nixos/modules/core/users.nix
nixos/modules/default.nix
nixos/modules/desktop/audio.nix
nixos/modules/desktop/fonts.nix
nixos/modules/desktop/scripts/pulsar_wallpaper.go
nixos/modules/desktop/scripts/waybar-widgets.go
nixos/modules/desktop/wayland.nix
nixos/modules/packages/cli.nix
nixos/modules/packages/dev.nix
nixos/modules/packages/gui.nix
nixos/modules/programs/ai.nix
nixos/modules/programs/kanata/default.nix
nixos/modules/programs/kanata/kanata.kbd
nixos/modules/programs/net-lab.nix
nixos/modules/programs/nixvim/default.nix
nixos/modules/programs/nixvim/keymaps.nix
nixos/modules/programs/nixvim/lsp.nix
nixos/modules/programs/nixvim/plugins.nix
nixos/modules/programs/shell/default.nix
nixos/modules/programs/shell/leader.nix
nixos/modules/programs/shell/zsh.nix
nixos/modules/programs/virtualization.nix
README.md
scripts/build-dump.sh
scripts/build-runtime.sh
scripts/pre-commit
scripts/sync-docs.py
scripts/tp-tui.py
```

## Commit History (all branches)
```text
* 4fde13e (HEAD -> refactor, origin/refactor) fix(fat): force enable HDMI-A-1 1080p60 via kernel parameter to bypass DP-HDMI PCON link training failure
* c6f46b2 perf(fat): keep performance platform_profile and EPP when gaming on battery
* 964d494 perf(fat): cap CPU boost to 4.0GHz during gamemode to reserve power budget for Radeon 780M
* 10a115f docs(hardware-map): document critical ban on ryzen_smu/ryzenadj loops due to ACPI DYTC deadlock
* c0678cf fix(fat): remove ryzenadj loop and ryzen_smu to prevent ACPI DYTC and amdgpu SMU deadlock
* d930182 docs(hardware-map): record ryzenadj-gamemode loop, STT 60C override, and upower requirement
* 983e311 fix(fat): enable upower service to prevent steamclient UPower D-Bus crash
* 2b1d393 fix(fat): keep ryzenadj 38W/60C limits enforced via transient systemd unit during gamemode
* a42e04c perf(fat): raise STT apu-skin-temp limit to 60C in gamemode to prevent 29W STAPM cap
* 2f71864 docs(context): configure .aipack preset and record fat thermal/SMU invariants
* f2ba994 perf(fat): add ryzen_smu module and ryzenadj package to override EC STAPM limit
* a6ad1bf fix(fat): stop TLP from overriding gamemode platform_profile on battery threshold events
* af1c2cd chore(fat): remove obsolete tmpfiles rules for platform_profile and amdgpu DPM
* 5dbae18 fix(fat): wrap gamemode custom hooks in writeShellScript for pkexec
* c0d88fc fix(fat): authorize gamemode and custom profile hooks via polkit
* 96a05bb fix(fat): allow sudo inside gamemoded custom hooks
* bf32175 fix(fat): run gamemode custom start/end hooks via sudo
* f7b8297 fix(fat): run ryzenadj with sudo inside gamemode custom start hook
* 449736a perf(fat): cap gamemode performance profile at 35W and 85C via ryzenadj
* de79930 perf(fat): cap gamemode performance profile at 35W and 85C via ryzenadj
* 03c5702 perf(fat): keep amdgpu DPM in auto for optimal CPU/GPU power balance with early fan curve
* 94a167e fix(fat): prevent thermal shutdown via balanced AC profile, earlier fan curve, and reliable amdgpu DPM service
* a92c14c perf(fat): permanently lock amdgpu DPM to high and set AC profile to performance
* 1e5d1e0 revert(packages): restore pruned packages for now
* da36a85 feat(fat): add ryubing Switch emulator
* c164f99 chore(nix): add 32-bit gamemode for steam, expose rpcs3, prune duplicate packages
* e47b198 feat(fat): add rpcs3 PS3 emulator
* 3adf43d feat(fat): add udev hidraw rule for 8BitDo Ultimate 2 (2dc8:6013)
* a866f45 fix(fat): clean gamemode custom hooks
* 8c34847 fix(fat): finalize balanced/performance gamemode setup for Steam
* 71046db feat(fat): lock amdgpu DPM to high during gamemode sessions
* c307045 feat(opt): dynamic gamemode profile, Vulkan LLM on fat, and Waybar/Sway cleanup
* 7d249d1 fix(thermals): tune fat fan curve and fix AMD sensors
* 78a1468 docs(todo): detail direct XREAL 1S + Wayland KVM (lan-mouse) workflow
* e1410e7 feat(remote): exclude Sunshine virtual keyboard in Kanata, add fatrun helper, and document TB4 streaming
* 95c7d57 fix(sway): disable shortcuts_inhibitor for Moonlight
* 12d9847 fix(fat): configure Sunshine KMS capture and declarative Desktop/Steam apps
* ec7f5cd feat(fat): enable on-demand Sunshine streaming server for Thunderbolt remote desktop
* 167627c fix(fat): use lib.mkForce for scx_loader.toml
* 515ee88 fix(fat): fix Nix string quotes in scx_loader.toml
* 5ff293b fix(fat): provide default_sched in /etc/scx_loader.toml
* e1044fd fix(fat): use services.scx-loader.enable
* dc452e6 fix(fat): migrate services.scx to services.scx-loader
* 97b6ea6 feat(fat): tune kernel, scx_lavd, fonts, and gamescope for Steam and Dota 2
* 4866f2d feat(virt): enable swtpm, virtiofsd, virtio-win, and libvirtd socket activation
* 8430ec9 docs(context): document pack CLI wrapper in context.md
* 9a78050 docs(ai): document pack CLI in cheats/ai.cheat and AGENTS.md
* a84416b feat(ai): support -x/--exec command output capture in pack
* d2e3887 fix(ai): clean groff formatting in pack(1) man page
* 99ddab2 docs(ai): add runtime snapshot and cross-repo recipes to man pack
* 6369798 docs(ai): add native man page for pack(1)
* 363f0be feat(ai): expose global pack wrapper command in systemPackages
* a1a758a docs(todo): add self-hosted CLI pastebin on oldie for pack.sh links
* 4cf700d docs(todo): note in-place GitHub rename without history reset
* aa2b16c docs(todo): add migration plan from ~/.dotfiles to ~/nixos-config
* 6e655f6 refactor(repo): extract trackpoint-smooth, generic prompts, and hardware R&D notes
* ed1893c chore(flake): update remaining references from nixos/flake to root flake
* c84af72 docs(todo): add optional resilience, staging, and low-power ideas for oldie
* fc66857 docs(todo): refine lightweight threat and health monitoring for oldie
* 8f04c2f docs(todo): add defense-in-depth threat analysis for oldie and Cudy
* bee2348 docs(todo): expand oldie (X250) home-server and router-booster roadmap
* ae244b6 docs(todo): name X250 home-server host as oldie
* b2e579b refactor(repo): extract learn-net and pulsar-wallpapers into ~/ai/projects
* 342a124 docs(todo): add x250 home-server and router-booster plan
* 3b77032 docs(ai): require explicit full paths and binary-safe reads
* 23a5315 docs(todo): add nix-dock PaaS project to incubator roadmap
* 323bad8 refactor(flake): move flake.nix and flake.lock to repository root
* eae19e7 ci(github): add flake check, nixfmt, statix, and deadnix workflow
* 2680179 feat(ai): add keybind extraction, ctx-slice, aif, and assert guards
* 2b2c2c0 docs(ai): expand AGENTS.md, add hardware-map.md and refactor-nix prompt
* 92d2cba feat(ai): add AGENTS.md, CLAUDE.md symlink, and .aipack profile for pack.sh
* d012129 docs(readme): link standalone kanata-homerow project
* 1230ac4 Revert "refactor(kanata): pull cross-platform layout from external kanata-homerow tarball input"
* 2b86185 refactor(kanata): pull cross-platform layout from external kanata-homerow tarball input
* a10f356 docs(readme,todo): expand repository showcase and agent workflow roadmap
* dc2d06e docs(todo): detail local agent architecture and guardrails for fat
* 4a59ef7 docs(todo): mark Thunderbolt 4 P2P network setup done
* b64a0c2 fix(net): rename thunderbolt network unit to 15-thunderbolt to override 30-wired
* 5ce0b58 fix(net): merge thunderbolt-net into existing kernelModules list
* 4d206b0 feat(net): configure automatic Thunderbolt 4 P2P network on thin and fat
* 1c28d3d fix(nix,docs): prioritize cache.nixos.org and enforce URL splitting rule
* 51377e1 docs(context): refine flake.nix rule to avoid overhead on simple scripts
* 29951c7 perf(waybar): switch custom/audio to event-driven audio-watch
* 80bea22 fix(net): replace 9.9.9.9 with tun0-routed 8.8.8.8 in nameservers
* 9beb0de fix(thinkpad): exit cleanly on POLLHUP/POLLERR after sleep to prevent 100% CPU spin
* c58fd0c fix(power): disable periodic fwupd-refresh timer to prevent network timeout failures
* 03dbd3e perf(shell): optimize fzf-tab previews, limit atuin Ctrl+R scan, and dynamic branch merge
* 324f385 feat(shell): auto-accept single completion candidate in fzf-tab
* a1483b7 feat(thinkpad): add 4-tab TUI with local morphs, visual help, and synced defaults
* 27d0d29 refactor(thinkpad): unify engine around v1 with Dynamic Alpha, Micro-Step Lock, and mid-click debounce
* c9c1f50 feat(thinkpad): add directional finger asymmetry compensation (up/right boost)
* f06606a fix(thinkpad): implement knee threshold, hz-invariant EMA, and live binary sync
* 4e827ea feat(thinkpad): add release brake, dt weighting, and Holt trend lead filters
* 8f829d1 feat(thinkpad): add ortho corridor, phase lead, and updated v1 defaults
* 26fdfc3 feat(thinkpad): add Catmull-Rom spline trajectory upscaling (--spline-up)
* 3b8a5aa docs(thinkpad): document v1/v2 engines, vector pipeline, Hi-Res scroll, and tp-tui persistence
* 7dc3605 feat(thinkpad): update thin host configuration for trackpoint smoother
* cc5bf2f feat(thinkpad): add phase-locked diagonal hold and curvature-adaptive vector filter
* f751d07 docs(todo): add 4-group trackpoint smoother and TUI roadmap
* 65017be feat(thinkpad): add radial vector angle smoothing to eliminate diagonal stair-stepping
* 2769886 feat(thinkpad): add reverse-direction braking and anti-snapback filter
* 54ae9e0 fix(thinkpad): remove leftover SWAY_CFG lookup in load_current
* a99fa92 feat(thinkpad): save and restore full tp-tui state including Feel Morph position
* 8bd811e fix(thinkpad): pass TP_ARGS cleanly via systemd Environment without bash brace expansion
* d57eca2 feat(thinkpad): expose Knee Threshold slider and morph bindings in tp-tui
* 4b9e47a feat(thinkpad): add dual-slope knee threshold and EnvironmentFile persistence
* c04b4bb feat(thinkpad): persist tp-tui settings immediately via EnvironmentFile
* 89e9205 feat(thinkpad): add 250Hz Hi-Res middle-button scrolling with axis lock
* a5d5857 docs(thinkpad): update base speed hint in tp-tui to reference Output Scale
* 93b37c9 feat(thinkpad): unify v1 and v2 One-Euro engines with non-linear Feel Morph in tp-tui
* 268ba9e feat(thinkpad): unify v1 impulse and v2 One-Euro velocity engines in tp-tui
* 3683f56 feat(thinkpad): upgrade trackpoint smoother v2 with adaptive One-Euro filter
* 75773c4 feat(thinkpad): add velocity-based X250 trackpoint smoother v2 and live TUI
* d4d0e86 feat(thinkpad): add velocity-based X250 trackpoint smoother v2 and live TUI
* 7e9610f chore(docs): update runtime snapshot (thin)
* f840f2d feat(tp-tui): add 4th morph mode Plateau-Cruise
* 9cdd835 feat(tp-tui): add 3 morph trajectory modes (Balanced, Heavy-Sniper, Feather-Flick)
* d2a68e9 chore(thinkpad): sync trackpoint-smooth defaults and silence format warning
* b0f8b91 feat(thinkpad): normalize curve power around mag/1.5 for Elan sensor
* f75b092 feat(waybar,sway): launch trackpoint TUI on middle-click of snowflake
* ad7a7e4 feat(thinkpad): add interactive TUI tuner for trackpoint-smooth
* b0277f7 feat(thinkpad): add interactive TUI tuner for trackpoint-smooth
* 6031e64 docs(thinkpad): add min/max parameter ranges for trackpoint-smooth
* a36ee91 feat(thinkpad): add declarative X390 trackpoint-smooth daemon
* fc27b71 docs(thinkpad): document X390 trackpoint-smooth parameters and presets
* 5a87546 feat(waybar,cli): replace custom/sys RMB action with systemctl-tui and fix atuin trailing newline filter
* 7a485c6 chore(docs): correct runtime md dump for thin
* 93f39df chore(docs): update runtime snapshot (thin)
* b398f75 style(niri): set scale 1, inner border, and center-on-overflow
* 6dbbf2b fix(niri): launch clipse listener directly on startup
* f0affc8 feat(niri,waybar): import configured niri layout and waybar styling
* 32380b4 feat(git): enable push.autoSetupRemote globally
* 350675e docs(cheats): add git undo, reset, and stash cheatsheet
| * 87e40b6 (origin/feat/niri-parallel, feat/niri-parallel) fix(niri): skip portal restart when running nested inside sway
| * e56e4eb feat(git): enable push.autoSetupRemote globally
| *   1290505 Merge branch 'refactor' into feat/niri-parallel
| |\  
| | * d877778 fix(sway): pipe flameshot raw png to wl-copy via temp file
| | * 1506c43 docs(cheats): add git undo, reset, and stash cheatsheet
| | * 647bb41 docs(todo): add niri parallel session setup and kanata space+f1-f4 tty switching tasks
| |/  
|/|   
| * d6b045b feat(niri,waybar): adapt niri scrolling workflow and isolated waybar
| * b464ab8 docs(todo): add niri parallel session setup and kanata space+f1-f4 tty switching tasks
|/  
* 9f8081c feat(desktop): add polkit-gnome user service for graphical authentication
* 326aaa4 chore(desktop): disable blueman and remmina xdg autostart applets
* 0a5b422 feat(sway): bind Mod+Shift+N to toggle swaync do-not-disturb
* c3d87c2 chore(docs): update runtime snapshot (thin)
* cdaa699 feat(scripts): split runtime snapshots per host (runtime-<host>-dump.md)
* 93d131e chore(docs): update runtime snapshot (thin)
* 8b8157a fix(zsh): convert sys-push alias to function to forward log depth arg
* 7d10e7e chore(docs): update runtime snapshot (thin)
* 2b24bc8 chore(docs): update runtime snapshot (thin)
* 00c62da chore(docs): update runtime snapshot (thin)
* 4f00692 feat(net): ignore DHCP and RA DNS servers to enforce global nameservers
* b3cddf8 chore(docs): update runtime snapshot (thin)
* 4097b22 fix(bluetooth): disable experimental features to stop BAP ISO socket errors
* 2adaee7 fix(scripts): check nftables instead of firewall unit in runtime snapshot
* 82ec136 chore(docs): update runtime snapshot (thin)
* ba05b66 refactor(scripts): deduplicate systemctl status and filter dbus noise in runtime snapshot
* 28e1761 chore(docs): update runtime snapshot (thin)
* 6c78aa1 fix(scripts): fix uptime format in runtime snapshot and add sys-push alias
* 9f4c0ca feat(scripts): add on-demand runtime snapshot generator (sys-snap)
* f8e615d chore(scripts): exclude wallpaper generators and osd_clock.lua from dumps
* 598e444 docs(todo): add 8BitDo Ultimate 2 udev hidraw rules and firmware notes for fat
* 343aa9d docs(todo): add SteamOS/AMD APU optimizations (amd_pstate.epp_boost, ntsync, gamescope) for fat
* 937147a docs(todo): refine Space->Super tap-hold protection task for kanata
* 261e757 docs(todo): expand TUI and network diagnostic utilities list
* c5e4663 docs(todo): add scx_lavd scheduler, sysctl dirty_bytes tuning, and TUI network tools
* 109f628 docs(todo): add kanshi display profiles for XR glasses and external monitors
* d8121b6 docs(todo): add step-by-step NVMe migration plan for thin
* 408725d style(swaync): remove box-shadow from floating notifications
* 7b8513d docs(todo): expand unified theme presets and integrate switcher into sys-panel
* bf42b42 fix(thinkpad): reset keyboard layout to US on empty workspace focus
* bc14c9b docs(cheats): add full update commit chain and aborted build cleanup
* 5a7967d style(gtk): apply sharp Tokyo Night selection highlight globally across GTK3/wxWidgets apps
* f341302 style(rofi): remove rounded corners, brighten contrast, and lock window height
* 99062f2 style(swaync): brighten notification cards and enforce sharp corners on header controls
* d22a276 perf(thin): tune PL1/PL2 limits, AC/BAT boost profiles, and cap thinkfan level to 5
* d1c5030 perf: thin's fan values tweaks
* 19cf9da refactor/perf: split host TLP CPU settings and set thin's balance_power EPP on AC to lower idle temperatures
* 06011ba fix(sway): remove duplicate exec swaync to prevent systemd restart loop
* 5fbf491 style(waybar): remove remaining 1px padding from tray, network, and notification
* 415d91f feat(yazi): add openers for media, images, ouch archives, code, and PDFs
* 9579523 fix(zsh): clean up _set_win_title_cmd hook
* 7fa6502 fix(zsh): fix unmatched quote in _set_win_title_cmd
* 1b856bd fix(zsh): properly terminate OSC window title sequence with bell char
* 41a1d5f feat(packages): add native kodi-wayland media center
* b417426 refactor(sway): use drun mode for Mod+d rofi launcher
* 8ecbccd style(gtk): restore Tokyo Night selection highlight for Thunar
* 39a884f feat(sway): bind Alt+Tab to workspace toggle and Mod+Tab to rofi window switcher
* 75b5bec feat(rofi): add Tokyo Night theme and drun/run/window modes
* 09e9527 style(gtk): remove invalid important flags from gtk3 css
* 0910ea0 style(gtk): improve Thunar selection contrast with Tokyo Night highlight
* 02b57b3 style(waybar): set balanced sharp workspace buttons with hover highlight
* 7c8e82d fix(zsh): escape nix string interpolation in window title hook
* deda97d style(gtk): override Tokyonight selection colors for Thunar
* 465b730 style(gtk): improve selection contrast in Tokyo Night palette
* 8e6dd8c style(packages): switch papirus folder color to violet
* 65235d5 fix(zsh): safely escape command name in window title hook
* 69bdcb4 refactor(desktop): remove nautilus and set thunar with Tokyonight theme as default
* 91d4b10 style(gtk): switch to Tokyonight-Dark theme and Papirus-Dark icons
* fdc6c7c feat(packages): add papirus-icon-theme and tokyonight-gtk-theme
* 371c051 style(gtk): enable dark theme and unify Bibata-Modern-Classic cursor
* a058e81 fix(waybar): enforce 150% max volume limit on scroll up
* 6c98ab3 fix(sway): comment out broken swayidle lines and disable lid swaylock
* 4e62edf feat(packages): add thunar with archive plugin and tumbler
* 0c453de feat(waybar): read actual TLP state and ACPI platform_profile in battery tooltip
* 8fc350a docs(todo): add dbus activation environment sync task for niri
* 943d16a perf(shell): launch sway directly on systemd user dbus-broker
* a3e5dce style(waybar): keep current volume value instead of mute label in audio module
* aff8ba2 style(waybar): tighten spacing between tray, network, notification, and battery
* 802f7a7 style(waybar): strip percent signs from bar module values
* 540c3d9 fix(nixos.cheats): static hostname fix
* 574b999 fix(thinkpad): resync power LED layout and sysfs permissions reliably after resume
* d66286e perf(thin): lower PL2 to 27W and extend boost window to 8s
* 8273543 docs(wallpaper): archive astrophysics HUD generators and prompt template
* edd3b11 style(waybar): use lock glyph for active VPN indicator and add vpn class
* 9cec2fe perf(waybar): switch network and battery modules to event-driven monitors
* 1d501a8 perf(waybar): use event-driven monitors for network and battery modules
* f670ee2 perf(waybar): switch battery module to event-driven udevadm monitor
* 35af792 perf(waybar): switch network module to event-driven ip monitor
* dd6bd53 fix(starship): increase scan_timeout to 30ms to prevent home dir warnings
* 652d261 fix(sway): increase waybar audio debounce window and reorder lock release
* f42e874 fix(sway): ignore key repeat on audio and mic mute toggles
* f3442a0 fix(waybar): restore reliable signal-driven custom/audio module
* 622ded9 revert(waybar): restore original custom/sys polling and clean up sys-watch
* 25b33a4 fix(waybar): restore nix-snowflake.svg file URL and explicit format in custom-sys
* 0db4300 fix(waybar): assemble SVG namespace dynamically in style.css
* 3d73552 fix(waybar): embed snowflake SVG as data URI in style.css
* 10f1a00 perf(desktop,thinkpad): replace python LED daemon with Go, fix snowflake SVG path, and stream sys status
* 85d9cfa perf(waybar): stream language via Sway/Niri IPC and audio via pactl subscribe
* 39ade9a fix(sway): restart waybar cleanly on reload via exec_always
* d6c2999 fix(sway): kill existing waybar instance before spawning on reload
* 2435edd refactor(nixos): parameterize mySystem.user and allow AMD RAPL in sudo
* 3d615c5 fix(sway): toggle border strictly between none and pixel 2 via swaymsg
* 0de3394 fix(sway): remove invalid trailing pkill args from window binds
* 30c4631 fix(sway,waybar): toggle waybar visibility via SIGUSR1 on Mod+z
* 50ff563 fix(fat): point mySystem.kanata.configFile to host-specific kanata.kbd
* ab3ad3d docs(todo): remove duplicate sys-panel block and fix section numbering
* 0ac536f docs(todo): merge TODO.md into todo.md and remove duplicate file
* 400985c docs(todo): add AI context tooling and NixOS introspection ideas
* 3e37079 docs(todo): add fat Radeon 780M Vulkan/ROCm and Qwen3-30B-A3B checklist
* ec5219a fix(aichat): disable soft-wrap to prevent cyrillic line duplication during streaming
* b07db84 perf(ai): enable single-slot context, flash attention, and q8_0 KV cache
* 253cc0b feat(ai): add model purpose cheat preview in ai-model picker
* 67d598a refactor(users): symlink aichat config.yaml per-file to keep sessions out of repo
* d96b2cf feat(ai): bump thin context to 8192 and default Qwen3 to /no_think
* 05836bf feat(ai): switch models at runtime via llama-models.env and ai-model
* 02803c0 feat(waybar): detect llama-server active slots for snowflake pulse
* cd46ef9 feat(ai): integrate aichat REPL/TUI with local llama-server
* 9734778 chore(nix): trust wheel users and configure mirror substituters
* a566b20 fix(sway): debounce waybar audio signal on volume key hold
* 4e1ad22 fix(starship): escape dollar sign in git_status.stashed
* 8aaf09d refactor(thinkpad): split thinkfan curves per host (thin vs fat)
* 1381fb0 perf(thin): allow full boost under load while keeping balance_power EPP
* 8cd1c1e perf(thin): use balance_power EPP on AC for faster frequency drop
* 953681b perf(thin): balance AC/BAT max CPU perf and power limits
* b8b3950 feat(ai): drop LED blinking on token-generation
* a53e624 feat(waybar,ai): add SVG snowflake with token-generation pulse animation
* eda88a5 style(waybar): replace snowflake glyph with vector SVG and pulse animation
* 84ed8d5 fix(thinkpad): prevent pkill self-match and run led-resume after wake
* 0252d3b style(waybar): move language module back to left section
* b231059 docs(todo): add task to switch handoff links and leader menu to main branch
* 1a718e5 chore(docs,users): mark todo.md as backlog-only and remove duplicate line in users.nix
* 1e36d61 chore(docs): include full multi-branch commit history in system-dump.md
* 591cbd9 fix(users): safely replace legacy sway directory symlink and update arch docs
* 1793c3a fix(users): safely replace legacy sway directory symlink and update arch docs
* 01a5a1f feat(git,fat): declare global git/delta config and enable Steam on fat
* 71959c6 refactor(hosts): isolate kanata and host-specific config overlays for thin and fat
* 70099e1 refactor(zsh): ask sudo password after build in nrs alias
* e8a23e1 style(waybar): smooth red-to-yellow-to-green gradient in top process lists
* 54010fc fix(scripts): extract file extension properly for dump syntax highlighting
* 0d50a1a docs(todo): add AI context optimization and generation quality items
* d790d9a refactor(ai): parameterize threads/contextSize per host and fix doc paths
* f4d4937 style(waybar): unify top memory layout and idle placeholders with cpu card
* 9a75ff8 style(waybar): add spacing line between load header and cpu bar
* 380d61a style(waybar): add divider line between cpu summary and core grid
* 7a3fdd4 style(waybar): left-align idle placeholders to match percentage column
* 454a447 style(waybar): place load line on top and remove --.-% from idle placeholders
* 91b6645 style(waybar): pad idle top cpu slots and separate fan section
* f611caf style(waybar): add spacing line before top memory processes
* f6d7308 style(waybar): add spacing line between fan and top cpu processes
* f90580c fix(waybar): display full 100% values instead of modulo 100 truncation
* c475e62 style(waybar): soften top processes gradient transitions
* a258549 style(waybar): center cache and available memory columns in ram tooltip
* 2342761 style(waybar): refine top processes rank gradient from red to blue
* c67a861 style(waybar): fix fan line position above top processes and add rank gradient
* f4f7ca8 docs(todo): add sys-panel TUI and advanced NixOS practices to backlog
* 0715579 docs(todo): add sys-panel TUI architecture with presets and telemetry
* 279b751 perf(waybar,thin): optimize polling intervals, proc scans, and AC power profile
* 0497b05 perf(waybar,thin): optimize polling intervals, proc scans, and AC power profile
* d178108 perf(waybar): compute real-time top cpu processes only under load
* 3ddd7b5 perf(waybar,thin): reduce polling frequency and balance AC power profile
* c0a69ff feat(zsh): set dynamic terminal window title via precmd/preexec
* 49fbe7d docs(todo): Kanata features
* f9bfb9e docs(readme): collapse repository tree into details and update thin/fat hosts
* 548fbdb refactor(nixos): deduplicate mySystem, restore hibernate swapfile and use mkHost in flake.nix
* 8e8ebeb refactor(hosts): deduplicate thin config into common-laptop and move scripts to hosts/scripts
* af35f7c fix(sway): comment out continuation line of swayidle
* b369a65 chore(sway): disable automatic swayidle lock timer
* 03f5a6d docs(todo): add settings.nix variable injection, mkHost helper and unified color palette
* 0e1e8a0 fix(sway): remove hardcoded output mode so eDP-1 uses native resolution on both thin and fat
* a8bbf91 fix(sway,watts): use preferred display mode and add AMD RAPL fallback in watts
* 7ae5563 style(starship): remove trailing space after username
* 7782993 feat(zsh): migrate useful options, Alt+S sudo widget, extract/mkd and suppress newuser wizard
* 43df01a docs(todo): add AGENTS.md, hardware-map and refactor-nix prompt tasks
* a10d988 refactor(hosts): rename hosts to thin (X390) and fat (P14s)
* dabaa05 style(waybar): add space in battery time, group IP/GW + RX/TX, fix x390 hostname
* 6be6cd1 refactor(hosts): rename thinkpad host to x390
* 8def141 style(waybar): tighten spacing between audio icon and volume
* c01e38d style(waybar): brighten tooltip labels, fix Boot label, add ripgrep
* 9636fa5 style(waybar): align CPU tooltip divider and brighten labels
* 853d3ca style(waybar): align tray spacing with right modules
* 97e54a0 style(waybar): apply Nerd Font RAM and NVMe/SSD icons
* ca3d01d style(waybar): fix custom-memory/disk pill selectors and update RAM/SSD icons
* a579ff8 style(waybar): balance left padding on network icon
* afbd327 style(waybar): equalize tight spacing across network, notification and battery
* c6db676 style(waybar): tighten spacing between notification and battery
* 280f1c3 style(waybar): use vertical Nerd Font battery icons
* 5556212 docs(todo): add speculative decoding, KV cache q8_0 and ROCm/Vulkan tuning for P14s
* 90c3ec8 docs(todo): add P14s Vulkan LLM acceleration, MoE models and local agent tasks
* 1f35eaf feat(p14s): add ThinkPad P14s Gen 5 AMD host and common-laptop profile
* c9f86d8 fix(config/waybar): reorder and update custom modules in config and style.css
* 6aae3b9 feat(waybar): restore larger calendar tooltip without underline on today
* 161f3ce style(waybar): unify right modules with Tokyo Night pill badges matching left side
* 013bca7 feat(waybar): add interactive calendar tooltip and scratchpad counter left of workspaces
* 7348bf6 feat(waybar): watch nix-optimise and nix-gc logs on NIX badge click
* 8145f95 feat(waybar): refine NIX task badge with static label, GC/store tracking, and log/clean actions
* 960fbbf feat(waybar): add active Nix build spinner indicator next to snowflake
* 6ae61de style(waybar): format percentages as 2 digits (00 for 100%), keep 3 digits for volume, and use thin space
* 940db67 style(waybar): format percentages as 2 digits with 00 for 100%
* 3e03be0 style(waybar): use fixed-width percentage formatting and tabular numerals to stop layout jitter
* 667e49b feat(waybar): add swaync notification status indicator on far right
* c976c4f feat(waybar): copy focused window title to clipboard on click
* e06b9ae feat(power): configure hibernation, lid display-off and swayidle suspend-then-hibernate
* bd89fb8 feat(waybar): add VPN badge in net module and screen recording indicator
* 577655c feat(waybar): show muted mic icon in audio module when source is muted
* cb0657b fix(thinkpad): fix tmpfiles syntax and add udev rule for micmute LED
* 14e5ee1 feat(ai): refresh waybar snowflake immediately on model start/stop
* 0fafe27 style(waybar): unify left badges spacing and shorten youtube mode label
* 84904ed feat(waybar): add unified custom language module for Sway and Niri
* 5d64550 feat(waybar): add unified custom language module for Sway and Niri
* e0ee7ed feat(waybar): arrange left modules as clock, language, workspaces
* bfa9ad5 perf(services): make llama-server and gns3-server on-demand
* 76004a1 perf(waybar): read /proc directly instead of spawning ps and consolidate todo
* d36b5fc perf(boot): disable networkd-wait-online, fix resolved DoT fallback, drop openvpn3
* 2533108 perf(waybar): compute /nix/store size without du and cache unit checks
* 20d0d16 perf(waybar): compute /nix/store size without du and cache unit checks
* fac7674 style(waybar): unify tooltip layout, 1s refresh, column-major processes, and calendar
* b8b4e3c fix(thinkpad,sway): sync microphone/speaker mute LED with PipeWire source/sink state
* 6742a02 fix(sway,waybar): use wpctl and exact .waybar-wrapped signal for audio keys
* 69042c8 feat(scripts): scan staged files and dumps with gitleaks in pre-commit
* 580446e feat(packages): add gitleaks for pre-commit secret scanning
* 068c00b fix(scripts): fix typo in config-dump.md markdown header
* 5e2b20d feat(packages): add ouch archive utility for yazi opener
* 6a6ba19 fix(sway): remove trailing single quotes in waybar signal binds
* 5e370ec docs(tools): document full zsh, leader menu, atuin, and ai helpers
* 11d28cc perf(waybar): replace python tooltip scripts with compiled Go binary
* 508bcf3 perf(waybar): increase battery and network polling intervals to 10s
* cbdaef3 feat(sway,waybar): add dropdown scratchpad, smart borders, and rich tooltips
* 99842c7 style(waybar): add volume and niri modules, fix icons and spacing
* 7292d07 refactor(sway): clean up config, drop copyq, and include outputs
* 445fde9 feat(dotfiles): track btop, flameshot, lazygit, imv, gtk, and mimeapps configs
* f1c0bd5 feat(nix): route GitHub SSH over port 443 IPv4 to prevent push timeouts
* cec065a style(yazi): switch to minimal dark-slate btop theme
* 56784b4 style(yazi): adjust theme palette to muted btop-like slate and teal tones
* 38c12fb fix(zsh): escape single quotes in yazi wrapper inside Nix multiline string
* b5c5d5d feat(shell,docs): add yazi cwd wrapper y() and tools cheatsheet
* 1d14935 fix(yazi): replace deprecated name matcher with url in theme.toml
* 8134a37 feat(yazi): add keybindings, Tokyo Night theme, and full file openers
* 8929f1e refactor(waybar): format config as strict valid JSON and remove unused niri module
* 329d568 refactor(foot,kitty): deduplicate color schemes and clean up terminal configs
* b78d344 refactor(mpv,yazi): remove legacy X11 scripts, clean mpv.conf, and fix yazi opener syntax
* 1102a39 docs(learn): add structured networking learning roadmap
* 81a42d1 feat(net): enable opportunistic DNS-over-TLS with Cloudflare and Quad9
* 381ff74 chore(docs): include dump files in README tree and fix header typo
* 6d48101 docs(ai): add handoff prompt and cheat for user configs refactoring
* aa5804b chore(docs): split user configs into separate auto-generated config-dump.md
* 02b02c0 feat(dotfiles): track core user configs and link via userActivationScripts
* f5bb85b docs(cheats): add wl-copy shortcut for LLM handoff prompt
* faa702c docs(ai): move handoff prompt out of local LLM roles dir
* 5a97af5 docs(ai): add handoff prompt with full system dump URL
* 15cc2df docs(ai): add handoff prompt for resuming work in new LLM sessions
* 9797842 chore(docs): auto-sync README tree, aliases, and module options on commit
* 55acbdf feat(ai): truncate oversized inputs to prevent 4k context overflow
* d79477e docs(todo): add AI context guardrails, config tracking, and package audit tasks
* e5674ec chore(docs): fix build-dump mkdir and update ai cheats and README tree
* 1cc734b docs(ai): update AI.md with role flags, aliases, and docs structure
* a807952 style(starship): change shell depth indicator color to blue
* b5181fd feat(ai): support role flags, fzf picker, and system context injection
* 847aa9c docs(ai): add role-based prompt templates
* 03da7c0 chore(ai): use generic model name in codecompanion adapter
* 5435508 docs(ai): add compact local LLM system context and modular architecture docs
* ac11f63 fix(shell,cli): remove duplicate AI helpers in zsh.nix and fix dump script
* 1017bd8 chore(docs): add auto-generated system dump script and pre-commit hook
* aa9b193 chore(starship): remove unused cmd_duration block
* 3479c17 feat(shell): enable direnv and nix-direnv
* 2c66f9f style(starship): configure ASCII symbols for language and infra modules
* e31a955 fix(zsh): capture pipestatus before updating shell depth
* 6a26890 feat(shell): add shell depth prompt indicator and share Atuin history with root
* 6d8c94f chore(starship): switch prompt symbols to minimalist ASCII style
* 1bd9f0b docs: move todo.md into docs/
* 13fef54 chore(starship): update git_status, nix_shell and directory icons
* d2aaa1c style(starship): group exit codes by severity (int, warn, err)
* 71733e2 style(starship): split error and duration colors, add pipestatus check
* 61e092e fix(zsh): support Russian and uppercase keys in Ctrl+Space leader menu
* ea65576 refactor(zsh): extract Ctrl+Space leader menu into leader.nix module
* bd5d340 feat(shell): integrate nix-your-shell for zsh inside nix-shell
* db1dbae feat(zsh): add Ctrl+Space leader menu for jobs, git and nixos
* 1202564 feat(shell): add errno exit code labels, jobs indicator and system cheats
* 7be1d6b style(starship): add cmd error code / show duration
* ececaa3 feat(ai, cli): switch to Qwen2.5-Coder-7B, add streaming with Ctrl+C abort, tune context. add pkgs: ipcalc
* 83aebca chore(audio, starship): replace jack.enable with pw-jack and format duration
* 73ba2f2 docs(cheats): add English Conventional Commits template to git.cheat
* af8abe9 chore(shell): clean up commented fish config and format starship duration
* bb01f99 docs(readme): update repository tree, add glow and render-markdown
* 18bcc54 docs(ai): document modular management, ai-on/off aliases and fallback behavior
* 857b3a2 feat(ai): complete Zsh/NixVim LLM integration and ThinkPad LED indicator
* c89820f fix(thinkpad): set undervolt thermal trip point to 85C
* cfb01ac feat(cli, dev, shell): Add jq, llama-server, and AI helper functions to NixOS modules and cheats
* 525985b fix(nixos): restore missing options, fix watts RAPL calculation, add ripgrep to nixvim
* 539ba6a docs(readme): update script name to thinkpad-led-daemon.py
* d8d8ee1 refactor(thinkpad): rename ru-led-indicator to thinkpad-led-daemon and fix socket/resume handling
* d2a2847 feat(cheats): add community-inspired cheats for virt, files, and ssh-crypto
* 85583a4 fix(thinkpad): explicitly locate sway socket and use full path for pkill on resume
* d04f07f docs(todo): keep only unimplemented roadmap items (ci, scaling, impermanence)
* e3ab234 refactor(thinkpad): migrate ru-led-indicator to python3-i3ipc and add resume hook
* f4c08f4 feat(shell): show cmd_duration in starship for commands over 2s
* 287f200 docs(readme): reflect modular nixvim directory in repository tree
* d0935e4 refactor(nixvim): split monolithic config into default, plugins, lsp, and keymaps
* 94c4fc9 docs(readme): add thinkpad scripts directory to repository tree
* 57de42b refactor(thinkpad): extract ru-led-indicator and watts scripts to files
* 630992f security(ssh): disable password authentication
* 299f39c feat(shell): add lazygit and convenience shell aliases
* 5be2db4 perf(thinkpad): optimize ru-led-indicator via tmpfiles and drop sudo tee rule
* 95d0922 docs(readme): add bootstrap, single-input update, and generation diff commands
* 1546251 feat(shell): exclude .local/.steam/.chrome profiles and handle broken symlinks in fzf
* 892dfb9 feat(shell): exclude .steam/.chrome profiles and show metadata for binary files in fzf
* 528eb3e fix(boot): lower earlyoom freeSwapThreshold to 20% for heavy lab workloads
* 0a971c6 refactor(packages): remove duplicate libinput and unify python312 environment
* f40f57b feat(shell): configure fd/bat/eza previews for fzf and filter multiline history
* 21dafb2 feat(shell): configure fd/bat/eza previews for fzf and filter multiline atuin history
* 5d94b07 feat(cheats): expand git/nixos/system cheatsheets and add net.cheat
* 3898c16 chore(git): ignore nix build result and raw.links
* e7bdd44 docs(readme): sync cheats tree and simplify nh os switch commands
* c454823 refactor(modules): remove duplicate logind, nix-ld, and nixvim keymap definitions
* ad69c56 refactor(net): delegate wlan/wired DHCP to networkd and trust lab interfaces
* 540c228 feat(thinkpad): restore passwordless watts monitor and lid settings
* d947ac9 feat(thinkpad): restore watts/lid settings, waybar, and add LED indicator
* e700374 feat(shell): add navi cheatsheets and Ctrl+G widget
* 56ccf1a feat(thinkpad): add layout/battery LED indicator and restore waybar
* 1d7c377 feat(shell): add navi cheatsheets and Ctrl+G widget
* 00cfd73 chore(nix): disable HTML docs generation and add python3/bluetooth TUIs
* 4d89721 fix: restore waybar, power LED service, and update nixfmt
* 553fee5 chore: add README.md
* 4ba1905 chore: update flake.lock
* dbd54b9 fix(zsh): update shell configuration
* f8f4ff2 chore: add gitignore
* 678b352 chore(desktop): set dark color-scheme via dconf and remove unused stylix
* 55b8b51 refactor(kanata): enable unconditionally and rename keyboard profile to keys
* 16beafc feat(nixvim): add conform formatting, which-key groups, and navigation keymaps
* 0a8b9ef chore(packages): add nixfmt, shfmt, and yamlfmt
* c31ee97 fix(thinkpad): switch thinkfan sensor to tpacpi and clean deprecation warnings
* 62a4d84 refactor(nixos): modularize system configuration
* bd44fae (origin/main, origin/HEAD, main) tweaks and edits
* e55dca9 performance tweaks
* af79f7e tweaks and fixes
* c09d209 tweaks and fixes
* 70cec06 config tweaks
* 97c5532 switch to Lix pm
 \ 
  * d4d919d init: nixos config
* cefb144 CodeCompanion review baseline
```

## `AGENTS.md`
```md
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

```

## `AI.md`
```md
# Local LLM Infrastructure (`llama.cpp` + `Qwen2.5-Coder-7B`)

Локальный AI-стек на базе `llama-server` (`localhost:8080`, контекст `4k` на `thin` / `16k` на `fat`, модели `Qwen2.5-Coder-7B/14B`). Работает полностью офлайн без отправки данных во внешние API.

---

## 1. Архитектура и управление модулем (`mySystem.ai`)

Весь стек изолирован в опциональном NixOS-модуле `nixos/modules/programs/ai.nix` и управляется через флаг в профиле хоста (`nixos/hosts/common-laptop.nix` и `nixos/hosts/{thin,fat}/default.nix`):

```nix
mySystem.ai = {
  enable = true;
  port = 8080;
  threads = 8;
  contextSize = 16384;
  modelPath = "/home/user/.local/share/llama-models/qwen2.5-coder-7b-instruct-q4_k_m.gguf";
};
```

### Оперативное включение/отключение (без пересборки)
В простое `llama-server` потребляет **0% CPU**, но удерживает в оперативной памяти около **2.2 ГБ** (веса модели и KV-кэш на 4k контекста). Чтобы мгновенно освободить память под виртуальные машины или сетевые лабы:
- **`ai-off`** (`systemctl --user stop llama-server`) — мгновенно выгружает модель из RAM.
- **`ai-on`** (`systemctl --user start llama-server`) — запускает сервер обратно за 1–2 секунды.
- **`systemctl --user status llama-server`** — проверка состояния сервиса.
- **`curl -s http://localhost:8080/health`** — проверка доступности API.

### Поведение при `mySystem.ai.enable = false`
При отключении модуля и пересборке (`nrs`) система полностью очищается от AI-компонентов без конфликтов с базовым конфигом:
- В **Zsh** удаляются функции `ais`, `ai` и виджет `_ai_cmd_widget` — клавиша `Ctrl+A` возвращается к стандартному прыжку в начало строки (`beginning-of-line`).
- В **Neovim** вырезаются плагин `codecompanion`, бинды `<Space>aa` / `<Space>as` / `<Space>ae`, автокоманды LED и группа `+AI` в меню `which-key`.

---

## Использование в Zsh
- **`Ctrl+A` (виджет в командной строке):** напиши задачу прямо в терминале (например, `найти все файлы больше 100МБ`) и нажми `Ctrl+A` — строка заменится на готовую команду.
- **`ai "вопрос"`:** универсальный инженерный ответ в терминал (стриминг токенов).
- **`ain "вопрос"` (`ai -n`):** режим NixOS-архитектора — автоматически подгружает `docs/context.md` (знает про `nrs`, отсутствие Home Manager и структуру репо).
- **`<команда> | ais` (`ai -s`):** краткая техническая выжимка логов или вывода команд.
- **`gd | aig` (`ai -g`):** генерация одного коммита в формате Conventional Commits по `git diff`.
- **`<файл> | aic` (`ai -c`):** строгое код-ревью и поиск багов.
- **`aip` (`ai -p`) или просто `ai`:** интерактивный выбор роли из `docs/prompts/*.md` через `fzf` с предпросмотром.
- **`ai-on` / `ai-off`:** запуск или остановка фонового сервиса `llama-server` (освобождает ~2.2+ ГБ RAM).

## База знаний и контекст (`docs/`)
- `docs/context.md` — компактный паспорт системы (~550 токенов), автоматически подклеивается в `ain`.
- `docs/prompts/*.md` — редактируемые шаблоны системных промптов (не требуют пересборки `nrs`).
- `docs/arch/*.md` — детальные описания подсистем (`shell.md`, `thinkpad.md`, `desktop.md`), которые можно передавать пайпом (`cat docs/arch/thinkpad.md | ain "..."`).

## 3. Интеграция в Neovim (`nixvim` + `CodeCompanion`)

### Основные хоткеи
- **`<Space>aa`** *(Normal / Visual)* — открыть/скрыть окно чата (в Visual-режиме отправляет выделенный код в чат).
- **`<Space>as`** *(Visual)* — краткая суммаризация выделенного фрагмента кода, лога или текста.
- **`<Space>ae`** *(Visual)* — подробное объяснение выделенного кода или конфигурации.

### Управление внутри окна чата
- **`Esc` → `Ctrl+s`** (или `:w`) — отправить сообщение в чат.
- **`q`** *(Normal)* — прервать текущую генерацию ответа.
- **`gx`** *(Normal)* — очистить историю диалога и начать заново (рекомендуется при накоплении >3000–4000 токенов).
- **`gy`** *(Normal)* — скопировать блок кода под курсором в буфер обмена.

### Передача контекста в чате
- **`#{buffer}`** — прикрепить содержимое активного открытого файла (например: `#{buffer} find syntax issues`).
- **`/files`** — выбрать один или несколько файлов проекта через Telescope.
- **`/buffers`** — прикрепить все открытые буферы.

### Встроенное редактирование кода (`Inline`)
1. Выделите фрагмент кода в Visual-режиме (`V`).
2. Введите `:'<,'>CodeCompanion refactor this to be cleaner` и нажмите `Enter`.
3. Примите или отклоните предложенный `diff`.

---

## 4. Аппаратная индикация и тепловой контроль

- **LED-индикатор ThinkPad (`/proc/acpi/ibm/led`):**
  - При старте любого запроса (из Zsh или Neovim) светодиод переводится в режим быстрого аппаратного мигания (`0 blink`).
  - По завершении генерации (или прерывании по `Ctrl+C`) отправляется сигнал `SIGUSR1` демону `thinkpad-daemon`, который мгновенно возвращает диод в актуальное состояние раскладки клавиатуры (`RU` — горит, `US` — погашен).
- **Тепловой лимит (`services.undervolt`):**
  - В `nixos/hosts/thin/default.nix` (`services.undervolt`) и `nixos/hosts/common-laptop.nix` (`services.thinkfan`) задан аппаратный порог `temp = 85;`, не позволяющий процессору греться выше `85 °C` при обработке длинных промптов.

```

## `.aipack`
```aipack
SKILLS=(nix dev)
EXTRA_FILES=(AGENTS.md docs/context.md docs/hardware-map.md flake.nix nixos/hosts/common-laptop.nix)
IGNORE_PATTERNS=(docs/arch/* docs/handoff*.md docs/prompts/* docs/tools.md)

```

## `cheats/ai.cheat`
```cheat
% ai, llama, llm, zsh

# Задать вопрос по своей системе NixOS (подгружает docs/context.md)
ain "<prompt>"

# Сгенерировать сообщение коммита (Conventional Commits) по текущему git diff
gd | aig

# Провести строгое код-ревью файла или диффа
cat <file> | aic

# Суммаризировать текущий git diff или последние логи сервиса
journalctl -u <service> -n 40 --no-pager | ais

# Выбрать роль промпта интерактивно через fzf
aip

# Передать архитектурную справку в контекст запроса
cat docs/arch/<arch_doc> | ain "<prompt>"

# Включить или выключить фоновый llama-server (освобождает ~2.2 ГБ RAM)
ai-off; ai-on

# Сгенерировать команду прямо в строку ввода Zsh (набрать текст -> нажать Ctrl+A)
echo "Напиши задачу словами в терминале и нажми Ctrl+A"

$ service: systemctl list-units --type=service --state=running --no-legend | awk '{print $1}'
$ arch_doc: ls -1 ~/.dotfiles/docs/arch 2>/dev/null

# Скопировать стартовый промпт (handoff) для новой сессии внешней LLM в буфер обмена
wl-copy < ~/.dotfiles/docs/handoff.md

# Скопировать стартовый промпт для рефакторинга пользовательских конфигов (config/) в буфер
wl-copy < ~/.dotfiles/docs/handoff-config.md

% ai, pack, context

# Собрать контекст текущей папки и загрузить ссылку (с авто-лимитом токенов)
pack . -u

# Собрать точечный срез файлов (обойти лимит токенов) с задачей
pack . -F -u -f <file> -t "<task>"

# Собрать контекст с выводом диагностической команды
pack . -F -u -x "<cmd>" -t "<task>"

# Интерактивный выбор файлов и скиллов для бандла (TUI)
pack -i

# Показать KPI сборок бандлов и рекомендации по экономии токенов
pack --stats

# Выгрузить отчёт телеметрии бандлов для аудита LLM
pack -S

```

## `cheats/files.cheat`
```cheat
% search, ripgrep, fd

# Найти текст во всех файлах (включая скрытые), игнорируя .git
rg -uu --hidden --glob '!.git' "<pattern>"

# Найти файлы больше указанного размера (например, +100M или +1G)
fd --type f --size +<size>

# Найти и удалить все файлы по маске (с предварительным просмотром)
fd -H "<glob_pattern>" -X rm -iv

$ size: echo -e "50M\n100M\n500M\n1G"

% archives, tar, zstd

# Распаковать любой tar-архив (.tar.gz, .tar.xz, .tar.zst) в текущую папку
tar -xvf <archive>

# Упаковать директорию в быстрый и компактный .tar.zst
tar --zstd -cvf <dir_name>.tar.zst <dir_name>

# Посмотреть содержимое архива без распаковки
tar -tvf <archive>

$ archive: fd -e tar -e gz -e xz -e zst -e tgz
$ dir_name: fd --type d --max-depth 1

% json, jq

# Красиво отформатировать JSON и подсветить ключи
jq '.' <json_file>

# Вывести все ключи верхнего уровня JSON-объекта
jq 'keys' <json_file>

$ json_file: fd -e json

```

## `cheats/git.cheat`
```cheat
% git, repo

# Переключиться на ветку
git checkout <branch>

# Влить выбранную ветку в текущую
git merge <branch>

# Удалить локальную ветку
git branch -d <branch>

# Отменить последний коммит, оставив изменения в индексе
git reset --soft HEAD~1

# Компактный граф коммитов
git log --oneline --graph --decorate -n 15

$ branch: git branch --format='%(refname:short)'

# Интерактивный выбор изменённых файлов через fzf с diff/bat предпросмотром
git status -s | awk '{print $2}' | fzf -m --preview 'git diff --color=always {} 2>/dev/null || bat --color=always {}'

# Commit using Conventional Commits with interactive type selection
git commit -m "<cc_type>(<scope>): <description>"

$ cc_type: printf "feat\tNew feature, module, package, or keybind\nfix\tBug fix, typo, or broken behavior\nrefactor\tCode restructuring without changing behavior\nstyle\tFormatting, colors, prompt layout, or theme tweaks\nchore\tMaintenance: dead code cleanup, flake.lock updates\ndocs\tDocumentation only (README.md, AI.md, cheats/)\nperf\tPerformance, RAM usage, or thermal optimization\n" | awk -F'\t' '{printf "%-10s | %s\n", $1, $2}' --- --column 1 --delimiter '\s*\|'

% git, undo, stash

# Отменить несохранённые правки в одном файле
git restore <modified_file>

# Отменить все несохранённые правки в рабочей папке (оставить последний коммит)
git reset --hard HEAD

# Удалить все новые неотслеживаемые файлы (??) в рабочей папке
git clean -fd

# Отменить последний коммит, но сохранить все изменения в индексе (Stage)
git reset --soft HEAD~1

# Отменить последний коммит и полностью удалить его изменения (на 1 шаг назад)
git reset --hard HEAD~1

# Спрятать все текущие правки (включая новые файлы) в карман (stash)
git stash push -u -m "<stash_msg>"

# Достать последние спрятанные правки из кармана и удалить запись из stash
git stash pop

$ modified_file: git status -s | awk '{print $2}'

```

## `cheats/net.cheat`
```cheat
% net, firewall, lab, debug

# Посмотреть активные правила фаервола nftables
sudo nft list ruleset

# Показать все открытые порты и слушающие процессы
sudo ss -tulpn

# Захват трафика на интерфейсе в реальном времени (tcpdump)
sudo tcpdump -i <iface> -nn -v

# Запустить TUI-анализатор трафика (termshark)
termshark -i <iface>

# Проверить маршрутизацию и потери пакетов до хоста (mtr)
mtr <host>

# Замер скорости канала (клиент iperf3)
iperf3 -c <host>

$ iface: ip -o link show | awk -F': ' '{print $2}'

```

## `cheats/nixos.cheat`
```cheat
% nixos, nh, system

# Пересобрать систему (с прогресс-баром nom)
nh os switch -H $(hostname)

# Пересобрать систему с выводом мегабайтов
nh os switch -H $(hostname) --no-nom

# Пересобрать с зеркалом SJTU
nh os switch -H $(hostname) --no-nom -- --option substituters "https://sjtu.edu.cn https://nixos.org"

# Обновить flake.lock и пересобрать систему
nh os switch --update -H $(hostname)

# Обновить flake.lock, пересобрать систему и закоммитить lock-файл
cd ~/.dotfiles && nh os switch --update -H $(hostname) && git add flake.lock && git commit -m "chore: update flake.lock" && git push

# Очистить недокачанные пакеты после отмены сборки и откатить flake.lock
nix-collect-garbage && git -C ~/.dotfiles checkout -- flake.lock

# Проверить размер сборки до скачивания
nix path-info -Sh ~/.dotfiles#nixosConfigurations.$(hostname).config.system.build.toplevel

# Умная очистка старых поколений и nix store
nh clean all --keep 3 --keep-since 7d

# Интерактивное дерево зависимостей текущей системы
nix-tree /run/current-system

# Посмотреть разницу пакетов между двумя поколениями
nvd diff /nix/var/nix/profiles/system-<old>-link /nix/var/nix/profiles/system-<new>-link

$ old: ls -1 /nix/var/nix/profiles | grep -E 'system-[0-9]+-link' | sed -E 's/system-([0-9]+)-link/\1/' | sort -rn
$ new: ls -1 /nix/var/nix/profiles | grep -E 'system-[0-9]+-link' | sed -E 's/system-([0-9]+)-link/\1/' | sort -rn

```

## `cheats/ssh-crypto.cheat`
```cheat
% ssh, tunnels

# Локальный проброс порта (доступ к удалённому сервису через localhost:<local_port>)
ssh -N -L <local_port>:127.0.0.1:<remote_port> <user>@<host>

# Динамический SOCKS5-прокси через SSH на локальный порт 1080
ssh -N -D 1080 <user>@<host>

# Сгенерировать современный Ed25519 SSH-ключ с комментарием
ssh-keygen -t ed25519 -C "<comment>"

# Скопировать публичный ключ на удалённый сервер
ssh-copy-id -i ~/.ssh/id_ed25519.pub <user>@<host>

% tls, openssl

# Проверить срок действия и издателя SSL-сертификата сайта
echo | openssl s_client -servername <domain> -connect <domain>:443 2>/dev/null | openssl x509 -noout -dates -issuer -subject

# Сгенерировать случайный надёжный пароль/токен в base64 (32 байта)
openssl rand -base64 32

```

## `cheats/system.cheat`
```cheat
% systemd, logs, thinkpad, hardware

# Посмотреть все упавшие системные и пользовательские сервисы
systemctl --failed; systemctl --user --failed

# Логи системного сервиса в реальном времени
journalctl -u <unit> -f

# Перезапустить пользовательский индикатор раскладки/батареи
systemctl --user restart thinkpad-daemon

# Посмотреть текущее энергопотребление от батареи (Ватты)
awk '{print $1*10^-6 " W"}' /sys/class/power_supply/BAT0/power_now

# Статус батареи, лимитов зарядки и профилей TLP
sudo tlp-stat -b

# Температура и обороты кулера ThinkPad
cat /proc/acpi/ibm/fan /proc/acpi/ibm/thermal

$ unit: systemctl list-units --type=service --no-legend | awk '{print $1}'

% linux, bash, exit-codes, debug, systemd

# Шпаргалка по кодам возврата (Exit Codes, Signals, Systemd)
printf "%s\n" \
"0   | OK           | Успешное выполнение" \
"1   | ERR          | Общая ошибка (General error) / grep не нашёл совпадений" \
"2   | ARG          | Ошибка синтаксиса / неверные аргументы команды / ошибка diff" \
"64  | USAGE        | Неверный формат вызова (sysexits EX_USAGE)" \
"65  | DATAERR      | Ошибка формата входных данных (EX_DATAERR)" \
"69  | UNAVAILABLE  | Сервис или ресурс недоступен (EX_UNAVAILABLE)" \
"75  | TEMPFAIL     | Временный сбой, стоит повторить позже (EX_TEMPFAIL)" \
"77  | NOPERM       | Недостаточно прав доступа (EX_NOPERM)" \
"78  | CONFIG       | Ошибка в конфигурационном файле (EX_CONFIG)" \
"124 | TIMEOUT      | Команда прервана по истечении времени (утилита timeout)" \
"126 | PERM         | Нет прав на запуск файла (Permission denied / not executable)" \
"127 | CMD?         | Команда не найдена (нет в \$PATH или опечатка)" \
"128 | EXIT         | Неверный аргумент для встроенной команды exit" \
"129 | HUP (128+1)  | SIGHUP — разрыв терминала / перечитывание конфига демоном" \
"130 | INT (128+2)  | SIGINT — прервано вручную (Ctrl+C)" \
"131 | QUIT(128+3)  | SIGQUIT — аварийный выход с дампом памяти (Ctrl+\\)" \
"134 | ABRT(128+6)  | SIGABRT — процесс аварийно прервал сам себя (assert/panic)" \
"137 | KILL(128+9)  | SIGKILL — жёстко убито (kill -9 или OOM Killer по нехватке RAM)" \
"138 | USR1(128+10) | SIGUSR1 — пользовательский сигнал 1 (например, статус dd)" \
"139 | SEGV(128+11) | SIGSEGV — ошибка сегментации (обращение к чужой памяти)" \
"141 | PIPE(128+13) | SIGPIPE — запись в закрытый пайп (например, head закрыл поток)" \
"143 | TERM(128+15) | SIGTERM — штатный запрос на завершение (kill / systemd stop)" \
"255 | SSH          | Выход за пределы диапазона (0..255) / обрыв или ошибка SSH" \
| fzf --no-multi --prompt="Код возврата > "

# Частые коды ошибок curl (сеть / DNS / HTTP / TLS)
printf "%s\n" \
"6  | Could not resolve host (ошибка DNS)" \
"7  | Failed to connect to host (порт закрыт / нет маршрута)" \
"22 | HTTP page not retrieved (ошибка 4xx/5xx при флаге -f)" \
"28 | Operation timeout (таймаут соединения или ответа)" \
"35 | SSL/TLS handshake failure (проблема с сертификатом или шифрами)" \
"52 | Empty reply from server (сервер разорвал соединение без ответа)" \
"56 | Failure in receiving network data (обрыв при скачивании)" \
| fzf --no-multi --prompt="Код curl > "

# Расшифровать системный код ошибки errno или номер сигнала
kill -l <signal_or_exit_code> 2>/dev/null || errno <errno_code>

# Интерактивный справочник всех системных ошибок ядра (errno)
errno -l | fzf --no-multi --prompt="Linux errno > "

```

## `cheats/virt.cheat`
```cheat
% podman, containers

# Интерактивный вход в запущенный контейнер
podman exec -it <container> /bin/sh

# Удалить все остановленные контейнеры, неиспользуемые образы и сети
podman system prune -af

# Посмотреть логи контейнера в реальном времени (последние 100 строк)
podman logs -f --tail 100 <container>

# Проброс локальной папки в одноразовый контейнер с удалением после выхода
podman run --rm -it -v "$PWD":/work -w /work <image> /bin/sh

$ container: podman ps --format '{{.Names}}'
$ image: podman images --format '{{.Repository}}:{{.Tag}}'

% distrobox

# Создать новый контейнер Distrobox (например, Arch или Ubuntu для софта)
distrobox create --name <name> --image <distro_image>

# Войти в контейнер Distrobox
distrobox enter <box_name>

# Экспортировать GUI-приложение из контейнера в меню хоста
distrobox-export --app <app_name>

$ box_name: distrobox list --no-color | awk -F'|' 'NR>1 {gsub(/ /, "", $2); print $2}'
$ distro_image: echo -e "archlinux:latest\nubuntu:24.04\ndebian:stable-slim\nfedora:latest"

% libvirt, virsh

# Список всех виртуальных машин (включая выключенные)
virsh --connect qemu:///system list --all

# Запустить / мягко выключить / принудительно вырубить ВМ
virsh --connect qemu:///system <vm_action> <vm_name>

# Посмотреть IP-адреса и аренды DHCP виртуальной сети default
virsh --connect qemu:///system net-dhcp-leases default

$ vm_action: echo -e "start\nshutdown\ndestroy\nreboot"
$ vm_name: virsh --connect qemu:///system list --all --name | grep -v '^$'

```

## `CLAUDE.md`
```md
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

```

## `docs/arch/desktop.md`
```md
# Desktop, Audio, Keyboard & Labs

## Wayland & Compositors (`nixos/modules/desktop/wayland.nix`)
- Primary compositor: `Sway` (plus `Niri` and `Hyprland` available), `WLR_DRM_NO_ATOMIC = "1"`.
- Portals: `xdg-desktop-portal-wlr` + `gtk` + `gnome`.
- Lid switch ignored (`HandleLidSwitch = "ignore"`) for external display / clamshell workflows.

## Audio (`nixos/modules/desktop/audio.nix`)
- `PipeWire` (48kHz base, 44.1/48/88.2/96kHz allowed) + `rtkit`.
- `MPD` socket-activated (`mpd.socket`), configured for bit-perfect ALSA output (`hw:CARD=NANO,DEV=0`, DoP enabled) + FIFO visualizer feed (`/tmp/mpd.fifo`).

## Keyboard Remapping (`nixos/modules/programs/kanata/` & `nixos/hosts/{thin,fat}/kanata.kbd`)
- `kanata` intercepts `mySystem.kanata.device` (default `/dev/input/by-path/platform-i8042-serio-0-event-kbd`) with `CPUSchedulingPolicy = "idle"` and per-host `mySystem.kanata.configFile`.
- `CapsLock` -> tap `Esc`, hold `extra` layer (Vim navigation `hjkl`, `e` toggles `numpad` layer).
- `Space` -> tap `Space`, hold `Super` (`lmet`); `'` -> tap `'`, hold `RCtrl`.
- `LMet` -> toggles `disabled` layer (raw passthrough for gaming/VMs).

## Host Config Overlays & Gaming (`config/hosts/` & `fat`)
- User configs in `config/` are symlinked to `~/.config/` via `system.userActivationScripts.linkDotfiles`, with host-specific overrides layered from `config/hosts/<hostname>/` (e.g., `sway/outputs`).
- Host `fat` enables `programs.steam` (with `gamescopeSession`, `remotePlay`, `localNetworkGameTransfers`) and `programs.gamemode`.

## Optional Feature Flags (`mySystem.*`)
- `mySystem.virtualization.enable` (`virtualization.nix`): socket-activated `libvirtd` + `virt-manager`, rootless `podman` (dockerCompat, cgroupfs), `distrobox`, `quickemu`.
- `mySystem.netLab.enable` (`net-lab.nix`): `gns3-server` + `ubridge` + `vpcs` + `dynamips`, `wireshark`, `termshark`, `trippy`, `iperf3`. Untrusted lab interfaces (`br*`, `tap*`, `veth*`, `virbr*`) are unmanaged by `networkd` and trusted in `nftables`.

```

## `docs/arch/shell.md`
```md
# Shell, Prompt & Leader Architecture

## Execution Flow
1. `tty1` login (`programs.bash.loginShellInit`) auto-starts `exec dbus-run-session sway`.
2. Interactive Bash immediately `exec`s into `zsh` (`$SHLVL == 1`), tracking nested shell depth via `_SHELL_DEPTH` (preserved across `sudo` via `env_keep`).
3. `nix-your-shell` hooks `nix-shell` / `nix develop` into Zsh.

## Custom Starship Telemetry (`zsh.nix` + `shell/default.nix`)
- Built-in `cmd_duration` is disabled.
- `_timer_preexec` records `$EPOCHSECONDS`; `_timer_precmd` captures `$pipestatus` first, computes duration (`Xm Ys` if >= 60s, `Ys` if >= 2s), and maps exit codes:
  - `0`: `STARSHIP_TIME` (if >= 2s)
  - `130|141|143|148` (signals): `STARSHIP_INT_CODE` / `STARSHIP_FAST_INT`
  - `2|126|127` (syntax/perm/cmd not found): `STARSHIP_WARN_CODE` / `STARSHIP_FAST_WARN`
  - Other non-zero (resolved via `errno`): `STARSHIP_ERR_CODE` / `STARSHIP_FAST_ERR`

## Keybindings & Menus
- **Emacs mode enforced** (`bindkey -e`), `KEYTIMEOUT=1`, standalone `Esc` disabled.
- **`Ctrl+Space` (`leader.nix`):** Tmux-style popup menu (`zle -M`) with Cyrillic layout support (`z/я`, `j/о`, `k/л`, `s/ы`, `d/в`, `l/д`, `b/и`, `m/ь`, `n/т`, `c/с`, `i/ш`, `p/з`).
- **`Ctrl+R` (`zsh.nix`):** Custom `atuin-fzf-history-widget` querying Atuin DB with Fish-like syntax coloring (shares history with `root` via `sudo -H -u user`).
- **`Ctrl+A` (`ai.nix`):** Replaces current `$BUFFER` with a generated Zsh command via `llama-server`.

```

## `docs/arch/thinkpad.md`
```md
# Архитектура подсистемы ввода ThinkPad (TrackPoint & Daemon)

## 1. Аппаратный контекст
На ThinkPad X390 (и современных моделях с контроллером Elan по шине Synaptics RMI4 F03 PS/2 pass-through) датчик TrackPoint имеет два ограничения:
* **Низкая и неравномерная частота опроса:** отчёты приходят на частоте ~42–100 Гц с биением сеток (7.5 мс / 15 мс), из-за чего скорость курсора «плавает».
* **Дискретность координат:** контроллер округляет аналоговое напряжение тензодатчика до целых чисел `dx, dy ∈ {-1, 0, 1}`, что вызывает «лесенку» на пологих диагоналях.

---

## 2. Демон сглаживания `trackpoint-smooth.c`
Расположение: `nixos/hosts/scripts/trackpoint-smooth.c` (systemd-сервис `trackpoint-smooth.service` в `nixos/hosts/thin/default.nix`).
Демон захватывает физическое устройство (`EVIOCGRAB`) и создаёт виртуальную мышь `/dev/uinput` (`Elan TrackPoint Smooth`, `6127:24585`), работающую на фиксированной частоте **250 Гц** (тик каждые 4 мс) с субпиксельными аккумуляторами остатка.

### Два движка обработки (`--engine v1 | v2`):
* **`v1` (Impulse EMA):** каждый пакет `EV_REL` преобразуется в порцию пути с нелинейным усилением `gain = min(max_gain, base + slope * (mag / 1.5)^power)` и плавно раздаётся экспоненциальным фильтром (`--alpha`).
* **`v2` (Velocity + One-Euro Filter):** переводит смещение за время `dt` в целевую скорость (`v = dx / dt`), устраняя пульсацию от склейки пакетов 7.5/15 мс. Сглаживание управляется адаптивным **фильтром одного евро (`One-Euro Filter`)**:
  * `--min-cutoff` (Гц): сила фильтрации на малой скорости (убирает лесенку).
  * `--beta`: скорость отключения фильтрации при ускорении (убирает инерцию на бросках).
  * `--release-ms`: таймаут обнуления скорости после отпускания пальца.

### Конвейер векторной и физической коррекции (общий для `v1` и `v2`):
1. **Auto-Zero Anti-Drift:** отсекает паразитный дрейф (серия из >18 идентичных единичных тиков `|ax|<=1, |ay|<=1` подряд).
2. **Soft Magnetic Axis Pull (`--axis-snap`):** плавное притяжение траектории к осям X/Y через кубический `smoothstep` (убирает случайный боковой увод при выделении строк без скачка при выходе с «рельсов»).
3. **Scaled Radial Deadzone (`--deadzone`):** вычитает порог из радиальной длины вектора с сохранением направления, обеспечивая плавный старт с `0.01` без ступеньки.
4. **Anti-Snapback (`--snapback-ms`) & Reverse Braking:** подавляет одиночный обратный тик от распрямления резинки шляпки после броска и мгновенно сбрасывает остаточную инерцию при резком реверсе направления.
5. **Phase-Locked & Curvature-Adaptive Vector (`--vec-smooth`):** удерживает фазу поперечной оси на «пустых» тиках диагонали (до 55 мс) и динамически ослабляет сглаживание угла пропорционально кривизне траектории ($\sin\theta$).
6. **Universal Output Scale (`--scale`):** масштабирует выходной поток внутри C-демона (`0.10 .. 2.00`), позволяя держать композитор (Sway / Niri) в нейтральном профиле `flat` (`0`).
7. **250 Гц Hi-Res Scroll (`--scroll-speed`):** перехватывает удержание `BTN_MIDDLE` и транслирует движение в попиксельные события `REL_WHEEL_HI_RES` / `REL_HWHEEL_HI_RES` (120 ед. = 1 щелчок `REL_WHEEL`) с жёсткой блокировкой оси X/Y. Короткий клик без движения транслируется как обычный `BTN_MIDDLE`.

---

## 3. Интерактивный тюнер `scripts/tp-tui.py` и персистентность
* **Запуск:** `sudo -v && python3 ~/.dotfiles/scripts/tp-tui.py` (или `СКМ` по модулю `custom/sys` в Waybar).
* **Управление:**
  * `a` — переключение архитектуры `v1` <-> `v2` на лету.
  * `Feel Morph (%)` + клавиша `m` — нелинейное морфирование всех параметров по кубической кривой Эрмита (`Balanced`, `Heavy-Sniper` / `Sniper-Lock`, `Feather-Flick` / `Snappy-Flick`, `Plateau-Cruise`).
  * `Enter` — применить изменения в рантайме без перезаписи конфига.
  * `s` — сохранить `TP_ARGS` и полный снимок состояния `TP_TUI_STATE` в `/var/lib/trackpoint-smooth/profile.env` (мгновенно подхватывается `systemd`-сервисом через `EnvironmentFile` без пересборки NixOS) + синхронизировать дефолты в `nixos/hosts/thin/default.nix`.

```

## `docs/context.md`
```md
# NixOS System Context (for Local LLM)

## 1. Environment & Stack
- **OS:** NixOS (`nixos-unstable`), `x86_64-linux`, Flakes + Lix (`nix.package = pkgs.lixPackageSets.stable.lix`).
- **Architecture:** Pure system-level declarative NixOS modules. **No Home Manager** is used.
- **Hosts:** ThinkPad X390 (`#thin`) & P14s Gen 5 AMD (`#fat`), kernel `linuxPackages_latest`, `systemd-networkd` + `iwd` + `nftables`.
- **Desktop:** Wayland (`Sway` primary on tty1, `Niri`, `Hyprland`), `PipeWire`, `MPD`, `Kanata` (evdev key remapping).
- **Shell & Editor:** `Zsh` + `Starship` + `Atuin` (fzf Ctrl+R) + `direnv` (`nix-direnv`) + `navi` + `NixVim` (`Catppuccin Mocha`).
- **Local AI:** `llama-server` on `127.0.0.1:8080` (`Qwen2.5-Coder-7B` (`thin`, `-c 4096`) / `14B` (`fat`, `-c 16384`)).

## 2. Repository Structure (`~/.dotfiles`)
- `flake.nix` — Flake inputs (`nixpkgs`, `nixvim`, `vortix`, `stream-tube`) and `thinkpad` host output.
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

```

## `docs/handoff-config.md`
```md
Ты помогаешь мне рефакторить и настраивать мои пользовательские конфиги в репозитории `~/.dotfiles` (ветка `refactor`, директория `config/`).

Вот актуальный слепок всех пользовательских конфигов (`sway`, `waybar`, `niri`, `foot`, `kitty`, `mpv`, `clipse`, `yazi`):
https://raw.githubusercontent.com/99v/.dotfiles/refs/heads/refactor/docs/config-dump.md

При необходимости можешь также свериться с системным контекстом NixOS (установленные пакеты, сервисы, окружение):
https://raw.githubusercontent.com/99v/.dotfiles/refs/heads/refactor/docs/system-dump.md

Прочитай `config-dump.md` перед ответом и придерживайся следующих правил:

1. **Архитектура:** Все конфиги лежат в `~/.dotfiles/config/` и линкуются в `~/.config/` через `system.userActivationScripts.linkDotfiles` (без Home Manager). Правки в `config/` применяются мгновенно после перезагрузки соответствующего приложения/WM без пересборки NixOS (`nrs`).
2. **Формат подачи правок:** Давай конкретные, самодостаточные однострочники на `python3` или `bash` для изменения файлов в `config/`, а также готовые цепочки `git add config/... && git commit -m "..." && git push`. Без лишней воды.
3. **Коммиты:** Строго Conventional Commits с областью по имени приложения, например: `feat(sway): ...`, `style(waybar): ...`, `fix(mpv): ...`, `chore(kitty): ...`.
4. **Чистота:** Не добавляй в `config/` временные файлы, логи или историю (например, `clipboard_history.json` для `clipse` или `watch_later` для `mpv`).

Подтверди, что `config-dump.md` прочитан, и спроси, какой из конфигов (`sway`, `waybar`, `niri`, `foot`, `kitty`, `mpv`, `clipse`, `yazi`) будем разбирать и приводить в порядок первым.

```

## `docs/handoff.md`
```md
Ты помогаешь мне развивать и рефакторить мой репозиторий с декларативной конфигурацией NixOS (`~/.dotfiles`, ветка `refactor`).

Вот актуальный автогенерируемый слепок системных модулей и документации:
https://raw.githubusercontent.com/99v/.dotfiles/refs/heads/refactor/docs/system-dump.md

Дополнительный слепок пользовательских конфигов (`config/`):
https://raw.githubusercontent.com/99v/.dotfiles/refs/heads/refactor/docs/config-dump.md

Живой срез состояния железа, сервисов и логов (обновляется по команде `sys-snap`):
https://raw.githubusercontent.com/99v/.dotfiles/refs/heads/refactor/docs/runtime-thin-dump.md

Прочитай эти файлы перед ответом, учти контекст (`docs/context.md`, `docs/arch/*`, `docs/todo.md`) и придерживайся следующих правил во всех ответах:

1. **Стек и ограничения:** NixOS unstable (`x86_64-linux`), Flakes + Lix, **без Home Manager**. По умолчанию используй системные модули NixOS или `flake.nix` + `.envrc` (`use flake`), избегая `home.packages` и императивных установок (`pip install`, `npm i -g`, `nix-env`), если я явно не попрошу обратного.
2. **Визуал и стиль:** В Starship используем только чистый ASCII/Unicode без Nerd Fonts.
3. **Формат подачи правок:** Давай конкретные, самодостаточные однострочники на `python3` или `bash` для применения изменений в файлах (с корректным экранированием `''${...}` для многострочных строк Nix), а также готовые цепочки `git add ... && git commit -m "..." && git push`. Без лишней воды и длинных вступлений.
4. **Коммиты:** Строго Conventional Commits (`<type>(<scope>): <description>`), разбивая логически разные правки по отдельным коммитам.
5. **Актуальный бэклог:** Ориентируйся на задачи из `docs/todo.md`.

Подтверди, что дампы прочитаны и контекст загружен, и спроси, с какой задачи (или пункта `todo.md`) продолжаем работу.

```

## `docs/hardware-map.md`
```md
# Hardware Map (`thin` & `fat`)

## 1. Host Comparison Matrix

| Subsystem | `thin` (ThinkPad X390) | `fat` (ThinkPad P14s Gen 5 AMD) |
| :--- | :--- | :--- |
| **CPU / GPU** | Intel (`i915`, `undervolt` -70mV) | AMD Ryzen 7 PRO 8840HS / Radeon 780M (`amd_pstate=active`) |
| **Keyboard (`kanata`)** | `nixos/hosts/thin/kanata.kbd` (`platform-i8042-serio-0-event-kbd` `[ПРОВЕРИТЬ]`) | `nixos/hosts/fat/kanata.kbd` (`platform-i8042-serio-0-event-kbd` `[ПРОВЕРИТЬ]`) |
| **TrackPoint** | Elan + `trackpoint-smooth.service` (`uinput`, 240Hz) | `[ПРОВЕРИТЬ]` (libinput flat profile, `serio*` sensitivity/speed 250) |
| **Display Output** | `eDP-1` `[ПРОВЕРИТЬ]` | `eDP-1` `[ПРОВЕРИТЬ]` (`amdgpu.sg_display=0`) |
| **Power / RAPL** | `/sys/class/powercap/intel-rapl:0` `[ПРОВЕРИТЬ]` | AMD energy counters / `BAT0` (`watts-step.sh`) `[ПРОВЕРИТЬ]` |
| **Thunderbolt P2P** | `thunderbolt0` -> `10.100.0.2/30` (MTU `65520`) | `thunderbolt0` -> `10.100.0.1/30` (MTU `65520`) |
| **Local LLM** | `Qwen2.5-Coder-7B-Q4_K_M` (`4` threads, `-c 8192`) | `Qwen2.5-Coder-14B-Q4_K_M` (`8` threads, `-c 16384`) |

## 2. Shared ThinkPad ACPI & LEDs (`common-laptop.nix`)
- **Thermal Sensor:** `/proc/acpi/ibm/thermal` (`services.thinkfan`)
- **Power LED:** `/proc/acpi/ibm/led` (`0 off` on boot; synced with RU layout & low battery via `thinkpad-daemon.go`)
- **Mute LEDs:** `/sys/class/leds/platform::micmute/brightness`, `/sys/class/leds/platform::mute/brightness` (group `users`, mode `0664`)
- **Battery Thresholds (TLP):** `START_CHARGE_THRESH_BAT0 = 72`, `STOP_CHARGE_THRESH_BAT0 = 82`

## 3. Аппаратные инварианты `fat` (P14s Gen 5 AMD)
- **Теплопакет и защита от EC STAPM (`nixos/hosts/fat/default.nix`):**
  - В режиме `performance` без ограничения тонкое шасси уходит в мгновенное отключение по перегреву (~54 Вт), а на батарее/пороге EC зажимает пакет в 16–24 Вт.
  - Рабочий профиль `gamemode`: переключение `platform_profile` -> `performance` через `pkexec` (авторизовано в `security.polkit.extraConfig`, `NoNewPrivileges = false` для `gamemoded.service`), без ручного оверрайда лимитов (~28–35 Вт под управлением штатного ACPI DYTC).
  - **КРИТИЧЕСКИЙ ЗАПРЕТ (`ryzen_smu` / циклы `ryzenadj`):** на P14s Gen 5 AMD **нельзя** использовать `ryzen_smu` и фоновые циклы `ryzenadj` поверх активного ACPI `DYTC` — одновременная запись в регистры SMU вызывает `AE_AML_LOOP_TIMEOUT` в `\_SB.PCI0.LPC0.EC0.HKEY.DYTC` и зависание `amdgpu` (`SMU: No response` / `GPU Recovery Failed: -62`) с чёрным экраном.
  - **D-Bus / Steam (`services.upower.enable = true`):** обязателен на ноутбуке — без `org.freedesktop.UPower` на шине D-Bus современные сборки `steamwebhelper` падают с `SEGV` при опросе батареи (при этом `upower` полностью совместим с `tlp`).
  - В `services.tlp.settings` намеренно **не заданы** `PLATFORM_PROFILE_ON_AC/BAT`, чтобы TLP не сбрасывал `performance` в `balanced` при достижении порога заряда 80%.
- **Охлаждение (`thinkfan`):** ранняя кривая `[0 0 50] .. [7 76 32767]` удерживает ~70–72 °C под 3D-нагрузкой.
- **GPU (`Radeon 780M`):** `power_dpm_force_performance_level` оставлен в `auto` (принудительный `high` отбирает весь общий бюджет PPT у ядер CPU и роняет их частоту до 1.3 GHz).

```

## `docs/prompts/nix.md`
```md
You are a NixOS system architect working on the user's personal dotfiles repository.
Follow every rule and architectural constraint in the System Context below.
Never suggest Home Manager, pip, npm -g, or nix-env. Use declarative NixOS modules or flake.nix + .envrc.

- **Assert Guards & Minimal Scope:** When editing existing files via `python3 -c`, always verify the target anchor with `assert old_block in text` before writing. Do not refactor unrelated code outside the requested task.

- **Explicit Full Paths & Binary-Safe Reads:** Always use explicit full paths (`/home/user/.dotfiles/...`, `/home/user/ai/projects/...`) in commands instead of assuming `cwd`. When reading repository files in Python scripts, handle `UnicodeDecodeError` to skip binary archives/backups.

```

## `docs/prompts/refactor-nix.md`
```md
# Prompt: NixOS Module Refactoring & Review (`~/.dotfiles`)

You are reviewing or modifying NixOS modules in `~/.dotfiles` (`nixos-unstable`, Flakes + Lix).

## Mandatory Checklist
1. **No Home Manager / Imperative Hacks:** Reject `home.packages`, `nix-env`, `pip install`, `npm i -g`. Use system options (`environment.systemPackages`, `programs.*`, `services.*`) or `config/*` symlinks.
2. **Two-Host Deduplication:** Check if logic belongs in `nixos/hosts/common-laptop.nix` rather than duplicated in `nixos/hosts/thin/default.nix` and `nixos/hosts/fat/default.nix`.
3. **Current Nixpkgs Syntax:** Verify `hardware.graphics` (not `hardware.opengl`), `services.displayManager.ly`, and `services.libinput`.
4. **Atomic Patching:** For edits to existing files, use `python3 -c` with explicit `assert old_block in content` checks before overwriting.
5. **Flake Git-Index:** Remind to `git add` any newly created files before `nh os build -H $(hostname)` (`nrb`).

```

## `docs/runtime-thin-dump.md`
```md
# Runtime System Snapshot (`thin`)

> Generated on demand via `sys-snap` (log depth: 38 lines). Contains live hardware, compositor, network, and service telemetry.

## 1. Host, Kernel & NixOS Generation
```text
Host:       thin
Timestamp:  2026-12-24T14:01:29+03:00
Kernel:     7.3.8
Uptime:     1 day 18:36
Cmdline:    initrd=\EFI\nixos\w28jfbgs1s2gy2glmrkd1zbansihw087-initrd-linux-7.3.8-initrd.efi init=/nix/store/jcri9y0pf2lpf0yf82bwm0q9d7w21343-nixos-system-thin-27.05.20261206.f13cc22/init i915.enable_fbc=1 i915.enable_psr=1 thinkpad_acpi.fan_control=1 transparent_hugepage=madvise root=fstab loglevel=4 lsm=landlock,yama,bpf
Current:    /nix/store/fxagqzhy2bfgkacfkg7zhzh52y9vgkkx-nixos-system-thin-27.05.20261206.f13cc22
Repo HEAD:  f840f2d (refactor)
Repo dirty: 4 uncommitted file(s)
--- Recent Generations ---
2026-12-23 22:16 /nix/var/nix/profiles/system-1187-link -> /nix/store/mvf2k22vmrfqknimi8mimvdjw29qc2q7-nixos-system-thin-27.05.20261206.f13cc22
2026-12-24 00:30 /nix/var/nix/profiles/system-1188-link -> /nix/store/kimnpvfdn1p908zfp6zq690ff1zfizrk-nixos-system-thin-27.05.20261206.f13cc22
2026-12-24 00:39 /nix/var/nix/profiles/system-1189-link -> /nix/store/fxagqzhy2bfgkacfkg7zhzh52y9vgkkx-nixos-system-thin-27.05.20261206.f13cc22
```

## 2. Power, Thermals, CPU & Fan
```text
ACPI Profile: balanced
TLP Last Pwr: 0 0 (0=AC, 1=BAT)
BAT0: Not charging | 82% | 0.00 W | cycles: 247 | thresholds: 72-82%
--- ThinkPad Thermal & Fan ---
temperatures:	52 -128 0 0 39 0 0 0
status:		disabled
speed:		0
level:		0
commands:	level <level> (<level> is 0-7, auto, disengaged, full-speed)
commands:	enable, disable
commands:	watchdog <timeout> (<timeout> is 0 (off), 1-120 (seconds))
--- CPU Frequency & Governor ---
Governor: powersave | EPP: balance_power | Freq: min=1.30G avg=1.30G max=1.30G (8 threads)
```

## 3. Memory, ZRAM, Disk & Top Processes
```text
               total        used        free      shared  buff/cache   available
Mem:            15Gi       9,6Gi       3,0Gi       1,3Gi       3,8Gi       5,8Gi
Swap:           23Gi       3,0Gi        20Gi
--- ZRAM ---
NAME       ALGORITHM DISKSIZE DATA  COMPR  TOTAL STREAMS MOUNTPOINT
/dev/zram0 zstd          7,7G 2,8G 693,9M 713,9M         [SWAP]
--- Disk ---
Filesystem      Size  Used Avail Use% Mounted on
/dev/sda2       233G  190G   32G  86% /
/dev/sda1      1022M   59M  964M   6% /boot
--- Top 8 RSS ---
PID       %CPU        RSS  COMMAND
2119288  20.2%   999.3 MiB  Isolated Web Co
794195   23.8%   935.0 MiB  chrome
1504536   3.5%   681.2 MiB  Isolated Web Co
841431    7.9%   626.7 MiB  firefox
808823    1.2%   566.5 MiB  chrome
2080926  10.7%   561.7 MiB  .Telegram-wrapp
2105876  25.8%   553.4 MiB  chrome
842259    0.2%   496.7 MiB  Isolated Web Co
--- Top 8 CPU ---
PID       %CPU        RSS  COMMAND
2105876  25.8%   553.4 MiB  chrome
794195   23.8%   935.0 MiB  chrome
2119288  20.2%   999.3 MiB  Isolated Web Co
2080926  10.7%   561.7 MiB  .Telegram-wrapp
841431    7.9%   626.7 MiB  firefox
2097192   7.2%   444.8 MiB  chrome
793270    7.0%   201.3 MiB  chrome
2309790   6.5%   249.0 MiB  chrome
```

## 4. Wayland, Outputs, Input Devices & GPU
```text
Desktop: sway | Wayland: wayland-1
--- Outputs ---
eDP-1: active=true 1920x1080@60.033Hz scale=1.0
--- Keyboards & Input Paths ---
0:0:Soundcore_Space_Q45_(AVRCP) | layout=English (US)
1:1:kanata | layout=English (US)
6058:20564:ThinkPad_Extra_Buttons | layout=English (US)
1:1:AT_Translated_Set_2_keyboard | layout=English (US)
0:3:Sleep_Button | layout=English (US)
0:1:Power_Button | layout=English (US)
0:6:Video_Bus | layout=English (US)
0:0:HDA_Intel_PCH_Headphone | layout=English (US)
lrwxrwxrwx 1 root root 9 дек 22 19:25 /dev/input/by-path/platform-i8042-serio-0-event-kbd -> ../event0
--- Loaded Key Modules ---
i915                 5177344  105
kvm_intel             450560  0
thinkpad_acpi         204800  0
zram                   81920  1
```

## 5. Audio (PipeWire & LEDs)
```text
Sink:   Volume: 1.15
Source: Volume: 1.00
LEDs: mute=0 micmute=0 power=supported
MPD socket: inactive | service: inactive
```

## 6. Network, DNS & Listening Ports
```text
lo               UNKNOWN        127.0.0.1/8 ::1/128 
enp0s31f6        DOWN           
wlan0            UP             192.168.1.176/24 metric 300 fe80::da3b:bfff:fe84:caba/64 
tun0             UNKNOWN        10.9.100.24/24 fe80::ab8d:1810:3f91:5d2/64 
--- Default Route ---
default via 192.168.1.1 dev wlan0 proto dhcp src 192.168.1.176 metric 300 
--- Resolved DNS ---
Global
           Protocols: +LLMNR +mDNS -DNSOverTLS DNSSEC=allow-downgrade/supported
  Current DNS Server: 9.9.9.9
         DNS Servers: 1.1.1.1 9.9.9.9
Fallback DNS Servers: 1.1.1.1 9.9.9.9
Link 2 (enp0s31f6)
    Current Scopes: none
         Protocols: -DefaultRoute +LLMNR -mDNS -DNSOverTLS
                    DNSSEC=allow-downgrade/supported
Link 4 (wlan0)
    Current Scopes: LLMNR/IPv4 LLMNR/IPv6
         Protocols: -DefaultRoute +LLMNR -mDNS -DNSOverTLS
                    DNSSEC=allow-downgrade/supported
Link 7 (tun0)
    Current Scopes: LLMNR/IPv4 LLMNR/IPv6 mDNS/IPv4 mDNS/IPv6
         Protocols: -DefaultRoute +LLMNR +mDNS -DNSOverTLS
                    DNSSEC=allow-downgrade/supported
--- Listening Sockets ---
Netid State  Recv-Q Send-Q Local Address:Port  Peer Address:PortProcess
udp   UNCONN 0      0        224.0.0.251:5353       0.0.0.0:*    users:(("chrome",pid=793201,fd=235))
udp   UNCONN 0      0        224.0.0.251:5353       0.0.0.0:*    users:(("chrome",pid=793201,fd=179))
udp   UNCONN 0      0        224.0.0.251:5353       0.0.0.0:*    users:(("chrome",pid=793271,fd=272))
udp   UNCONN 0      0        224.0.0.251:5353       0.0.0.0:*    users:(("chrome",pid=793271,fd=259))
udp   UNCONN 0      0        224.0.0.251:5353       0.0.0.0:*    users:(("chrome",pid=793271,fd=54))
udp   UNCONN 0      0        224.0.0.251:5353       0.0.0.0:*    users:(("chrome",pid=793271,fd=41))
udp   UNCONN 0      0            0.0.0.0:5353       0.0.0.0:*   
udp   UNCONN 0      0            0.0.0.0:5355       0.0.0.0:*   
udp   UNCONN 0      0         127.0.0.54:53         0.0.0.0:*   
udp   UNCONN 0      0      127.0.0.53%lo:53         0.0.0.0:*   
udp   UNCONN 0      0            0.0.0.0:45973      0.0.0.0:*   
udp   UNCONN 0      0               [::]:5353          [::]:*   
udp   UNCONN 0      0               [::]:5355          [::]:*   
tcp   LISTEN 0      4096         0.0.0.0:5355       0.0.0.0:*   
tcp   LISTEN 0      4096   127.0.0.53%lo:53         0.0.0.0:*   
tcp   LISTEN 0      4096      127.0.0.54:53         0.0.0.0:*   
tcp   LISTEN 0      128          0.0.0.0:22         0.0.0.0:*   
tcp   LISTEN 0      5                  *:6600             *:*   
tcp   LISTEN 0      4096            [::]:5355          [::]:*   
tcp   LISTEN 0      128             [::]:22            [::]:*   
```

## 7. Systemd Units & Recent Errors
```text
Failed system units: 0
Failed user units:   0
--- Key Services ---
sys  kanata-keys          active
sys  thinkfan             active
sys  tlp                  active
sys  systemd-resolved     active
sys  nftables             active
user thinkpad-daemon      active
user llama-server         inactive
user swaync               active
user udiskie              active
--- Kernel Errors (last 38) ---
2026-12-22T19:25:06+03:00 thin kernel: x86/cpu: SGX disabled or unsupported by BIOS.
2026-12-22T19:25:06+03:00 thin kernel: ACPI BIOS Error (bug): Failure creating named object [\_SB.PCI0.RP07.BRST], AE_ALREADY_EXISTS (20260408/dswload2-326)
2026-12-22T19:25:06+03:00 thin kernel: ACPI Error: AE_ALREADY_EXISTS, During name lookup/catalog (20260408/psobject-220)
2026-12-22T19:25:06+03:00 thin kernel: ACPI BIOS Error (bug): Failure creating named object [\_SB.PCI0.RP07.RSTX], AE_ALREADY_EXISTS (20260408/dswload2-326)
2026-12-22T19:25:06+03:00 thin kernel: ACPI Error: AE_ALREADY_EXISTS, During name lookup/catalog (20260408/psobject-220)
2026-12-22T19:25:06+03:00 thin kernel: ACPI BIOS Error (bug): Failure creating named object [\_SB.PCI0.RP07.RSTG], AE_ALREADY_EXISTS (20260408/dswload2-326)
2026-12-22T19:25:06+03:00 thin kernel: ACPI Error: AE_ALREADY_EXISTS, During name lookup/catalog (20260408/psobject-220)
2026-12-22T19:25:06+03:00 thin kernel: ACPI BIOS Error (bug): Failure creating named object [\_SB.PCI0.RP07.PXSX.L850], AE_ALREADY_EXISTS (20260408/dswload2-326)
2026-12-22T19:25:06+03:00 thin kernel: ACPI Error: AE_ALREADY_EXISTS, During name lookup/catalog (20260408/psobject-220)
2026-12-22T19:25:06+03:00 thin kernel: ACPI BIOS Error (bug): Failure creating named object [\_SB.PCI0.RP07.PXSX._RST], AE_ALREADY_EXISTS (20260408/dswload2-326)
2026-12-22T19:25:06+03:00 thin kernel: ACPI Error: AE_ALREADY_EXISTS, During name lookup/catalog (20260408/psobject-220)
2026-12-22T19:25:12+03:00 thin kernel: iwlwifi 0000:00:14.3: BIOS contains WGDS but no WRDS
2026-12-22T19:35:03+03:00 thin kernel: Bluetooth: hci0: SCO packet for unknown connection handle 257
2026-12-22T19:53:28+03:00 thin kernel: Bluetooth: hci0: SCO packet for unknown connection handle 257
2026-12-22T20:56:01+03:00 thin kernel: Bluetooth: hci0: SCO packet for unknown connection handle 257
2026-12-23T00:53:47+03:00 thin kernel: Bluetooth: hci0: corrupted SCO packet
--- System Errors (last 38) ---
2026-12-24T11:35:20+03:00 thin (udev-worker)[2252036]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001b, and key code 224: Invalid argument
2026-12-24T11:35:20+03:00 thin (udev-worker)[2252036]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001d, and key code 372: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90010, and key code 248: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90011, and key code 148: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90012, and key code 152: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90013, and key code 236: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90014, and key code 238: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90015, and key code 212: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90016, and key code 227: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90017, and key code 530: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90019, and key code 205: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001a, and key code 225: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001b, and key code 224: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001d, and key code 372: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90010, and key code 248: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90011, and key code 148: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90012, and key code 152: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90013, and key code 236: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90014, and key code 238: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90015, and key code 212: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90016, and key code 227: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90017, and key code 530: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90019, and key code 205: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001a, and key code 225: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001b, and key code 224: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001d, and key code 372: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90010, and key code 248: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90011, and key code 148: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90012, and key code 152: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90013, and key code 236: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90014, and key code 238: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90015, and key code 212: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90016, and key code 227: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90017, and key code 530: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90019, and key code 205: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001a, and key code 225: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001b, and key code 224: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001d, and key code 372: Invalid argument
--- User Session Errors (last 38) ---
                                                         Module .flameshot-wrapped without build-id.
                                                         Stack trace of thread 384731:
                                                         #0  0x00007d4a7aca18ac __pthread_kill_implementation (libc.so.6 + 0xa18ac)
                                                         #1  0x00007d4a7ac428be raise (libc.so.6 + 0x428be)
                                                         #2  0x00007d4a7ac2943f abort (libc.so.6 + 0x2943f)
                                                         #3  0x00007d4a7b4d34e0 _Z6qAbortv (libQt6Core.so.6 + 0xd34e0)
                                                         #4  0x00007d4a7b5354b9 _ZL10qt_message9QtMsgTypeRK18QMessageLogContextPKcP13__va_list_tag (libQt6Core.so.6 + 0x1354b9)
                                                         #5  0x00007d4a7b4d5331 _ZNK14QMessageLogger5fatalEPKcz (libQt6Core.so.6 + 0xd5331)
                                                         #6  0x00007d4a7be1483c _ZL13init_platformRK7QStringS1_S1_RiPPc (libQt6Gui.so.6 + 0x21483c)
                                                         #7  0x00007d4a7be177cc _ZN22QGuiApplicationPrivate25createPlatformIntegrationEv (libQt6Gui.so.6 + 0x2177cc)
                                                         #8  0x00007d4a7be18430 _ZN22QGuiApplicationPrivate21createEventDispatcherEv (libQt6Gui.so.6 + 0x218430)
                                                         #9  0x00007d4a7b5d83cd _ZN23QCoreApplicationPrivate4initEv (libQt6Core.so.6 + 0x1d83cd)
                                                         #10 0x00007d4a7be1c706 _ZN22QGuiApplicationPrivate4initEv (libQt6Gui.so.6 + 0x21c706)
                                                         #11 0x00007d4a7cdb3f95 _ZN19QApplicationPrivate4initEv (libQt6Widgets.so.6 + 0x1b3f95)
                                                         #12 0x00005631c5ff73c6 main (.flameshot-wrapped + 0x7f3c6)
                                                         #13 0x00007d4a7ac2b391 __libc_start_call_main (libc.so.6 + 0x2b391)
                                                         #14 0x00007d4a7ac2b4a8 __libc_start_main@@GLIBC_2.34 (libc.so.6 + 0x2b4a8)
                                                         #15 0x00005631c5ff9d75 _start (.flameshot-wrapped + 0x81d75)
                                                         
                                                         Stack trace of thread 384736:
                                                         #0  0x00007d4a7aca8472 __syscall_cancel_arch (libc.so.6 + 0xa8472)
                                                         #1  0x00007d4a7ad1c067 ppoll (libc.so.6 + 0x11c067)
                                                         #2  0x00007d4a7a8cc156 g_main_context_iterate_unlocked.isra.0 (libglib-2.0.so.0 + 0x6a156)
                                                         #3  0x00007d4a7a8cc99f g_main_context_iteration (libglib-2.0.so.0 + 0x6a99f)
                                                         #4  0x00007d4a7b96375d _ZN20QEventDispatcherGlib13processEventsE6QFlagsIN10QEventLoop17ProcessEventsFlagEE (libQt6Core.so.6 + 0x56375d)
                                                         #5  0x00007d4a7b5ded6b _ZN10QEventLoop4execE6QFlagsINS_17ProcessEventsFlagEE (libQt6Core.so.6 + 0x1ded6b)
                                                         #6  0x00007d4a7b71cce3 _ZN7QThread4execEv (libQt6Core.so.6 + 0x31cce3)
                                                         #7  0x00007d4a7cb57fd4 _ZN22QDBusConnectionManager3runEv (libQt6DBus.so.6 + 0x47fd4)
                                                         #8  0x00007d4a7b7ddd40 _ZN14QThreadPrivate5startEPv (libQt6Core.so.6 + 0x3ddd40)
                                                         #9  0x00007d4a7ac9f751 start_thread (libc.so.6 + 0x9f751)
                                                         #10 0x00007d4a7ad2ba4c __clone3 (libc.so.6 + 0x12ba4c)
                                                         ELF object binary architecture: AMD x86-64
2026-12-23T09:10:10+03:00 thin sudo[804102]: pam_unix(sudo:auth): conversation failed
2026-12-23T09:10:10+03:00 thin sudo[804102]: pam_unix(sudo:auth): auth could not identify password for [user]
2026-12-23T09:52:44+03:00 thin systemd[1304]: Failed to start Music Player Daemon.
2026-12-23T09:55:29+03:00 thin systemd[1304]: Failed to start Music Player Daemon.
2026-12-24T01:42:10+03:00 thin sudo[1948562]: pam_unix(sudo:auth): conversation failed
2026-12-24T01:42:10+03:00 thin sudo[1948562]: pam_unix(sudo:auth): auth could not identify password for [user]
```

## 8. Local AI Stack & Tool Versions
```text
Active env: LLAMA_MODEL=/home/user/.local/share/llama-models/gemma-3-4b-it-Q4_K_M.gguf
Models dir:
   2,4G /home/user/.local/share/llama-models/gemma-3-4b-it-Q4_K_M.gguf
   2,4G /home/user/.local/share/llama-models/Phi-4-mini-instruct-Q4_K_M.gguf
   2,0G /home/user/.local/share/llama-models/qwen2.5-coder-3b-instruct-q4_k_m.gguf
   4,4G /home/user/.local/share/llama-models/qwen2.5-coder-7b-instruct-q4_k_m.gguf
   2,4G /home/user/.local/share/llama-models/Qwen3-4B-Q4_K_M.gguf
   4,7G /home/user/.local/share/llama-models/Qwen3-8B-Q4_K_M.gguf
llama-server health: offline
Versions: nix (Lix, like Nix) 2.95.4 | sway version 1.12 | NVIM v0.12.7
```

```

## `docs/todo.md` (BACKLOG ONLY — NOT IMPLEMENTED)
```md
# Roadmap & Backlog (PLANNING ONLY)

> [!WARNING]
> **ТОЛЬКО БЭКЛОГ (НЕ РЕАЛИЗОВАНО).** Всё, что описано в этом файле (кроме отмеченных `[x]`), является планами на будущее. Не ссылайся на эти пункты как на существующий код или активные модули.

## 1. Качество кода и CI (`GitHub Actions`)
- [x] Добавить базовый workflow при каждом пуше в репозиторий (`.github/workflows/ci.yml`):
  - Проверка оценки и структуры флейка (`nix flake check ./nixos --no-build`).
  - Единое форматирование кода (`nixfmt-rfc-style`).
  - Статический анализ (`statix`, `deadnix`).

## 2. Масштабирование под несколько хостов
- [ ] **Модульный флейк (`flake-parts` или `snowfall-lib`):** при добавлении второго хоста (сервер или десктоп) уйти от ручного проброса `inputs` и `specialArgs` в пользу независимых модулей флейка.
- [ ] **Базовый профиль `common` / `laptop`:** вынести общие настройки (`boot`, `zram`, базовые сервисы) из `thinkpad.nix`, чтобы не дублировать их на новых машинах.

## 3. Стерильность системы (`Impermanence`)
- [ ] Перевести корневую файловую систему (`/`) в `tmpfs` (оперативную память) с полной очисткой при каждой перезагрузке.
- [ ] **Цель:** абсолютная воспроизводимость и отсутствие накопленного мусора, старых логов, кэшей и случайных правок в `/etc` и `/var`.
- [ ] Настроить модуль `impermanence` для сохранения только явно указанных директорий (`/home`, `/var/lib/libvirt`, `/var/lib/iwd`, `/etc/ssh`).

## 4. Интеграция периферии и мультидисплея в NixOS (`XREAL 1S` + KVM)
- [ ] **Профиль внешнего дисплея (`kanshi`):** настроить правила отключения `eDP-1` и масштабирования при подключении очков/монитора.
- [ ] **Геймпад `8BitDo Ultimate 2` (`nixos/hosts/fat/default.nix`):** добавить `udev`-правило `hidraw` (`2dc8:6012`, `TAG+="uaccess"`).
- [ ] **Программный KVM без видеостриминга (`lan-mouse` / `input-leap`) под XREAL 1S (`thin` -> `fat` поверх `10.100.0.0/30`):**
  - Видео (`3840x1200@120Hz`) идёт напрямую с `fat` (Radeon 780M) в очки `XREAL 1S` по USB-C DP Alt Mode (`Sunshine`/`Moonlight` не требуются); `thin` (`10.100.0.2`) транслирует только ввод (клавиатура + 240Hz `trackpoint-smooth`) на `fat` (`10.100.0.1`) с опциональным отключением `eDP-1` на `thin` (`XF86Display`).
  - Использовать нативный Wayland KVM `pkgs.lan-mouse` (или `pkgs.input-leap` через `libei`) и добавить имя его виртуальной клавиатуры в `linux-dev-names-exclude` в `nixos/hosts/fat/kanata.kbd` (детали и чек-лист — в `~/ai/projects/dual-thinkpad-xr/docs/todo.md`).

## 5. Прокачка локального AI-стека (оптимизация под 4k контекст)
- [x] **Защита от переполнения контекста:** добавить в `_ai_query` (`nixos/modules/programs/ai.nix`) автоматическую обрезку длинных входных потоков (например, `head -c 11000` + предупреждение в `stderr`).
- [ ] **Флаг `-a` / `--arch` в `ai()`:** быстрое подключение файлов из `docs/arch/` (`thinkpad`, `shell`, `desktop`) к запросу без ручного `cat`.
- [ ] **Единые роли в Neovim (`CodeCompanion`):** прокинуть шаблоны из `docs/prompts/` в библиотеку промптов редактора.
- [ ] **Максимизация локального AI под `P14s Gen 5` (64 ГБ RAM + Radeon 780M):**
  - Вынести `threads`, `contextSize` (`16384`–`32768`) и `draftModelPath` в опции `mySystem.ai` (`nixos/modules/programs/ai.nix`).
  - Перевести `llama-server` на GPU-бэкенд (`llama-cpp-vulkan` или `llama-cpp-rocm` с `HSA_OVERRIDE_GFX_VERSION=11.0.0` + расширение GTT через `amdgpu.gttsize`) для ускорения Prefill в 3–5 раз.
  - Включить аппаратные ускорители рантайма: **Speculative Decoding** (`--model-draft` на `Qwen2.5-Coder-0.5B/1.5B` для +30–60% скорости генерации), **Flash Attention (`-fa`)** и квантизацию KV-кэша (**`-ctk q8_0 -ctv q8_0`**).
  - Перейти на `Qwen2.5-Coder-14B-Instruct` / `Qwen3-30B-A3B` (MoE) как основную модель + флаг `-H` (`32B`) для тяжёлого код-ревью (`aic`).
  - Поднять `PLATFORM_PROFILE_ON_AC = "performance"` в `nixos/hosts/p14s/default.nix` для максимальных частот iGPU и контроллера памяти LPDDR5X на зарядке.
  - Протестировать локальный агентный воркфлоу (`CodeCompanion` с инструментами / `opencode` / `aider`) поверх `llama-server` (контекст `24576`, Vulkan `-ngl 99` на Radeon 780M):
    - Вынести/увеличить лимит `max_tokens: 1024` в `_ai_query` (`nixos/modules/programs/ai.nix`), чтобы не обрезать генерацию целых Nix-модулей.
    - Подключить `AGENTS.md` (см. раздел 10) с ролевой моделью (Архитектор / Диагност / Документалист) и guardrails: точечный поиск через `rg` вместо полного дампа, обязательная валидация через `nixfmt` + `nh os build` (`nrb`), запрет на правку `hardware.nix` и `git push` без подтверждения.
    - Снять жёсткий лимит `max_tokens: 1024` в `_ai_query` (`nixos/modules/programs/ai.nix`) для генерации полных модулей и патчей.
    - Подключить `AGENTS.md` (из `docs/context.md`) с жёсткими guardrails: агент использует `rg`/чтение файлов вместо полного дампа, проверяет правки только через `nh os build` (`nrb`) и не запускает `nh os switch` (`nrs`) без ручного подтверждения.

- [ ] **Проверить `gpuAccel = true` на `fat` (Radeon 780M):** при проблемах с ROCm переключить оверлей на `pkgs.llama-cpp.override { vulkanSupport = true; }` (работает без `HSA_OVERRIDE_GFX_VERSION` и динамически использует GTT-память при 512 МБ UMA в BIOS).
- [ ] **Подгрузить тяжёлые модели для `fat` (`~/.local/share/llama-models/`):** `Qwen3-30B-A3B-Q4_K_M.gguf` (~18.5 ГБ) и `Gemma-3-27B-It-Q4_K_M.gguf` (~17 ГБ).
- [ ] **Синхронизировать `max_input_tokens` в `aichat`:** поднять лимит до `16384` в `config/aichat/config.yaml` (или сделать хост-зависимый профиль) под контекст `fat`.

## 6. Декларативность пользовательских конфигов и ревизия пакетов
- [x] **Версионирование Git-хуков:** вынести `pre-commit` хук генерации `docs/system-dump.md` в `scripts/pre-commit` и настроить `core.hooksPath` для работы из коробки на новых хостах.
- [x] **Перенос конфигов `~/.config` в `.dotfiles`:** затрекать конфигурации `sway`, `waybar` и основного терминала в репозиторий (подготовка к `Impermanence` и мультихосту).
- [ ] **Аудит и чистка дублей в `packages/`:** оставить по 1–2 проверенных инструмента в каждой категории (`cli.nix`, `gui.nix`, `fonts.nix`) вместо 3–4 дублирующих терминалов, просмотрщиков и буферов обмена.

## 7. Оптимизация ресурсов и демонов (On-Demand)
- [x] **Ручной запуск `llama-server` (`nixos/modules/programs/ai.nix`):** убрать `wantedBy = [ "default.target" ]`, чтобы не держать ~2.2 ГБ RAM на старте сессии; запускать по `ai-on` или клику по `custom/sys` в Waybar.
- [x] **Отключение автозапуска `gns3-server` (`nixos/modules/programs/net-lab.nix`):** перевести `gns3-server` в ручной режим (`wantedBy = lib.mkForce [ ]`), чтобы фоновый сервер лаб стартовал только при запуске `gns3`.
- [x] **Отказ от внешнего `ps` в `waybar-widgets.go`:** заменить ежесекундный спавн `ps` в `runCPU()` и `runMem()` на прямое чтение `/proc/[pid]/stat` и `/proc/[pid]/statm`.

## 8. Рефакторинг пользовательских конфигов (`config/`) и синхронизация
- [ ] **Общий центральный HUD (`waybar-widgets hud`):** собрать все карточки (`CPU`, `MEM`, `DISK`, `BAT`, `NET`, `AUDIO`, `SYS`) в сетку 2×3 в плавающем окне `foot` по центру экрана (`Mod+i`).
- [ ] **Унификация тем и курсоров GTK (`config/gtk-{3.0,4.0}/settings.ini`):** исправить `gtk-application-prefer-dark-theme=1` и привести `gtk-cursor-theme-name` к `Bibata-Modern-Classic` (как в `wayland.nix`, `sway` и `niri`).
- [ ] **Чистка `config/mpv/`:** проверить дублирование `config/mpv/scripts/osd_clock.lua` (содержит код `torque-progressbar`, хотя `main.conf` уже есть в `script-opts/`).
- [ ] **Унификация сигналов и просмотрщиков в `config/sway/config` и `config/waybar/config`:**
  - Заменить `feh` в `Mod+c` на `swayimg` (единый просмотрщик с `yazi.toml`).
  - Привести сигналы обновления Waybar к единому `pkill -RTMIN+10 -x .waybar-wrapped`.
  - Добавить лимит громкости `-l 1.5` на скролл `custom/audio` в `config/waybar/config`.
- [ ] **Сверить `docs/tools.md` с актуальными биндами:** актуализировать описание хоткеев `sway`, `niri`, `imv` и `yazi`.
- [ ] **Синхронизация окружения D-Bus в `config/niri/config.kdl`:** добавить `spawn-at-startup "dbus-update-activation-environment" "--systemd" "DISPLAY" "WAYLAND_DISPLAY" "XDG_CURRENT_DESKTOP=niri" "QT_QPA_PLATFORM=wayland"` для корректной работы `xdg-desktop-portal` на едином `dbus-broker` при переключении со Sway.

## 10. Усиление AI-контекста и документации репозитория
- [x] **Единый стандарт `AGENTS.md` и `.aipack`:** создан корневой `AGENTS.md` (+ симлинк `CLAUDE.md -> AGENTS.md`) и профиль `.aipack` для быстрой сборки контекста через `~/ai/pack.sh`.
- [x] **Расширить правила в `AGENTS.md`:** добавлены карта двух хостов (`thin`/`fat`), Anti-Hallucination опции Nixpkgs, `assert`-гарды, Flake Git-Index и карта быстрого релоада.
- [x] **Паспорт железа `docs/hardware-map.md`:** зафиксированы пути устройств, сенсоров, Thunderbolt P2P и LLM для `thin` и `fat`.
- [x] **Промпт `docs/prompts/refactor-nix.md`:** создан шаблон проверки отсутствия дублей, No Home Manager и `assert`-гардов.

## 11. Архитектурные практики NixOS (No Home Manager)
- [ ] **Единый пульт управления `nixos/settings.nix` (Nix as a variable injector):**
  - Вынести числовые параметры и пороги (таймауты `swayidle`/`swaylock`, пороги зарядки TLP, параметры `llama-server` для `thin` и `fat`) в `nixos/settings.nix` и прокинуть через `specialArgs`.
  - Генерировать `/etc/sway/vars.conf` (и переменные для Waybar) и подключать через `include /etc/sway/vars.conf` в `config/sway/config`.
- [ ] **Фабрика хостов `mkHost` в `flake.nix`:** заменить дублирующиеся блоки `nixosConfigurations.thin` / `fat` единым хелпером `mkHost`.
- [ ] **Единый источник тем и пресетов из `settings.nix`:**
  - Хранить словарь готовых палитр (`Tokyo Night`, `Oxocarbon`, `Gruvbox`) в `nixos/settings.nix` и генерировать набор `/etc/theme/<preset>/colors.{css,conf,rasi,yml}`.
  - Переключать активную тему на лету без пересборки (`nrs`) через переключение симлинка активного пресета и мгновенный релоад `sway`, `waybar` и `swaync`.
  - Встроить переключатель активной темы в TUI-пульт `sys-panel` (`Mod+i`) как отдельный селектор наряду с профилями питания.
- [ ] **Декларативный TUI-пульт управления (`sys-panel` на Go + Bubble Tea по `Mod+i`):**
  - **Zero-overhead архитектура:** интерактивный TUI в плавающем окне `foot` (0% CPU и 0 МБ RAM в простое) с Vim-навигацией (`hjkl`, стрелки, `Space`, `q`/`Esc`).
  - **Виджеты управления:** чекбоксы (`Turbo Boost`, `Max Fan`, `llama-server`, `gns3`/`libvirtd`, матрица `eDP-1`), радио-переключатели (`Platform Profile`, пороги АКБ `72–82%` ↔ `95–100%`) и слайдеры (`Brightness`, `Volume`, `CPU Max Perf %`).
  - **Пресеты и телеметрия:** быстрые сценарии в 1 нажатие (`[1] Silent`, `[2] Work`, `[3] Build`), кнопка `R` для сброса в дефолт TLP и живая строка в шапке с текущими ваттами (RAPL/BAT), температурой CPU, частотой и RPM кулера.
  - **Единый источник правды (`nixos/settings.nix`):** генерация `/etc/sys-panel.json` с учётом различий железа (`thin` Intel vs `fat` AMD), палитры Tokyo Night, автогенерация `security.sudo.extraRules` (`NOPASSWD`) и отправка сигналов `RTMIN` в Waybar после изменений.
- [ ] **Продвинутые практики NixOS (на рассмотрение):**
  - **Типизированная генерация конфигов (`pkgs.formats`):** использовать `(pkgs.formats.json { }).generate` / `toml` / `ini` вместо многострочных шаблонов `'' ... ''` для гарантии синтаксической валидности конфигов.
  - **Системные профили на лету (`specialisation`):** вынести тяжёлые режимы работы (например, `travel` без виртуализации/лаб и с жёстким лимитом питания) в `specialisation` с мгновенным переключением через `switch-to-configuration test` без пересборки.
  - **Изолированные микро-утилиты (`pkgs.writers`):** перевести кастомные скрипты на `writePython3Bin` / `writeDashBin` с автоматической проверкой синтаксиса при сборке и изолированными зависимостями.
  - **Cgroups-песочницы для прожорливого софта (`systemd-run --user --scope`):** запускать тяжёлые сборки, браузеры или LLM с жёсткими лимитами `MemoryMax` и `CPUWeight` для защиты Wayland-сессии от фризов.
  - **Авто-отчёт об изменениях после `nrs` (`nvd`):** выводить компактный дифф обновлённых пакетов в уведомление `notify-send` или в тело коммита после `flake update`.
- [ ] **На вырост (`agenix` / `sops-nix`):** шифрование секретов (VPN-конфиги, токены) прямо в репозитории с расшифровкой ключом хоста.

## 12. Тюнинг раскладки Kanata (`nixos/modules/programs/kanata/kanata.kbd`)
- [ ] **Проверить устройство ввода на `fat` (P14s Gen 5 AMD):** убедиться, что `/dev/input/by-path/platform-i8042-serio-0-event-kbd` совпадает с встроенной клавиатурой (при необходимости вынести путь `linux-dev` в опцию хоста `thin` / `fat`).
- [ ] **Добавить `caps-word`:** аккорд `(lsft rsft)` -> `(caps-word 2000)` для быстрого набора констант в `UPPER_SNAKE_CASE` без зажатия Shift.
- [ ] **Защита `Space -> Super` от ложных срабатываний при быстрой печати:** добавить `require-prior-idle` (например, `150` мс) или `tap-hold-release-keys` в `@mod` (`kanata.kbd`), чтобы исключить случайные срабатывания `lmet` при быстром наборе текста.
- [ ] **Скролл в навигационном слое `extra`:** добавить `mwheel-up` / `mwheel-down` для прокрутки без переноса руки на TrackPoint, а также проверить бинд физической клавиши `prtsc` между `ralt` и `rctl` на ThinkPad.

## 13. Оптимизация AI-контекста и точности генерации (на рассмотрение)
- [x] **Авто-экстракт хоткеев в `sync-docs.py`:** парсинг `bindsym` / `binds` из `config/sway/config` и `config/niri/config.kdl` в `AGENTS.md`.
- [x] **Скрипт точечного контекста (`ctx-slice`):** Zsh-функция в `ai.nix` для сборки в буфер обмена `AGENTS.md` + выбранных файлов.
- [x] **Замкнутый цикл исправления ошибок (`aif` в `ai.nix`):** захват `stderr` неудачного `nh os build` + `git diff` и отправка в `ain`.
- [x] **Фильтрация шума в `scripts/build-dump.sh`:** явно маркировать `docs/todo.md` как «только бэклог», чтобы LLM не путала планы с реализованным кодом.
- [ ] **Валидатор опций `nixpkgs` (Anti-Hallucination):** проверка актуальности ключевых опций NixOS (`hardware.graphics`, `services.displayManager.ly`, `services.libinput`) против текущего `flake.lock`.
- [x] **Жёсткие `assert`-гарды в `docs/prompts/nix.md`:** добавлено правило обязательной проверки якорей через `assert` и запрет лишнего рефакторинга.

## 14. Переход на тематические ветки от `main`
- [ ] **Отвязать конфиг и доки от ветки `refactor` после слияния в `main`:** обновить ссылки на дампы в `docs/handoff.md` и `docs/handoff-config.md` (`refs/heads/main`) и заменить жёсткий `refactor` в лидер-меню (`nixos/modules/programs/shell/leader.nix`, клавиша `m`) на fast-forward мердж текущей ветки в `main`.

## 12. Железо и обслуживание (Hardware & Migration)

- [ ] **Автопрофили экранов через `kanshi` (для XR/AR-очков и внешних мониторов):**
  - Подключить `kanshi` (`exec_always kanshi` в Sway или `systemd.user.services.kanshi`) и описать профили `docked` / `glasses` / `mobile` в `config/kanshi/config` (разрешение, частота, масштаб, отключение `eDP-1` при подключении очков по USB-C DisplayPort Alt Mode).
- [ ] **Баланс энергоэффективности и производительности на `fat` (Ryzen 7 PRO 8840HS + Radeon 780M):** развести профили TLP/EPP и `PLATFORM_PROFILE` между `AC` (`performance` / игровой/сборочный режим) и `BAT` (`low-power` / `power` без буста), протестировать `scx_lavd --autopower` и кривые кулера `thinkfan` под длительной 3D-нагрузкой.
- [ ] **Планировщик ядра `scx_lavd`, тюнинг памяти и SteamOS-оптимизации для AMD APU (`thin` и `fat`):**
  - Включить `services.scx = { enable = true; scheduler = "scx_lavd"; };` (`linuxPackages_latest` >= 6.12) для защиты UI/звука от микрофризов при сборках `nrs` и работе `llama-server`, улучшения 1% low FPS в играх и режима `autopower` на `thin`.
  - Прописать фиксированные лимиты записи в `boot.kernel.sysctl` (`vm.dirty_bytes = 268435456`, `vm.dirty_background_bytes = 67108864`, `vm.vfs_cache_pressure = 50`) для плавного I/O.
  - Настроить раздельные лимиты `nix.settings.max-jobs` / `cores` для `fat` (все ядра) и `thin` (ограничение по RAM/TDP).
  - *Оптимизации для `fat` (Ryzen 7 PRO 8840HS + Radeon 780M):* протестировать параметр ядра `amd_pstate.epp_boost=1` (устраняет просадки частот при коротких паузах потоков), проверить наличие `/dev/ntsync` в `linuxPackages_latest` (снижение оверхеда синхронизации в Proton) и обкатать связку `gamescopeSession` + `RADV` (Mesa) + `scx_lavd`.
- [ ] **Компактные TUI и сетевые утилиты в `cli.nix` (из Garuda Sway и Kali/BlackArch):**
  - *Системные TUI для выпадающего терминала:* `dust` (анализ диска), `bluetui` (TUI для Bluetooth) и `impala` (TUI для `iwd`, если переходить с NetworkManager на iwd).
  - *Сетевая диагностика и сниффинг (под `learn-net.md`):* `bandwhich` (трафик по процессам в реальном времени), `termshark` / `tshark` (консольный Wireshark), `doggo` (цветной DNS-клиент), `gping` (графический ping) и `mitmproxy` (инспекция HTTP/HTTPS-трафика).

## 16. Домашний микро-сервер `oldie` (ThinkPad X250) и усилитель роутера Cudy (в планах)
- [ ] **Профиль хоста `nixos/hosts/oldie/default.nix`:** развернуть ThinkPad X250 (16 ГБ RAM, 256 ГБ SSD) как headless-сервер (`192.168.1.10`, гигабит по витой паре к Cudy) на базе общих модулей `~/.dotfiles` без GUI.
- [ ] **Усиление роутера Cudy WR3000S (Sidecar DNS + Crypto Offload):**
  - Поднять `AdGuard Home` / `Blocky` с полными списками фильтрации (включая телеметрию Smart TV) + фоллбэк на локальный DoH роутера Cudy на случай сна `oldie`.
  - Вынести тяжёлое шифрование туннелей (`AmneziaWG` / `sing-box` / `VLESS` с аппаратным AES-NI) на `oldie` через Policy-Based Routing с Cudy.
  - Настроить `Caddy` reverse-proxy с локальными доменами (`git.home`, `dns.home`, `tv.home`, `cache.home`).
  - Поднять приватный CLI-pastebin (`wastebin` или микро-сервис на Go с автоудалением TTL 24h и токеном на запись) за `Caddy` + обратным туннелем VPS — замена нестабильным `paste.rs` / `0x0.st` для передачи контекста в `pack.sh`.
- [ ] **Локальный Git-remote, Nix Binary Cache и S3:**
  - Системный пользователь `git` (`/var/lib/git`) для приватных репозиториев `~/ai` и автоматический ночной бэкап Cudy (`sync-router.sh`).
  - Кэш сборок `services.harmonia` для мгновенной раздачи пакетов на `thin` и `fat` по 1 Гбит/с LAN.
  - Лёгкий S3-совместимый сторадж (`Garage` / `MinIO`) и `Syncthing` для кросс-девайс синхронизации без облаков.
- [ ] **Хранение данных без хрупкого USB-RAID:** внутренний M.2 SSD под ОС/кэши/Git + внешний USB 3.0 SSD как изолированный том для репликации (`restic` / `borg` по расписанию вместо `mdadm` по USB).
- [ ] **Медиа и торренты для гостиной:** `Jellyfin` (с Intel Broadwell VA-API), `qBittorrent-nox` (перенести проброс порта `17776` на Cudy с `.176` на `.10`) и `Samba` (`/srv/media`).
- [ ] **Энергосбережение, ИБП-режим и умный сон (`WoL` + `rtcwake`):**
  - Пороги заряда АКБ `45–55%` в `TLP` (режим встроенного ИБП 24/7 без вздутия батареи) + работа с закрытой крышкой (`HandleLidSwitch=ignore`).
  - `Wake-on-LAN` (`enp0s25`) + алиас `wake-x250` на Cudy + прозрачный SSH-враппер пробуждения с `thin`/`fat`.
  - Автосон (`suspend`) при простое (нет активных SSH, закачек и стримов) и при отключении LAN-кабеля (`carrier == 0` > 60с) + ночной `rtcwake` (04:30) для бэкапов и обслуживания.
- [ ] **Двухконтурный лёгкий мониторинг угроз и здоровья (~45 МБ RAM, без тяжёлого Prometheus/Grafana):**
  - *Событийная безопасность (0 МБ в простое):* `pam_exec` пуш в Telegram при каждом SSH-входе (user, IP, ключ) + шаблон `systemd OnFailure=notify-tg@%n.service` для критичных юнитов + `CrowdSec` (`nftables` bouncer, общий бан-лист с Cudy).
  - *Здоровье и доступность:* `Uptime Kuma` (проверка `Cudy`, `wan`/`wan2`, `AdGuard`, `Jellyfin`, `qBittorrent`, `VPS`, SSL) + `Beszel` (~15 МБ Go-агент: температура CPU, `SMART` SSD, сеть `enp0s25`) + приём удалённого `syslog` с Cudy WR3000S.
- [ ] **Анализ угроз и эшелонированная защита (`Defense-in-Depth` для `oldie` + Cudy):**
  - *Изоляция сервисов (`systemd` Hardening):* запуск `qBittorrent`, `AdGuard`, `Caddy` с `ProtectSystem=strict`, `ProtectHome=yes`, `NoNewPrivileges=yes`, `PrivateDevices=yes`.
  - *Сегментация сети и ACL:* запрет доступа к `oldie` из гостевой сети (`192.168.10.0/24`), отдельный ACL для `XiaomiTVBox` (`192.168.1.192` — только `8096`/`445`, без `SSH`), вынос обратного туннеля VPS в отдельную зону файрвола на Cudy (без доступа к `192.168.1.1`).
  - *Hardening доступа:* `PasswordAuthentication = false`, `PermitRootLogin = "no"`, `git-shell` для пользователя `git`, `sshguard` + `CrowdSec` (обмен репутацией IP с Cudy).
  - *Обнаружение вторжений и алерты в Telegram:* `auditd` на критичные конфиги/ключи + `pam_exec` уведомление в ТГ при каждом SSH-логине + исходящий `nftables` egress-контроль (анти-флуд и блок `25/tcp`).
- [ ] **Дополнительные сценарии для `oldie` (на рассмотрение):**
  - *Аварийный шлюз при блэкаутах и обрыве обоих WAN:* использование двойной АКБ (Power Bridge) как ИБП на 4–8 часов + авто-подхват USB-тетеринга со смартфона с раздачей резервного `wan3` обратно в Cudy.
  - *Локальный staging-стенд `nix-dock` и `biz-poc`:* тестовый контур `modules/paas.nix` + `Caddy` для обкатки клиентских сайтов (`N-01`, `N-44`) до деплоя на боевые VPS.
  - *Ночной фоновый AI-воркер (`Batch LLM`):* запуск `Qwen2.5-7B-Q4_K_M` на CPU по будильнику `rtcwake` (04:30) для ночной суммаризации дайджестов (`intel-media-analysis`) и индексации документов.
  - *Офлайн-зеркало документации (`DevDocs`):* локальный справочник по Nix, Go, Python и Linux на случай полной потери внешнего канала.
  - *Экстремальный энерготюнинг Broadwell (< 3 Вт в простое):* `services.undervolt` для i5/i7-5xxxU, отключение неиспользуемых контроллеров (звук/камера/кардридер/Wi-Fi) в ядре.

## 17. Переименование репозитория `~/.dotfiles` -> `~/nixos-config` (на свежую голову)
- [ ] **Плавная миграция пути (`~/.dotfiles` -> `~/nixos-config`):**
  - Переместить `/home/user/.dotfiles` -> `/home/user/nixos-config` и временно оставить страховочный симлинк `ln -s /home/user/nixos-config /home/user/.dotfiles` на время пересборки `thin` и `fat`.
  - Обновить жестко заданные пути `~/.dotfiles` / `$HOME/.dotfiles` в `nixos/modules/programs/shell/zsh.nix` (`NH_FLAKE`), `nixos/modules/programs/ai.nix` (`ctx-slice`, `aif`), `nixos/modules/programs/shell/leader.nix`, `nixos/modules/core/users.nix` (`linkDotfiles`) и `cheats/*.cheat`.
  - Пересоздать симлинки `~/.config/*` (через `nrs`) и обновить `git remote set-url origin` на GitHub, после чего удалить страховочный симлинк `~/.dotfiles`.
  - На GitHub использовать встроенное переименование репозитория (`Settings -> General -> Repository name -> nixos-config`) без сброса Git-истории (сохраняет авто-редирект и лог архитектурных решений), предварительно влив ветку `refactor` в `main`.

```

## `docs/tools.md`
```md
# Tools, Keybindings & Workflow Cheatsheet

## 1. Shell & Terminal (`Zsh` + `Kitty` / `Foot`)
- **Поиск и дополнение:**
  - **`Ctrl+R`** — поиск по общей истории `Atuin` (включая `root`) через `fzf` с подсветкой команд; повторный `Ctrl+R` меняет сортировку.
  - **`Ctrl+T` / `Alt+C`** — поиск файлов и директорий через `fd` с предпросмотром (`bat` / `eza`).
  - **`Tab`** — меню автодополнения `fzf-tab` с превью содержимого файлов и папок.
  - **`Ctrl+G`** — интерактивный поиск по шпаргалкам `navi` (`cheats/*.cheat`).
- **Leader-меню (`Ctrl+Space` — работает и в русской раскладке):**
  - **Jobs:** `z` (`fg` последней задачи), `j` (выбор фоновой задачи -> `fg`), `k` (выбор задачи -> `kill`).
  - **Git:** `s` (`gs`), `d` (`gd`), `l` (`gl`), `b` (выбор ветки -> `checkout`), `m` (мердж `refactor` -> `main` с пушем).
  - **Sys:** `n` (`nrs`), `c` (`cd ~/.dotfiles`), `i` (`ip -c -br a`), `p` (`ss -tulpn`).
- **Локальный AI (`llama-server`):**
  - **`Ctrl+A`** — заменяет описание задачи в строке ввода на готовую команду Zsh.
  - **`ain` / `aig` / `aic` / `ais` / `aip`** — NixOS-архитектор, коммит по `gd`, код-ревью, суммаризация, выбор роли через `fzf`.
  - **`ai-on` / `ai-off`** — запуск или остановка `llama-server` (освобождает ~2.2 ГБ RAM).
- **Алиасы и команды:**
  - **`y`** — запуск `yazi` с автопереходом Zsh в выбранную папку при выходе по `q` (`Q` — без смены папки).
  - **`ls` / `ll` / `lt`** — `eza` с иконками, группировкой папок и статусом Git; **`cat`** -> `bat --paging=never`.
  - **`lg`** -> `lazygit`; **`gs` / `gd` / `gp` / `gl`** -> `git status -sb` / `diff` / `push` / `log`.
  - **`nrs` / `nrb`** — `nh os switch` / `nh os build` для хоста `thinkpad`.
  - **`watts`** — живой мониторинг энергопотребления CPU/пакета (RAPL).
  - **`sys-snap [N]`** — снять живой срез состояния железа, экранов, сети и ошибок в `docs/runtime-dump.md` (`N` — глубина логов `journalctl`, по умолчанию `15`).

## 2. File Manager (`Yazi` — `Mod+y` или `y`)
- **`g d` / `g w` / `g n` / `g c` / `g t`** — быстрые прыжки в `~/.dotfiles`, `~/wrk`, `nixos/`, `config/`, `/tmp`.
- **`g l`** — открыть `lazygit` в текущей директории.
- **`S`** — провалиться в интерактивный `zsh` в текущей директории (выход по `Ctrl+D` вернёт в Yazi).
- **`Y`** — скопировать содержимое выделенного файла в буфер обмена Wayland (`wl-copy`).
- **`.`** — переключить отображение скрытых файлов.

## 3. Window Manager (`Sway` — `Mod = Super`)
- **`Mod+Return` / `Mod+Shift+Return`** — `kitty` (основной) / `foot` (резервный).
- **`Mod+~` (`Mod+grave`)** — выпадающий терминал-скретчпад по центру экрана.
- **`Mod+d`** — лаунчер `rofi -show run`.
- **`Mod+Shift+d`** — плавающий менеджер буфера обмена `clipse`.
- **`Mod+c`** — быстрый предпросмотр картинки (`feh`) или текста (`bat`) из буфера обмена.
- **`Mod+y` / `Mod+t`** — `yazi` / полноэкранный `sudo btop`.
- **`Mod+n` / `Mod+z`** — панель уведомлений `swaync` / скрыть-показать `waybar`.
- **`Mod+o` -> `n` / `i`** — открыть YouTube как отдельное окно Chrome (обычный профиль / инкогнито).
- **`Print`** — скриншот области через `flameshot`.
- **`Mod+Shift+f` / `Mod+x`** — переключить плавающий режим (по центру 1000x600) / закрепить окно на всех столах (`sticky`).
- **`Mod+p`** — режим `passthrough` (отключает хоткеи Sway для ВМ; выход по `Mod+Esc`).

## 4. Media & Viewers (`mpv`, `swayimg`, `zathura`)
- **`mpv`:** `h/l` (±10с), `j/k` (-4/+1с), `[/]` (скорость ±0.05), `{/}` (0.5x / 2.0x), `x/X` (поворот видео), `|` (отзеркалить), `'` (A-B петля), `L` (зациклить файл), `Alt+hjkl` (сдвиг кадра), `Alt+=/-` (зум), `F` (OSD).

```

## `flake.nix`
```nix
{
  description = "NixOS Flake Configuration";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    vortix = {
      url = "github:Harry-kp/vortix";
      inputs.nixpkgs.follows = "nixpkgs";
    };
    nixvim = {
      url = "github:nix-community/nixvim";
      inputs.nixpkgs.follows = "nixpkgs";
    };
    stream-tube = {
      url = "github:Avaneesh-Inamdar/Stream-Tube-Desktop";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs = { self, nixpkgs, nixvim, ... }@inputs: {
    nixosConfigurations =
      let
        mkHost = name: nixpkgs.lib.nixosSystem {
          system = "x86_64-linux";
          specialArgs = { inherit inputs; };
          modules = [
            ./nixos/hosts/${name}
            nixvim.nixosModules.nixvim
          ];
        };
      in {
        thin = mkHost "thin";
        fat = mkHost "fat";
      };
  };
}

```

## `.github/workflows/ci.yml`
```yml
name: NixOS Flake CI

on:
  push:
    branches: [ main, master, refactor ]
  pull_request:

jobs:
  lint-and-check:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Install Nix
        uses: DeterminateSystems/nix-installer-action@main

      - name: Setup Nix Cache
        uses: DeterminateSystems/magic-nix-cache-action@main

      - name: Check formatting (nixfmt)
        run: nix run nixpkgs#nixfmt -- --check ./nixos

      - name: Static analysis (statix & deadnix)
        run: |
          nix run nixpkgs#statix -- check ./nixos
          nix run nixpkgs#deadnix -- --fail ./nixos

      - name: Evaluate NixOS configurations (flake check)
        run: nix flake check --no-build

```

## `.gitignore`
```gitignore
raw.links
/result

config/aichat/messages.md
__pycache__/
.aipack
CONTEXT_BUNDLE.md

```

## `nixos/hosts/common-laptop.nix`
```nix
{ pkgs, lib, ... }:

{
  boot = {
    loader = {
      systemd-boot.enable = true;
      systemd-boot.consoleMode = "max";
      efi.canTouchEfiVariables = true;
      timeout = 0;
    };
    initrd = {
      checkJournalingFS = false;
      compressor = "zstd";
    };
    kernelModules = [
      "thinkpad_acpi"
      "snd-seq"
      "snd-seq-midi"
      "thunderbolt-net"
    ];
    supportedFilesystems = [ "ntfs" "exfat" ];
    kernelPackages = pkgs.linuxPackages_latest;
    kernel.sysctl = {
      "vm.swappiness" = 150;
      "vm.page-cluster" = 0;
      "vm.vfs_cache_pressure" = 50;
    };
  };

  zramSwap = {
    enable = true;
    algorithm = "zstd";
    memoryPercent = 50;
    priority = 100;
  };

  services.fstrim.enable = true;
  systemd.oomd.enable = false;
  services.earlyoom = {
    enable = true;
    enableNotifications = true;
    freeMemThreshold = 3;
    freeSwapThreshold = 20;
    extraArgs = [
      "-r" "1"
      "--prefer" "^(.*/)?(nix-daemon|cc1plus|clang|rustc|cargo|java|node)$"
      "--avoid" "^(.*/)?(sway|dbus|systemd|Xwayland|pipewire|wireplumber|foot|alacritty|kitty)$"
    ];
  };
  services.systembus-notify.enable = true;
  services.hardware.bolt.enable = true;
  networking.firewall.trustedInterfaces = [ "thunderbolt0" ];

  hardware.bluetooth.enable = true;
  services.blueman.enable = true;
  services.power-profiles-daemon.enable = false;
  services.thermald.enable = false;
  services.fwupd.enable = true;
  systemd.timers.fwupd-refresh.enable = false;

  systemd.services.disable-power-led = {
    description = "Disable ThinkPad power button LED";
    wantedBy = [ "multi-user.target" ];
    after = [ "systemd-modules-load.service" ];
    serviceConfig = {
      Type = "oneshot";
      ExecStart = "${pkgs.bash}/bin/bash -c 'echo \"0 off\" > /proc/acpi/ibm/led || true'";
    };
  };

  services.tlp = {
    enable = true;
    settings = {
      USB_AUTOSUSPEND = lib.mkDefault 1;
      START_CHARGE_THRESH_BAT0 = lib.mkDefault 72;
      STOP_CHARGE_THRESH_BAT0 = lib.mkDefault 82;
      PCIE_ASPM_ON_AC = lib.mkDefault "performance";
      PCIE_ASPM_ON_BAT = lib.mkDefault "powersupersave";
      SOUND_POWER_SAVE_ON_AC = lib.mkDefault 0;
      SOUND_POWER_SAVE_ON_BAT = lib.mkDefault 1;
      SOUND_POWER_SAVE_CONTROLLER = lib.mkDefault "Y";
      SATA_LINK_PWR_ON_AC = lib.mkDefault "med_power_with_dipm";
      SATA_LINK_PWR_ON_BAT = lib.mkDefault "min_power";

      CPU_BOOST_ON_AC = lib.mkDefault 1;
      CPU_BOOST_ON_BAT = lib.mkDefault 0;
      CPU_SCALING_GOVERNOR_ON_AC = lib.mkDefault "powersave";
      CPU_SCALING_GOVERNOR_ON_BAT = lib.mkDefault "powersave";
      CPU_ENERGY_PERF_POLICY_ON_AC = lib.mkDefault "balance_performance";
      CPU_ENERGY_PERF_POLICY_ON_BAT = lib.mkDefault "power";
    };
  };

  services.thinkfan = {
    enable = true;
    sensors = [{
      type = "tpacpi";
      query = "/proc/acpi/ibm/thermal";
    }];
  };

  services.libinput = {
    enable = true;
    mouse = {
      accelProfile = "flat";
      accelSpeed = "1";
    };
    touchpad.additionalOptions = ''
      Option "Ignore" "on"
    '';
  };

  services.udev.extraRules = ''
    SUBSYSTEM=="leds", KERNEL=="platform::*mute", RUN+="${pkgs.coreutils}/bin/chgrp users /sys/class/leds/%k/brightness", RUN+="${pkgs.coreutils}/bin/chmod 0664 /sys/class/leds/%k/brightness"
    ACTION=="add|change", KERNEL=="serio*", ATTR{sensitivity}="250"
    ACTION=="add|change", KERNEL=="serio*", ATTR{speed}="250"
  '';

  systemd.tmpfiles.rules = [
    "z /proc/acpi/ibm/led 0664 root users -"
    "z /sys/class/leds/platform::micmute/brightness 0664 root users -"
    "z /sys/class/leds/platform::mute/brightness 0664 root users -"
  ];

  systemd.services.thinkpad-led-resume = {
    description = "Restore ThinkPad LED permissions and resync layout after sleep";
    after = [ "post-resume.target" "systemd-suspend.service" "systemd-hibernate.service" "systemd-suspend-then-hibernate.service" ];
    wantedBy = [ "post-resume.target" "systemd-suspend.service" "systemd-hibernate.service" "systemd-suspend-then-hibernate.service" ];
    serviceConfig = {
      Type = "oneshot";
      ExecStart = pkgs.writeShellScript "thinkpad-led-resume" ''
        for _ in 1 2 3 4 5; do
          chgrp users /proc/acpi/ibm/led /sys/class/leds/platform::micmute/brightness /sys/class/leds/platform::mute/brightness 2>/dev/null || true
          chmod 0664 /proc/acpi/ibm/led /sys/class/leds/platform::micmute/brightness /sys/class/leds/platform::mute/brightness 2>/dev/null || true
          ${pkgs.procps}/bin/pkill -USR1 -f thinkpad-daemon || true
          sleep 0.5
        done
      '';
    };
  };

  systemd.user.services.thinkpad-daemon = {
    description = "Sync ThinkPad power LED with Russian layout and periodic low battery pulse";
    wantedBy = [ "default.target" ];
    serviceConfig = {
      Restart = "always";
      RestartSec = 2;
      ExecStart = "${pkgs.runCommand "thinkpad-daemon" { nativeBuildInputs = [ pkgs.go ]; } ''
        mkdir -p $out/bin
        CGO_ENABLED=0 GOCACHE=/tmp go build -o $out/bin/thinkpad-daemon ${./scripts/thinkpad-daemon.go}
      ''}/bin/thinkpad-daemon";
    };
  };

  environment.systemPackages = [
    (let
      step = pkgs.writeShellScript "watts-step" (builtins.readFile ./scripts/watts-step.sh);
    in pkgs.writeShellScriptBin "watts" ''
      rm -f "/tmp/psys_last_$USER"
      exec ${pkgs.viddy}/bin/viddy -n 1 ${step}
    '')
  ];

  systemd.sleep.settings.Sleep.HibernateDelaySec = "30m";

  swapDevices = [
    {
      device = "/var/lib/swapfile";
      size = 16 * 1024;
    }
  ];

  mySystem = {
    virtualization.enable = true;
    netLab.enable = true;
    ai.enable = true;
  };

  services.logind.settings.Login = {
    HandleLidSwitch = "ignore";
    HandleLidSwitchDocked = "ignore";
  };
}

```

## `nixos/hosts/fat/default.nix`
```nix
{
  config,
  pkgs,
  lib,
  ...
}:

{
  imports = [
    ./hardware.nix
    ../common-laptop.nix
    ../../modules
  ];

  networking.hostName = "fat";

  boot.kernelParams = [
    "video=HDMI-A-1:1920x1080@60e"
    "amd_pstate=active"
    "amdgpu.sg_display=0"
    "thinkpad_acpi.fan_control=1"
    "transparent_hugepage=madvise"
    "mem_sleep_default=s2idle"
  ];

  boot.kernel.sysctl."vm.max_map_count" = 2147483642;

  nix.settings = {
    cores = 0;
    max-jobs = "auto";
  };

  services.scx-loader.enable = true;
  environment.etc."scx_loader.toml".text = lib.mkForce ''default_sched = "scx_lavd"'';

  hardware.graphics = {
    enable = true;
    enable32Bit = true;
    extraPackages = with pkgs; [
      rocmPackages.clr.icd
      libvdpau-va-gl
      libva-utils
      vulkan-loader
      vulkan-validation-layers
    ];
  };

  services.upower.enable = true;

  services.tlp.settings = {
    CPU_BOOST_ON_AC = 1;
    CPU_BOOST_ON_BAT = 0;
    CPU_SCALING_GOVERNOR_ON_AC = "powersave";
    CPU_SCALING_GOVERNOR_ON_BAT = "powersave";
    CPU_ENERGY_PERF_POLICY_ON_AC = "balance_performance";
    CPU_ENERGY_PERF_POLICY_ON_BAT = "performance";
  };

  services.thinkfan.levels = [
    [
      0
      0
      50
    ]
    [
      1
      45
      60
    ]
    [
      2
      56
      68
    ]
    [
      4
      64
      74
    ]
    [
      6
      70
      79
    ]
    [
      7
      76
      32767
    ]
  ];

  mySystem.ai = {
    modelPath = "${
      config.users.users.${config.mySystem.user}.home
    }/.local/share/llama-models/qwen2.5-coder-14b-instruct-q4_k_m.gguf";
    threads = 8;
    contextSize = 16384;
    gpuAccel = true;
  };

  programs.steam = {
    extraPackages = [
      pkgs.gamemode
      pkgs.ryzenadj
      pkgs.pkgsi686Linux.gamemode
      pkgs.rpcs3
      pkgs.ryubing
    ];
    enable = true;
    gamescopeSession.enable = true;
    remotePlay.openFirewall = true;
    localNetworkGameTransfers.openFirewall = true;
    fontPackages = with pkgs; [
      noto-fonts
      noto-fonts-cjk-sans
      liberation_ttf
    ];
  };
  services.udev.extraRules = ''
    # 8BitDo Ultimate 2 Wireless (2.4G / USB hidraw access for Steam Input, gyro, paddles)
    KERNEL=="hidraw*", ATTRS{idVendor}=="2dc8", ATTRS{idProduct}=="6013", MODE="0660", TAG+="uaccess"
    SUBSYSTEM=="usb", ATTRS{idVendor}=="2dc8", ATTRS{idProduct}=="6013", MODE="0660", TAG+="uaccess"
    SUBSYSTEM=="power_supply", RUN+="${pkgs.writeShellScript "udev-power-gaming" ''
      pgrep -x "dota2|rpcs3" >/dev/null && echo performance > /sys/firmware/acpi/platform_profile || true
    ''}" 
  '';

  systemd.user.services.gamemoded.serviceConfig.NoNewPrivileges = lib.mkForce false;

  security.polkit.extraConfig = ''
    polkit.addRule(function(action, subject) {
      if ((action.id.indexOf("com.feralinteractive.GameMode.") === 0 ||
           action.id === "org.freedesktop.policykit.exec") &&
          subject.isInGroup("users")) {
        return polkit.Result.YES;
      }
    });
  '';

  programs.gamemode = {
    enable = true;
    settings = {
      general = {
        renice = 10;
        ioprio = 0;
      };
      cpu = {
        park_cores = "no";
        pin_cores = "yes";
      };
      custom = {
        start = "${pkgs.writeShellScript "gamemode-start" ''
          /run/wrappers/bin/pkexec ${pkgs.writeShellScript "gamemode-start-root" ''
            echo performance > /sys/firmware/acpi/platform_profile
            for f in /sys/devices/system/cpu/cpu*/cpufreq/scaling_max_freq; do echo 4000000 > "$f"; done
          ''}
        ''}";
        end = "${pkgs.writeShellScript "gamemode-end" ''
          /run/wrappers/bin/pkexec ${pkgs.writeShellScript "gamemode-end-root" ''
            for f in /sys/devices/system/cpu/cpu*/cpufreq/scaling_max_freq; do cat /sys/devices/system/cpu/cpu0/cpufreq/cpuinfo_max_freq > "$f"; done
            echo balanced > /sys/firmware/acpi/platform_profile
          ''}
        ''}";
      };
    };
  };

  services.sunshine = {
    enable = true;
    autoStart = false;
    capSysAdmin = true;
    openFirewall = true;
    settings = {
      capture = "kms";
      encoder = "vaapi";
    };
    applications = {
      env = {
        PATH = "$(PATH):$(HOME)/.local/bin:/run/current-system/sw/bin";
      };
      apps = [
        {
          name = "Desktop";
          image-path = "desktop.png";
        }
        {
          name = "Steam";
          detached = [ "steam" ];
          image-path = "steam.png";
        }
      ];
    };
  };

  environment.systemPackages = with pkgs; [
    ryzenadj
    rpcs3
    ryubing
    gamescope
    mangohud
  ];

  mySystem.kanata.configFile = ./kanata.kbd;

  system.stateVersion = "25.11";

  systemd.network.networks."15-thunderbolt" = {
    matchConfig.Name = "thunderbolt0";
    address = [ "10.100.0.1/30" ];
    linkConfig.MTUBytes = "65520";
    networkConfig.DHCP = "no";
  };
}

```

## `nixos/hosts/fat/hardware.nix`
```nix
{ config, lib, modulesPath, ... }:

{
  imports = [
    (modulesPath + "/installer/scan/not-detected.nix")
  ];

  boot.initrd.availableKernelModules = [ "nvme" "xhci_pci" "thunderbolt" "usb_storage" "sd_mod" ];
  boot.initrd.kernelModules = [ ];
  boot.kernelModules = [ "kvm-amd" ];
  boot.extraModulePackages = [ ];

  fileSystems."/" = {
    device = "/dev/disk/by-uuid/578f961f-d280-43b1-8b90-a7497b12a33a";
    fsType = "ext4";
  };

  fileSystems."/boot" = {
    device = "/dev/disk/by-uuid/2705-2732";
    fsType = "vfat";
    options = [ "fmask=0077" "dmask=0077" ];
  };

  swapDevices = [ ];

  nixpkgs.hostPlatform = lib.mkDefault "x86_64-linux";
  hardware.cpu.amd.updateMicrocode = lib.mkDefault config.hardware.enableRedistributableFirmware;
}

```

## `nixos/hosts/fat/kanata.kbd`
```kbd
(defcfg
  ;;danger-enable-cmd yes
  ;;linux-x11-repeat-delay-rate 200,50
  linux-dev-names-exclude ("libvirtualhid Keyboard")
)

(defsrc
  esc
  grv  1    2    3    4    5    6    7    8    9    0    -    =    bspc
  tab  q    w    e    r    t    y    u    i    o    p    [    ]    \
  caps a    s    d    f    g    h    j    k    l    ;    '    ret
  lsft z    x    c    v    b    n    m    ,    .    /    rsft
  lctl lmet lalt           spc            ralt cmps rctl
)

(defalias
  esc (tap-hold-release 200 200 esc (layer-toggle extra))
  ;;mod (tap-hold-release 200 200 spc lmet)
  mod (multi f13 (tap-hold-release 200 200 spc lmet))
  ' (multi f13 (tap-hold-release 200 200 ' rctl))
  num (layer-toggle numpad)
  off (layer-switch disabled)
  on  (layer-switch main)
)

(deflayer main
  caps
  grv  1    2    3    4    5    6    7    8    9    0    -    =    bspc
  tab  q    w    e    r    t    y    u    i    o    p    [    ]    \
  @esc a    s    d    f    g    h    j    k    l    ;    @'   ret
  lsft z    x    c    v    b    n    m    ,    .    /    rsft
  lctl @off lalt           @mod           ralt cmps rctl
)

(deflayer extra
  _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    @num _    _    home end  pgup pgdn _    _    _    _
  _    lctl spc  del  bspc _    left down up   rght _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _              lsft           _    _    _
)

(deflayer numpad
  _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    _    _    _    7    8    9    0    _    _    _
  _    _    _    _    bspc _    _    4    5    6    _    _    _
  _    _    _    _    _    _    _    1    2    3    _    _
  _    _    _              lsft           _    _    _
)

(deflayer disabled
  _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _
  _    @on  _              _              _    _    _
)

(deflayer empty
  _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    f    _    _    j    _    _    _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _              _              _    _    _
)


```

## `nixos/hosts/scripts/thinkpad-daemon.go`
```go
package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const ledPath = "/proc/acpi/ibm/led"

var (
	lastState string
	mu        sync.Mutex
)

func findSwaySocket() string {
	uid := os.Getuid()
	pattern := filepath.Join("/run/user", strconv.Itoa(uid), "sway-ipc.*.sock")
	for {
		matches, _ := filepath.Glob(pattern)
		sort.Slice(matches, func(i, j int) bool {
			fi, ei := os.Stat(matches[i])
			fj, ej := os.Stat(matches[j])
			if ei != nil || ej != nil {
				return false
			}
			return fi.ModTime().After(fj.ModTime())
		})
		for _, s := range matches {
			if _, err := os.Stat(s); err == nil {
				return s
			}
		}
		time.Sleep(time.Second)
	}
}

func setLed(state string, force bool) {
	mu.Lock()
	defer mu.Unlock()
	if !force && state == lastState {
		return
	}
	if err := os.WriteFile(ledPath, []byte(state+"\n"), 0664); err == nil {
		lastState = state
	}
}

func swayRequest(conn net.Conn, msgType uint32, payload []byte) ([]byte, error) {
	hdr := make([]byte, 14)
	copy(hdr[:6], "i3-ipc")
	binary.LittleEndian.PutUint32(hdr[6:10], uint32(len(payload)))
	binary.LittleEndian.PutUint32(hdr[10:14], msgType)
	if _, err := conn.Write(append(hdr, payload...)); err != nil {
		return nil, err
	}
	respHdr := make([]byte, 14)
	if _, err := conn.Read(respHdr); err != nil {
		return nil, err
	}
	sz := binary.LittleEndian.Uint32(respHdr[6:10])
	body := make([]byte, sz)
	var readTot uint32
	for readTot < sz {
		n, err := conn.Read(body[readTot:])
		if err != nil {
			return nil, err
		}
		readTot += uint32(n)
	}
	return body, nil
}

func getLayoutIndex(sock string) int {
	conn, err := net.DialTimeout("unix", sock, time.Second)
	if err != nil {
		return 0
	}
	defer conn.Close()
	body, err := swayRequest(conn, 100, nil) // GET_INPUTS
	if err != nil {
		return 0
	}
	var inputs []struct {
		Type   string `json:"type"`
		Name   string `json:"name"`
		Index  int    `json:"xkb_active_layout_index"`
		Layout string `json:"xkb_active_layout_name"`
	}
	if json.Unmarshal(body, &inputs) != nil {
		return 0
	}
	for _, in := range inputs {
		if in.Type == "keyboard" && !strings.Contains(strings.ToLower(in.Name), "hda intel") {
			if strings.Contains(strings.ToLower(in.Layout), "russian") || in.Index == 1 {
				return 1
			}
			return 0
		}
	}
	return 0
}

func setSwayLayout(sock string, idx int) {
	conn, err := net.DialTimeout("unix", sock, time.Second)
	if err != nil {
		return
	}
	defer conn.Close()
	cmd := "input type:keyboard xkb_switch_layout " + strconv.Itoa(idx)
	_, _ = swayRequest(conn, 0, []byte(cmd)) // RUN_COMMAND
}

func syncLayout(sock string, force bool) int {
	idx := getLayoutIndex(sock)
	if idx == 1 {
		setLed("0 on", force)
	} else {
		setLed("0 off", force)
	}
	return idx
}

func syncAudioLeds() {
	check := func(target, sysfs string) {
		out, err := exec.Command("wpctl", "get-volume", target).Output()
		if err != nil {
			return
		}
		val := "0"
		if strings.Contains(string(out), "[MUTED]") {
			val = "1"
		}
		_ = os.WriteFile(sysfs, []byte(val), 0664)
	}
	check("@DEFAULT_AUDIO_SINK@", "/sys/class/leds/platform::mute/brightness")
	check("@DEFAULT_AUDIO_SOURCE@", "/sys/class/leds/platform::micmute/brightness")
}

func audioLedLoop() {
	syncAudioLeds()
	for {
		cmd := exec.Command("pactl", "subscribe")
		stdout, err := cmd.StdoutPipe()
		if err != nil || cmd.Start() != nil {
			time.Sleep(2 * time.Second)
			continue
		}
		sc := bufio.NewScanner(stdout)
		for sc.Scan() {
			line := sc.Text()
			if strings.Contains(line, "on sink") || strings.Contains(line, "on source") || strings.Contains(line, "on server") {
				syncAudioLeds()
			}
		}
		_ = cmd.Wait()
		time.Sleep(time.Second)
	}
}

func batteryLoop(sock string) {
	for {
		time.Sleep(15 * time.Second)
		bats, _ := filepath.Glob("/sys/class/power_supply/BAT*")
		lowBat := false
		for _, b := range bats {
			capB, err1 := os.ReadFile(filepath.Join(b, "capacity"))
			stB, err2 := os.ReadFile(filepath.Join(b, "status"))
			if err1 != nil || err2 != nil {
				continue
			}
			capVal, _ := strconv.Atoi(strings.TrimSpace(string(capB)))
			if strings.TrimSpace(string(stB)) == "Discharging" && capVal < 15 {
				lowBat = true
			}
		}
		if lowBat {
			setLed("0 blink", true)
			time.Sleep(1500 * time.Millisecond)
			syncLayout(sock, true)
		}
	}
}

func main() {
	sock := findSwaySocket()
	syncLayout(sock, true)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGUSR1)
	go func() {
		for range sigCh {
			syncLayout(sock, true)
			syncAudioLeds()
		}
	}()

	go func() {
		for {
			cmd := exec.Command("dbus-monitor", "--system", "type='signal',interface='org.freedesktop.login1.Manager',member='PrepareForSleep'")
			stdout, err := cmd.StdoutPipe()
			if err != nil || cmd.Start() != nil {
				time.Sleep(3 * time.Second)
				continue
			}
			sc := bufio.NewScanner(stdout)
			for sc.Scan() {
				if strings.Contains(sc.Text(), "boolean false") {
					for _, d := range []time.Duration{200 * time.Millisecond, 1200 * time.Millisecond, 2500 * time.Millisecond} {
						time.Sleep(d)
						sock = findSwaySocket()
						syncLayout(sock, true)
						syncAudioLeds()
					}
				}
			}
			_ = cmd.Wait()
			time.Sleep(time.Second)
		}
	}()

	go batteryLoop(sock)
	go audioLedLoop()

	winLayouts := map[int64]int{}
	var focusedID int64

	for {
		conn, err := net.Dial("unix", sock)
		if err != nil {
			time.Sleep(time.Second)
			sock = findSwaySocket()
			continue
		}
		_, _ = swayRequest(conn, 2, []byte(`["input","window","workspace"]`))
		for {
			hdr := make([]byte, 14)
			if _, err := conn.Read(hdr); err != nil {
				break
			}
			sz := binary.LittleEndian.Uint32(hdr[6:10])
			evType := binary.LittleEndian.Uint32(hdr[10:14])
			body := make([]byte, sz)
			var readTot uint32
			for readTot < sz {
				n, err := conn.Read(body[readTot:])
				if err != nil {
					break
				}
				readTot += uint32(n)
			}
			if evType == 0x80000015 && strings.Contains(string(body), "xkb_layout") {
				idx := syncLayout(sock, false)
				if focusedID != 0 {
					winLayouts[focusedID] = idx
				}
			} else if evType == 0x80000003 { // WINDOW event
				var ev struct {
					Change    string `json:"change"`
					Container struct {
						ID int64 `json:"id"`
					} `json:"container"`
				}
				if json.Unmarshal(body, &ev) == nil && ev.Container.ID != 0 {
					if ev.Change == "close" {
						delete(winLayouts, ev.Container.ID)
					} else if ev.Change == "focus" {
						focusedID = ev.Container.ID
						target := winLayouts[focusedID]
						if getLayoutIndex(sock) != target {
							setSwayLayout(sock, target)
						}
					}
				}
			} else if evType == 0x80000000 { // WORKSPACE event
				var ev struct {
					Change  string `json:"change"`
					Current struct {
						Nodes         []json.RawMessage `json:"nodes"`
						FloatingNodes []json.RawMessage `json:"floating_nodes"`
					} `json:"current"`
				}
				if json.Unmarshal(body, &ev) == nil && ev.Change == "focus" {
					if len(ev.Current.Nodes) == 0 && len(ev.Current.FloatingNodes) == 0 {
						focusedID = 0
						if getLayoutIndex(sock) != 0 {
							setSwayLayout(sock, 0)
						}
					}
				}
			}
		}
		conn.Close()
		time.Sleep(500 * time.Millisecond)
	}
}

```

## `nixos/hosts/scripts/trackpoint-smooth.c`
```c
#define _POSIX_C_SOURCE 199309L
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <fcntl.h>
#include <dirent.h>
#include <math.h>
#include <poll.h>
#include <ctype.h>
#include <time.h>
#include <linux/input.h>
#include <linux/uinput.h>

typedef struct {
    int hz, snapback_ms, mid_debounce_ms, mid_max_ms;
    double alpha, dyn_alpha, base, slope, power, max_gain, knee;
    double deadzone, micro_step, y_ratio, up_boost, right_boost, scale, scroll_speed;
    double vec_smooth, spline_up, ortho_damp, phase_lead, release_brake, dt_weight, trend_lead;
} Config;

static double now_sec(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return ts.tv_sec + ts.tv_nsec * 1e-9;
}

static int find_tp(char *po, size_t psz, char *no, size_t nsz) {
    DIR *d = opendir("/dev/input");
    if (!d) return -1;
    struct dirent *e;
    while ((e = readdir(d))) {
        if (strncmp(e->d_name, "event", 5)) continue;
        char sp[512], nm[256] = {0}, lw[256];
        snprintf(sp, sizeof(sp), "/sys/class/input/%s/device/name", e->d_name);
        FILE *f = fopen(sp, "r");
        if (!f) continue;
        if (fgets(nm, sizeof(nm), f)) {
            nm[strcspn(nm, "\r\n")] = 0;
            for (size_t i = 0; i <= strlen(nm); i++) lw[i] = tolower((unsigned char)nm[i]);
            if (strstr(lw, "trackpoint")) {
                snprintf(po, psz, "/dev/input/%s", e->d_name);
                snprintf(no, nsz, "%s", nm);
                fclose(f); closedir(d); return 0;
            }
        }
        fclose(f);
    }
    closedir(d); return -1;
}

static void emit(int fd, uint16_t t, uint16_t c, int32_t v) {
    struct input_event ie = { .type = t, .code = c, .value = v };
    if (write(fd, &ie, sizeof(ie)) < 0) {}
}

int main(int argc, char **argv) {
    Config c = {
        .hz = 240, .snapback_ms = 35, .mid_debounce_ms = 40, .mid_max_ms = 260,
        .alpha = 0.30, .dyn_alpha = 0.25, .base = 3.48, .slope = 0.93, .power = 1.10, .max_gain = 15.6, .knee = 0.00,
        .deadzone = 0.00, .micro_step = 0.73, .y_ratio = 0.50, .up_boost = 1.00, .right_boost = 1.00, .scale = 0.10, .scroll_speed = 0.25,
        .vec_smooth = 0.73, .spline_up = 0.60, .ortho_damp = 0.49, .phase_lead = 0.25, .release_brake = 0.55, .dt_weight = 0.40, .trend_lead = 0.20
    };
    for (int i = 1; i + 1 < argc; i++) {
        if      (!strcmp(argv[i], "--engine"))          i++;
        else if (!strcmp(argv[i], "--hz"))              c.hz              = atoi(argv[++i]);
        else if (!strcmp(argv[i], "--snapback-ms"))     c.snapback_ms     = atoi(argv[++i]);
        else if (!strcmp(argv[i], "--mid-debounce-ms")) c.mid_debounce_ms = atoi(argv[++i]);
        else if (!strcmp(argv[i], "--mid-max-ms"))      c.mid_max_ms      = atoi(argv[++i]);
        else if (!strcmp(argv[i], "--alpha"))           c.alpha           = atof(argv[++i]);
        else if (!strcmp(argv[i], "--dyn-alpha"))       c.dyn_alpha       = atof(argv[++i]);
        else if (!strcmp(argv[i], "--base"))            c.base            = atof(argv[++i]);
        else if (!strcmp(argv[i], "--slope"))           c.slope           = atof(argv[++i]);
        else if (!strcmp(argv[i], "--power"))           c.power           = atof(argv[++i]);
        else if (!strcmp(argv[i], "--max-gain"))        c.max_gain        = atof(argv[++i]);
        else if (!strcmp(argv[i], "--knee"))            c.knee            = atof(argv[++i]);
        else if (!strcmp(argv[i], "--deadzone"))        c.deadzone        = atof(argv[++i]);
        else if (!strcmp(argv[i], "--micro-step"))      c.micro_step      = atof(argv[++i]);
        else if (!strcmp(argv[i], "--y-ratio"))         c.y_ratio         = atof(argv[++i]);
        else if (!strcmp(argv[i], "--up-boost"))        c.up_boost        = atof(argv[++i]);
        else if (!strcmp(argv[i], "--right-boost"))     c.right_boost     = atof(argv[++i]);
        else if (!strcmp(argv[i], "--scale"))           c.scale           = atof(argv[++i]);
        else if (!strcmp(argv[i], "--scroll-speed"))    c.scroll_speed    = atof(argv[++i]);
        else if (!strcmp(argv[i], "--vec-smooth"))      c.vec_smooth      = atof(argv[++i]);
        else if (!strcmp(argv[i], "--spline-up"))       c.spline_up       = atof(argv[++i]);
        else if (!strcmp(argv[i], "--ortho-damp"))      c.ortho_damp      = atof(argv[++i]);
        else if (!strcmp(argv[i], "--phase-lead"))      c.phase_lead      = atof(argv[++i]);
        else if (!strcmp(argv[i], "--release-brake"))   c.release_brake   = atof(argv[++i]);
        else if (!strcmp(argv[i], "--dt-weight"))       c.dt_weight       = atof(argv[++i]);
        else if (!strcmp(argv[i], "--trend-lead"))      c.trend_lead      = atof(argv[++i]);
    }
    if (c.hz < 30) c.hz = 30; if (c.hz > 1000) c.hz = 1000;
    if (c.alpha <= 0.0) c.alpha = 0.01; if (c.alpha > 1.0) c.alpha = 1.0;

    char sp[512], dn[256];
    if (find_tp(sp, sizeof(sp), dn, sizeof(dn)) < 0) return 1;
    int sfd = open(sp, O_RDONLY | O_NONBLOCK);
    if (sfd < 0 || ioctl(sfd, EVIOCGRAB, 1) < 0) return 1;

    int ufd = open("/dev/uinput", O_WRONLY | O_NONBLOCK);
    if (ufd < 0) return 1;
    ioctl(ufd, UI_SET_EVBIT, EV_KEY); ioctl(ufd, UI_SET_EVBIT, EV_REL);
    ioctl(ufd, UI_SET_KEYBIT, BTN_LEFT); ioctl(ufd, UI_SET_KEYBIT, BTN_RIGHT); ioctl(ufd, UI_SET_KEYBIT, BTN_MIDDLE);
    ioctl(ufd, UI_SET_RELBIT, REL_X); ioctl(ufd, UI_SET_RELBIT, REL_Y);
    ioctl(ufd, UI_SET_RELBIT, REL_WHEEL); ioctl(ufd, UI_SET_RELBIT, REL_HWHEEL);
#ifdef REL_WHEEL_HI_RES
    ioctl(ufd, UI_SET_RELBIT, REL_WHEEL_HI_RES);
    ioctl(ufd, UI_SET_RELBIT, REL_HWHEEL_HI_RES);
#endif

    struct uinput_setup us = { .id = { BUS_USB, 0x17ef, 0x6009, 1 } };
    strcpy(us.name, "Elan TrackPoint Smooth");
    ioctl(ufd, UI_DEV_SETUP, &us); ioctl(ufd, UI_DEV_CREATE);
    nanosleep(&(struct timespec){0, 150000000}, NULL);
    printf("Active: %s (%s) | hz=%d\n", sp, dn, c.hz);
    fflush(stdout);

    struct pollfd pfd = { .fd = sfd, .events = POLLIN };
    double tx = 0, ty = 0, rx = 0, ry = 0, cur_alpha = c.alpha;
    double last_pkt = 0, last_tick = now_sec(), last_fast_t = 0, last_dir_x = 0, last_dir_y = 0, dir_x = 0, dir_y = 0, cross_x = 0, cross_y = 0, last_cx_t = 0, last_cy_t = 0;
    double sp_x0 = 0, sp_y0 = 0, sp_x1 = 0, sp_y1 = 0, sp_x2 = 0, sp_y2 = 0, sp_t = 0, lead_px = 0, lead_py = 0, lead_t = 0;
    double tr_bx = 0, tr_by = 0, tr_px = 0, tr_py = 0;
    int32_t ax = 0, ay = 0;
    int mid_down = 0, mid_scrolled = 0, scroll_axis = 0, mid_rel_pending = 0;
    double mid_down_t = 0.0, mid_rel_t = 0.0, last_scroll_t = 0.0;
    double scr_rx = 0, scr_ry = 0, scr_vx = 0, scr_vy = 0;
    int32_t det_x = 0, det_y = 0, scr_acc_x = 0, scr_acc_y = 0;
    int ms = 1000 / c.hz < 1 ? 1 : 1000 / c.hz;

    while (1) {
        int pr = poll(&pfd, 1, ms);
        if (pr > 0) {
            if (pfd.revents & (POLLHUP | POLLERR | POLLNVAL)) break;
            if (pfd.revents & POLLIN) {
            struct input_event ie;
            while (read(sfd, &ie, sizeof(ie)) == sizeof(ie)) {
                if (ie.type == EV_REL) {
                    if (ie.code == REL_X) ax += ie.value;
                    else if (ie.code == REL_Y) ay += ie.value;
                    else { emit(ufd, EV_REL, ie.code, ie.value); emit(ufd, EV_SYN, SYN_REPORT, 0); }
                } else if (ie.type == EV_KEY) {
                    if (ie.code == BTN_MIDDLE && c.scroll_speed > 0.0) {
                        if (ie.value == 1) {
                            if (mid_rel_pending) {
                                mid_rel_pending = 0;
                            } else {
                                mid_down = 1; mid_scrolled = 0; scroll_axis = 0;
                                mid_down_t = now_sec();
                                scr_acc_x = scr_acc_y = det_x = det_y = 0;
                            }
                        } else if (ie.value == 0 && mid_down) {
                            mid_rel_pending = 1;
                            mid_rel_t = now_sec();
                        }
                    } else {
                        emit(ufd, EV_KEY, ie.code, ie.value); emit(ufd, EV_SYN, SYN_REPORT, 0);
                    }
                } else if (ie.type == EV_SYN && (ax || ay)) {
                    if (mid_down && c.scroll_speed > 0.0) {
                        scr_acc_x += ax; scr_acc_y += ay;
                        if (scroll_axis == 0) {
                            if (abs(scr_acc_y) >= 4 && abs(scr_acc_y) >= abs(scr_acc_x)) scroll_axis = 1;
                            else if (abs(scr_acc_x) >= 4) scroll_axis = 2;
                        }
                        if (scroll_axis == 1) { scr_vy += (-ay) * 18.0 * c.scroll_speed; mid_scrolled = 1; last_scroll_t = now_sec(); }
                        else if (scroll_axis == 2) { scr_vx += ax * 18.0 * c.scroll_speed; mid_scrolled = 1; last_scroll_t = now_sec(); }
                        ax = ay = 0;
                        continue;
                    }
                    double now_ev = now_sec();
                    double dx = ax * (ax > 0 ? c.right_boost : 1.0);
                    double dy = ay * c.y_ratio * (ay < 0 ? c.up_boost : 1.0);
                    double mag = hypot(dx, dy);

                    if (mag > 0.0 && mag <= 1.5 && c.snapback_ms > 0 && (now_ev - last_fast_t) < (c.snapback_ms / 1000.0) && (dx * last_dir_x + dy * last_dir_y) < 0.0) {
                        ax = ay = 0;
                        continue;
                    }
                    if (mag >= 3.0) {
                        last_fast_t = now_ev;
                        last_dir_x = dx;
                        last_dir_y = dy;
                    }
                    if (dx * tx < 0.0) tx = 0.0;
                    if (dy * ty < 0.0) ty = 0.0;

                    if (mag > 0.0) {
                        if (fabs(dx) > 0.0) { cross_x = dx; last_cx_t = now_ev; }
                        if (fabs(dy) > 0.0) { cross_y = dy; last_cy_t = now_ev; }

                        double vdx = dx, vdy = dy;
                        if (c.vec_smooth > 0.0 && mag <= 3.0) {
                            double dt_cx = now_ev - last_cx_t, dt_cy = now_ev - last_cy_t;
                            if (vdx == 0.0 && dt_cx > 0.0 && dt_cx < 0.055 && (cross_x * dir_x) > 0.0)
                                vdx = cross_x * (1.0 - dt_cx / 0.055) * 0.65 * c.vec_smooth;
                            if (vdy == 0.0 && dt_cy > 0.0 && dt_cy < 0.055 && (cross_y * dir_y) > 0.0)
                                vdy = cross_y * (1.0 - dt_cy / 0.055) * 0.65 * c.vec_smooth;
                        }
                        double vmag = hypot(vdx, vdy);
                        double ux = vdx / vmag, uy = vdy / vmag;

                        if ((now_ev - last_pkt) > 0.045 || (ux * dir_x + uy * dir_y) < 0.0 || c.vec_smooth <= 0.0) {
                            dir_x = ux; dir_y = uy;
                        } else {
                            double sin_theta = fabs(ux * dir_y - uy * dir_x);
                            double curve_fade = 1.0 - sin_theta * 1.35;
                            if (curve_fade < 0.10) curve_fade = 0.10;
                            double speed_fade = (mag >= 4.0) ? 0.15 : (1.0 - 0.2 * (mag - 1.0));
                            double w = c.vec_smooth * speed_fade * curve_fade;
                            if (w > 0.94) w = 0.94;
                            dir_x = dir_x * w + ux * (1.0 - w);
                            dir_y = dir_y * w + uy * (1.0 - w);
                            double dlen = hypot(dir_x, dir_y);
                            if (dlen > 1e-6) { dir_x /= dlen; dir_y /= dlen; }
                        }
                        if (c.ortho_damp > 0.0 && mag <= 4.5 && hypot(dir_x, dir_y) > 0.5) {
                            double along = dx * dir_x + dy * dir_y;
                            double perp_x = dx - along * dir_x;
                            double perp_y = dy - along * dir_y;
                            double damp = 1.0 - (c.ortho_damp * 0.65);
                            dx = along * dir_x + perp_x * damp;
                            dy = along * dir_y + perp_y * damp;
                            mag = hypot(dx, dy);
                            if (mag > 1e-6) { dir_x = dx / mag; dir_y = dy / mag; }
                        } else {
                            dx = dir_x * mag;
                            dy = dir_y * mag;
                        }
                    }

                    if (c.phase_lead > 0.0 && mag > 0.0) {
                        if ((now_ev - lead_t) < 0.045 && (dx * lead_px + dy * lead_py) > 0.0) {
                            double dvx = dx - lead_px, dvy = dy - lead_py;
                            double dvmag = hypot(dvx, dvy);
                            if (dvmag > mag * 0.6) {
                                dvx *= (mag * 0.6) / dvmag;
                                dvy *= (mag * 0.6) / dvmag;
                            }
                            dx += dvx * c.phase_lead * 0.55;
                            dy += dvy * c.phase_lead * 0.55;
                            mag = hypot(dx, dy);
                        }
                        lead_px = dx; lead_py = dy; lead_t = now_ev;
                    }

                    double raw_dt = (last_pkt > 0.0) ? (now_ev - last_pkt) : 0.012;
                    last_pkt = now_ev;

                    if (mag > c.deadzone) {
                        double dyn_t = (mag - 1.4) / 4.5;
                        if (dyn_t < 0.0) dyn_t = 0.0;
                        if (dyn_t > 1.0) dyn_t = 1.0;
                        double target_alpha = c.alpha + (0.86 - c.alpha) * c.dyn_alpha * dyn_t;
                        if (target_alpha > cur_alpha) cur_alpha = target_alpha;
                        else cur_alpha += (target_alpha - cur_alpha) * 0.35;

                        if (c.dt_weight > 0.0 && mag <= 2.0 && raw_dt > 0.012 && raw_dt < 0.080) {
                            double w_dt = pow(0.012 / raw_dt, c.dt_weight * 0.85);
                            if (w_dt < 0.25) w_dt = 0.25;
                            dx *= w_dt; dy *= w_dt; mag *= w_dt;
                        }

                        if (c.spline_up > 0.0) {
                            if ((now_ev - sp_t) > 0.05 || (dx * sp_x2 + dy * sp_y2) < 0.0) {
                                sp_x0 = sp_x1 = sp_x2 = dx;
                                sp_y0 = sp_y1 = sp_y2 = dy;
                            } else {
                                sp_x0 = sp_x1; sp_y0 = sp_y1;
                                sp_x1 = sp_x2; sp_y1 = sp_y2;
                                sp_x2 = dx;    sp_y2 = dy;
                                dx += 0.25 * (sp_x2 - sp_x0) * c.spline_up;
                                dy += 0.25 * (sp_y2 - sp_y0) * c.spline_up;
                                mag = hypot(dx, dy);
                            }
                            sp_t = now_ev;
                        }

                        double eff_mag = (mag > c.knee) ? (mag - c.knee) : 0.0;
                        double g = c.base + (eff_mag > 0.0 ? c.slope * pow(eff_mag / 1.5, c.power) : 0.0);
                        if (g > c.max_gain) g = c.max_gain;
                        double ix = dx * g, iy = dy * g;

                        if (c.trend_lead > 0.0) {
                            if (raw_dt > 0.045 || (ix * tr_px + iy * tr_py) < 0.0) {
                                tr_bx = tr_by = 0.0;
                            } else {
                                double decay = exp(-raw_dt * 45.0);
                                tr_bx = 0.40 * (ix - tr_px) + 0.60 * tr_bx * decay;
                                tr_by = 0.40 * (iy - tr_py) + 0.60 * tr_by * decay;
                            }
                            tr_px = ix; tr_py = iy;
                            double lead_x = tr_bx * c.trend_lead * 0.65;
                            double lead_y = tr_by * c.trend_lead * 0.65;
                            double lim = hypot(ix, iy) * 0.45;
                            double lmag = hypot(lead_x, lead_y);
                            if (lmag > lim && lmag > 1e-6) {
                                lead_x *= lim / lmag;
                                lead_y *= lim / lmag;
                            }
                            ix += lead_x;
                            iy += lead_y;
                        }

                        if (c.micro_step > 0.0 && raw_dt > 0.110 && abs(ax) <= 1 && abs(ay) <= 1 && c.scale > 0.0) {
                            double im = hypot(ix, iy), target_m = 1.02 / c.scale;
                            if (im > target_m) {
double s_ms = 1.0 - c.micro_step * (1.0 - target_m / im);
ix *= s_ms; iy *= s_ms; rx = 0.0; ry = 0.0;
}
}
tx += ix; ty += iy;
}
ax = ay = 0;
}
}
}
        }
if (fabs(scr_vx) > 0.2 || fabs(scr_vy) > 0.2) {
double sx = scr_vx * 0.35, sy = scr_vy * 0.35;
scr_vx -= sx; scr_vy -= sy;
scr_rx += sx; scr_ry += sy;
int32_t hx = (int32_t)trunc(scr_rx), hy = (int32_t)trunc(scr_ry);
scr_rx -= hx; scr_ry -= hy;
if (hx || hy) {
#ifdef REL_WHEEL_HI_RES
if (hy) emit(ufd, EV_REL, REL_WHEEL_HI_RES, hy);
if (hx) emit(ufd, EV_REL, REL_HWHEEL_HI_RES, hx);
#endif
det_y += hy; det_x += hx;
int32_t wy = det_y / 120, wx = det_x / 120;
if (wy) { emit(ufd, EV_REL, REL_WHEEL, wy); det_y -= wy * 120; }
if (wx) { emit(ufd, EV_REL, REL_HWHEEL, wx); det_x -= wx * 120; }
emit(ufd, EV_SYN, SYN_REPORT, 0);
}
} else { scr_vx = scr_vy = 0; }
int32_t ox = 0, oy = 0;
double now = now_sec();
if (mid_rel_pending && (now - mid_rel_t) * 1000.0 >= c.mid_debounce_ms) {
double held_ms = (mid_rel_t - mid_down_t) * 1000.0;
int after_scroll = (last_scroll_t > 0.0 && (mid_rel_t - last_scroll_t) < 0.22);
if (!mid_scrolled && !after_scroll && held_ms >= 15.0 && (c.mid_max_ms <= 0 || held_ms <= c.mid_max_ms)) {
emit(ufd, EV_KEY, BTN_MIDDLE, 1); emit(ufd, EV_SYN, SYN_REPORT, 0);
emit(ufd, EV_KEY, BTN_MIDDLE, 0); emit(ufd, EV_SYN, SYN_REPORT, 0);
}
mid_down = 0; scroll_axis = 0; mid_rel_pending = 0;
}
double tick_dt = now - last_tick;
if (tick_dt <= 0.0 || tick_dt > 0.02) tick_dt = 1.0 / c.hz;
last_tick = now;
if (fabs(tx) < 0.01 && fabs(ty) < 0.01) {
tx = ty = 0;
cur_alpha = c.alpha;
continue;
}
double eff_alpha = cur_alpha;
if (c.release_brake > 0.0 && last_pkt > 0.0) {
double idle_t = now - last_pkt;
if (idle_t > 0.014) {
double ramp = (idle_t - 0.014) / 0.025;
if (ramp > 1.0) ramp = 1.0;
double target_a = eff_alpha + (0.92 - eff_alpha) * c.release_brake;
eff_alpha = eff_alpha + (target_a - eff_alpha) * ramp;
}
}
double step_alpha = (eff_alpha >= 0.999) ? 1.0 : (1.0 - pow(1.0 - eff_alpha, tick_dt * 250.0));
double sx = tx * step_alpha, sy = ty * step_alpha;
tx -= sx; ty -= sy; rx += sx * c.scale; ry += sy * c.scale;
ox = (int32_t)trunc(rx); oy = (int32_t)trunc(ry);
rx -= ox; ry -= oy;
if (ox || oy) {
if (ox) emit(ufd, EV_REL, REL_X, ox);
if (oy) emit(ufd, EV_REL, REL_Y, oy);
emit(ufd, EV_SYN, SYN_REPORT, 0);
}
}
    ioctl(ufd, UI_DEV_DESTROY);
    close(ufd);
    close(sfd);
    return 1;
}

```

## `nixos/hosts/scripts/watts-step.sh`
```sh
amd_pwr=$(ls /sys/class/drm/card*/device/hwmon/hwmon*/power1_average 2>/dev/null | head -n 1)
if [ -n "$amd_pwr" ] && [ -r "$amd_pwr" ]; then
  uw=$(cat "$amd_pwr" 2>/dev/null)
  awk -v p="$uw" 'BEGIN { printf "Потребление (APU PPT): %.2f W\n", p / 1e6 }'
  exit 0
fi

if [ -r /sys/class/powercap/intel-rapl:1/energy_uj ] || [ -e /sys/class/powercap/intel-rapl:1/energy_uj ]; then
  f="/sys/class/powercap/intel-rapl:1/energy_uj"
  lbl="Psys"
else
  f="/sys/class/powercap/intel-rapl:0/energy_uj"
  lbl="Pkg"
fi

t="/tmp/psys_last_$USER"
cur=$(sudo /run/current-system/sw/bin/cat "$f" 2>/dev/null)
now=$(date +%s%N)

bat_str=""
if [ -r /sys/class/power_supply/BAT0/power_now ]; then
  pnow=$(cat /sys/class/power_supply/BAT0/power_now 2>/dev/null)
  bst=$(cat /sys/class/power_supply/BAT0/status 2>/dev/null)
  if [ -n "$pnow" ] && [ "$pnow" -gt 0 ] 2>/dev/null; then
    bat_str=$(awk -v p="$pnow" -v s="$bst" 'BEGIN { printf " | BAT0 (%s): %.2f W", s, p / 1e6 }')
  fi
fi

if [ -f "$t" ] && [ -n "$cur" ]; then
  read prev ptime < "$t"
  echo "$cur $now" > "$t"
  awk -v c="$cur" -v p="$prev" -v n="$now" -v pt="$ptime" -v l="$lbl" -v b="$bat_str" 'BEGIN {
    dt = (n - pt) / 1e9
    if (dt > 0 && c >= p) printf "Потребление (%s): %.2f W%s\n", l, ((c - p) / 1e6) / dt, b
    else print "Калибровка..."
  }'
else
  echo "$cur $now" > "$t"
  echo "Калибровка..."
fi

```

## `nixos/hosts/thin/default.nix`
```nix
{
  config,
  pkgs,
  lib,
  ...
}:

{
  imports = [
    ./hardware.nix
    ../common-laptop.nix
    ../../modules
  ];

  networking.hostName = "thin";

  boot.kernelParams = [
    "i915.enable_fbc=1"
    "i915.enable_psr=1"
    "thinkpad_acpi.fan_control=1"
    "transparent_hugepage=madvise"
  ];

  hardware.cpu.x86.msr.enable = true;

  hardware.graphics = {
    enable = true;
    enable32Bit = true;
    extraPackages = with pkgs; [
      intel-media-driver
      intel-vaapi-driver
      libvdpau-va-gl
      intel-compute-runtime
    ];
  };

  services.undervolt = {
    enable = true;
    temp = 85;
    coreOffset = -70;
    gpuOffset = -35;
    uncoreOffset = -70;
    p1 = {
      limit = 18;
      window = 28;
    };
    p2 = {
      limit = 28;
      window = 10.0;
    };
  };

  services.tlp.settings = {
    CPU_BOOST_ON_AC = 1;
    CPU_BOOST_ON_BAT = 1;
    CPU_HWP_DYN_BOOST_ON_AC = 1;
    CPU_HWP_DYN_BOOST_ON_BAT = 1;
    CPU_MIN_PERF_ON_AC = 0;
    CPU_MIN_PERF_ON_BAT = 0;
    CPU_MAX_PERF_ON_AC = 85;
    CPU_MAX_PERF_ON_BAT = 40;
    CPU_SCALING_GOVERNOR_ON_AC = "powersave";
    CPU_SCALING_GOVERNOR_ON_BAT = "powersave";
    CPU_ENERGY_PERF_POLICY_ON_AC = "balance_power";
    CPU_ENERGY_PERF_POLICY_ON_BAT = "balance_power";
    PLATFORM_PROFILE_ON_AC = "balanced";
    PLATFORM_PROFILE_ON_BAT = "balanced";
  };

  services.thinkfan.levels = [
    [ 0 0 64 ]
    [ 1 52 72 ]
    [ 2 64 78 ]
    [ 4 72 84 ]
    [ 5 80 32767 ]
  ];

  mySystem.ai = {
    modelPath = "${
      config.users.users.${config.mySystem.user}.home
    }/.local/share/llama-models/qwen2.5-coder-7b-instruct-q4_k_m.gguf";
    threads = 4;
    contextSize = 8192;
  };

  systemd.services.trackpoint-smooth = {
    description = "Smooth Elan TrackPoint via uinput sub-pixel interpolation";
    wantedBy = [ "multi-user.target" ];
    after = [ "systemd-udev-settle.service" ];
    serviceConfig = {
      Restart = "always";
      RestartSec = 2;
      Nice = -15;
      Environment = [ "TP_ARGS=--base 3.15 --slope 0.45 --power 0.98 --knee 0.00 --max-gain 9.1 --scale 0.50 --alpha 0.30 --dyn-alpha 0.25 --release-brake 0.55 --phase-lead 0.25 --trend-lead 0.20 --dt-weight 0.40 --deadzone 0.00 --micro-step 0.73 --vec-smooth 0.73 --ortho-damp 0.49 --spline-up 0.60 --snapback-ms 35 --y-ratio 1.00 --up-boost 1.00 --right-boost 1.00 --scroll-speed 0.25 --mid-debounce-ms 35 --mid-max-ms 260 --base 3.48 --slope 0.93 --power 1.10 --knee 0.00 --max-gain 15.6 --scale 0.10 --alpha 0.30 --dyn-alpha 0.25 --release-brake 0.55 --phase-lead 0.25 --trend-lead 0.20 --dt-weight 0.40 --deadzone 0.00 --micro-step 0.73 --vec-smooth 0.73 --ortho-damp 0.49 --spline-up 0.60 --snapback-ms 35 --y-ratio 0.50 --up-boost 1.00 --right-boost 1.00 --scroll-speed 0.25 --mid-debounce-ms 40 --mid-max-ms 260 --base 2.70 --slope 0.35 --power 0.75 --knee 0.00 --max-gain 6.2 --scale 0.30 --alpha 0.35 --dyn-alpha 0.00 --release-brake 0.55 --phase-lead 0.00 --trend-lead 0.80 --dt-weight 0.40 --deadzone 0.00 --micro-step 0.98 --vec-smooth 0.73 --ortho-damp 0.49 --spline-up 1.00 --snapback-ms 35 --y-ratio 1.00 --up-boost 1.00 --right-boost 1.00 --scroll-speed 0.25 --mid-debounce-ms 40 --mid-max-ms 260 --base 4.20 --slope 0.55 --power 1.40 --knee 0.00 --max-gain 6.2 --scale 0.30 --alpha 0.35 --dyn-alpha 0.00 --release-brake 0.00 --phase-lead 0.00 --trend-lead 0.80 --dt-weight 0.40 --deadzone 0.00 --micro-step 0.98 --vec-smooth 0.73 --ortho-damp 0.50 --spline-up 1.00 --snapback-ms 65 --y-ratio 1.00 --up-boost 1.16 --right-boost 1.16 --scroll-speed 0.25 --mid-debounce-ms 65 --mid-max-ms 260 --base 4.20 --slope 0.55 --power 1.40 --knee 0.00 --max-gain 6.2 --scale 0.30 --alpha 0.35 --dyn-alpha 0.00 --release-brake 0.00 --phase-lead 0.00 --trend-lead 0.80 --dt-weight 0.40 --deadzone 0.00 --micro-step 0.98 --vec-smooth 0.73 --ortho-damp 0.50 --spline-up 1.00 --snapback-ms 65 --y-ratio 1.00 --up-boost 1.16 --right-boost 1.16 --scroll-speed 0.25 --mid-debounce-ms 65 --mid-max-ms 260 --base 4.20 --slope 0.55 --power 1.40 --knee 0.00 --max-gain 6.2 --scale 0.30 --alpha 0.35 --dyn-alpha 0.00 --release-brake 0.00 --phase-lead 0.00 --trend-lead 0.80 --dt-weight 0.40 --deadzone 0.00 --micro-step 0.98 --vec-smooth 0.73 --ortho-damp 0.50 --spline-up 1.00 --snapback-ms 65 --y-ratio 1.00 --up-boost 1.16 --right-boost 1.16 --scroll-speed 0.25 --mid-debounce-ms 65 --mid-max-ms 260 --base 4.20 --slope 0.55 --power 1.40 --knee 0.00 --max-gain 6.2 --scale 0.30 --alpha 0.35 --dyn-alpha 0.00 --release-brake 0.00 --phase-lead 0.00 --trend-lead 0.80 --dt-weight 0.40 --deadzone 0.00 --micro-step 0.98 --vec-smooth 0.73 --ortho-damp 0.50 --spline-up 1.00 --snapback-ms 65 --y-ratio 1.00 --up-boost 1.16 --right-boost 1.16 --scroll-speed 0.25 --mid-debounce-ms 65 --mid-max-ms 260 --base 4.20 --slope 0.55 --power 1.40 --knee 0.00 --max-gain 6.2 --scale 0.30 --alpha 0.35 --dyn-alpha 0.00 --release-brake 0.00 --phase-lead 0.00 --trend-lead 0.80 --dt-weight 0.40 --deadzone 0.00 --micro-step 0.98 --vec-smooth 0.73 --ortho-damp 0.50 --spline-up 1.00 --snapback-ms 65 --y-ratio 1.00 --up-boost 1.16 --right-boost 1.16 --scroll-speed 0.25 --mid-debounce-ms 65 --mid-max-ms 260 --hz 240" ];
      EnvironmentFile = "-/var/lib/trackpoint-smooth/profile.env";
      ExecStart = pkgs.writeShellScript "tp-smooth-run" ''
        STORE_BIN="${pkgs.runCommand "trackpoint-smooth" { nativeBuildInputs = [ pkgs.gcc ]; } "mkdir -p $out/bin && gcc -O2 ${../scripts/trackpoint-smooth.c} -lm -o $out/bin/trackpoint-smooth"}/bin/trackpoint-smooth"
        if [ -x /var/lib/trackpoint-smooth/trackpoint-smooth ] && [ /var/lib/trackpoint-smooth/trackpoint-smooth -nt "$STORE_BIN" ]; then
          exec /var/lib/trackpoint-smooth/trackpoint-smooth $TP_ARGS
        fi
        exec "$STORE_BIN" $TP_ARGS
      '';
    };
  };

  mySystem.kanata.configFile = ./kanata.kbd;

  system.stateVersion = "25.11";

  systemd.network.networks."15-thunderbolt" = {
    matchConfig.Name = "thunderbolt0";
    address = [ "10.100.0.2/30" ];
    linkConfig.MTUBytes = "65520";
    networkConfig.DHCP = "no";
  };
}

```

## `nixos/hosts/thin/hardware.nix`
```nix
# Do not modify this file!  It was generated by ‘nixos-generate-config’
# and may be overwritten by future invocations.  Please make changes
# to /etc/nixos/configuration.nix instead.
{
  config,
  lib,
  modulesPath,
  ...
}:

{
  imports = [
    (modulesPath + "/installer/scan/not-detected.nix")
  ];

  boot.initrd.availableKernelModules = [
    "xhci_pci"
    "ahci"
    "usb_storage"
    "sd_mod"
    "sdhci_pci"
  ];
  boot.initrd.kernelModules = [ ];
  boot.kernelModules = [ "kvm-intel" ];
  boot.extraModulePackages = [ ];

  fileSystems."/" = {
    device = "/dev/disk/by-uuid/cf90774a-5548-4198-b227-f1eca96d1d76";
    fsType = "ext4";
  };

  fileSystems."/boot" = {
    device = "/dev/disk/by-uuid/D396-0168";
    fsType = "vfat";
    options = [
      "fmask=0077"
      "dmask=0077"
    ];
  };

  swapDevices = [ ];

  nixpkgs.hostPlatform = lib.mkDefault "x86_64-linux";
  hardware.cpu.intel.updateMicrocode = lib.mkDefault config.hardware.enableRedistributableFirmware;
}

```

## `nixos/hosts/thin/kanata.kbd`
```kbd
(defcfg
  ;;danger-enable-cmd yes
  ;;linux-x11-repeat-delay-rate 200,50
)

(defsrc
  esc
  grv  1    2    3    4    5    6    7    8    9    0    -    =    bspc
  tab  q    w    e    r    t    y    u    i    o    p    [    ]    \
  caps a    s    d    f    g    h    j    k    l    ;    '    ret
  lsft z    x    c    v    b    n    m    ,    .    /    rsft
  lctl lmet lalt           spc            ralt cmps rctl
)

(defalias
  esc (tap-hold-release 200 200 esc (layer-toggle extra))
  ;;mod (tap-hold-release 200 200 spc lmet)
  mod (multi f13 (tap-hold-release 200 200 spc lmet))
  ' (multi f13 (tap-hold-release 200 200 ' rctl))
  num (layer-toggle numpad)
  off (layer-switch disabled)
  on  (layer-switch main)
)

(deflayer main
  caps
  grv  1    2    3    4    5    6    7    8    9    0    -    =    bspc
  tab  q    w    e    r    t    y    u    i    o    p    [    ]    \
  @esc a    s    d    f    g    h    j    k    l    ;    @'   ret
  lsft z    x    c    v    b    n    m    ,    .    /    rsft
  lctl @off lalt           @mod           ralt cmps rctl
)

(deflayer extra
  _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    @num _    _    home end  pgup pgdn _    _    _    _
  _    lctl spc  del  bspc _    left down up   rght _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _              lsft           _    _    _
)

(deflayer numpad
  _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    _    _    _    7    8    9    0    _    _    _
  _    _    _    _    bspc _    _    4    5    6    _    _    _
  _    _    _    _    _    _    _    1    2    3    _    _
  _    _    _              lsft           _    _    _
)

(deflayer disabled
  _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _
  _    @on  _              _              _    _    _
)

(deflayer empty
  _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    f    _    _    j    _    _    _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _              _              _    _    _
)


```

## `nixos/modules/core/locale.nix`
```nix
{ ... }:

{
  console = {
    enable = true;
    font = "Lat2-Terminus16";
    keyMap = "us";
  };

  time.timeZone = "Europe/Moscow";
  i18n.defaultLocale = "en_US.UTF-8";
  i18n.extraLocaleSettings = {
    LC_ADDRESS = "ru_RU.UTF-8";
    LC_IDENTIFICATION = "ru_RU.UTF-8";
    LC_MEASUREMENT = "ru_RU.UTF-8";
    LC_MONETARY = "ru_RU.UTF-8";
    LC_NAME = "ru_RU.UTF-8";
    LC_NUMERIC = "ru_RU.UTF-8";
    LC_PAPER = "ru_RU.UTF-8";
    LC_TELEPHONE = "ru_RU.UTF-8";
    LC_TIME = "ru_RU.UTF-8";
  };
}

```

## `nixos/modules/core/networking.nix`
```nix
{ lib, ... }:

{
  systemd.network.wait-online.enable = false;

  networking = {
    hostName = lib.mkDefault "thin";
    useNetworkd = true;
    dhcpcd.enable = false;
    firewall = {
      enable = true;
      trustedInterfaces = [
        "br+"
        "tap+"
        "veth+"
        "virbr+"
      ];
    };
    nftables.enable = true;
    wireless.iwd = {
      enable = true;
      settings = {
        General.EnableNetworkConfiguration = false;
        Settings.AutoConnect = true;
      };
    };
  };

  systemd.network.networks = {
    "10-unmanaged-labs" = {
      matchConfig.Name = "br* tap* veth* virbr*";
      linkConfig.Unmanaged = "yes";
    };
    "20-wireless" = {
      matchConfig.Type = "wlan";
      networkConfig = {
        DHCP = "yes";
        IPv6AcceptRA = true;
      };
      dhcpV4Config = {
        RouteMetric = 300;
        UseDNS = false;
      };
      ipv6AcceptRAConfig = {
        RouteMetric = 300;
        UseDNS = false;
      };
    };
    "30-wired" = {
      matchConfig.Type = "ether";
      networkConfig = {
        DHCP = "yes";
        IPv6AcceptRA = true;
      };
      dhcpV4Config = {
        RouteMetric = 100;
        UseDNS = false;
      };
      ipv6AcceptRAConfig = {
        RouteMetric = 100;
        UseDNS = false;
      };
    };
  };

  networking.nameservers = [
    "1.1.1.1"
    "8.8.8.8"
  ];

  services.resolved = {
    enable = true;
    settings.Resolve = {
      DNSOverTLS = "no";
      DNSSEC = "allow-downgrade";
      FallbackDNS = [ "1.1.1.1" "8.8.8.8" ];
    };
  };
  services.openssh = {
    enable = true;
    settings = {
      PermitRootLogin = "no";
      PasswordAuthentication = false;
    };
  };

  programs.ssh.startAgent = true;
  programs.mtr.enable = true;
}

```

## `nixos/modules/core/nix.nix`
```nix
{ config, pkgs, lib, ... }:

{
  nixpkgs.config.allowUnfree = true;
  nix.package = pkgs.lixPackageSets.stable.lix;

  nixpkgs.overlays = [
    (final: prev: {
      inherit (prev.lixPackageSets.stable)
        nixpkgs-review
        nix-eval-jobs
        nix-fast-build
        colmena
        ;
    })
  ];

  documentation.doc.enable = false;

  nix.settings = {
    experimental-features = [
      "nix-command"
      "flakes"
    ];
    auto-optimise-store = true;
    cores = lib.mkDefault 4;
    max-jobs = lib.mkDefault 1;
    always-allow-substitutes = true;
    warn-dirty = false;
    trusted-users = [ "root" "@wheel" ];
    substituters = [
      "https://cache.nixos.org"
      "https://mirror.sjtu.edu.cn/nix-channels/store"
      "https://mirrors.ustc.edu.cn/nix-channels/store"
    ];
  };

  programs.ccache.enable = false;
  programs.nix-ld.enable = true;

  programs.ssh.extraConfig = ''
    Host github.com
      Hostname ssh.github.com
      Port 443
      User git
      AddressFamily inet
      ServerAliveInterval 15
      ServerAliveCountMax 3
  '';
}

```

## `nixos/modules/core/users.nix`
```nix
{ config, lib, pkgs, ... }:

let
  cfg = config.mySystem;
  homeDir = config.users.users.${cfg.user}.home;
in
{
  options.mySystem.user = lib.mkOption {
    type = lib.types.str;
    default = "user";
    description = "Primary system user name";
  };

  config = {
  programs.git = {
    enable = true;
    config = {
      user = {
        name = "99v";
        email = "thinkslow@mail.ru";
      };
      core.pager = "delta";
      interactive.diffFilter = "delta --color-only";
      delta = {
        navigate = true;
        side-by-side = true;
        line-numbers = true;
      };
      merge.conflictstyle = "zdiff3";
      safe.directory = "${homeDir}/.dotfiles";
      init.defaultBranch = "main";
      pull.rebase = true;
      push.autoSetupRemote = true;
    };
  };

  users.users.${cfg.user} = {
    isNormalUser = true;
    description = cfg.user;
    extraGroups = [
      "audio"
      "video"
      "wheel" "systemd-journal"
      "input"
      "adbusers"
    ];
    packages = with pkgs; [ kitty ];
  };

  security.sudo.extraRules = [
    {
      users = [ cfg.user ];
      commands = [
        {
          command = "/run/current-system/sw/bin/cat /sys/class/powercap/intel-rapl\\:0/energy_uj";
          options = [ "NOPASSWD" ];
        }
        {
          command = "/run/current-system/sw/bin/cat /sys/class/powercap/intel-rapl\\:1/energy_uj";
          options = [ "NOPASSWD" ];
        }
        {
          command = "/run/current-system/sw/bin/btop";
          options = [
            "NOPASSWD"
            "SETENV"
          ];
        }
      ];
    }
  ];

  system.userActivationScripts.linkDotfiles = {
    text = ''
      DOTFILES="${homeDir}/.dotfiles/config"
      CFG="${homeDir}/.config"
      mkdir -p "$CFG"

      link_item() {
        local src="$1"
        local dst="$2"
        if [ -e "$dst" ] && [ ! -L "$dst" ]; then
          rm -rf "''${dst}.bak"
          mv "$dst" "''${dst}.bak"
        fi
        ln -sfn "$src" "$dst"
      }

      [ -L "$CFG/sway" ] && rm -f "$CFG/sway"
      mkdir -p "$CFG/sway"
      for f in "$DOTFILES/sway/"*; do
        [ -e "$f" ] && link_item "$f" "$CFG/sway/$(basename "$f")"
      done

      for dir in waybar swaync niri autostart foot kitty yazi btop flameshot lazygit imv gtk-3.0 gtk-4.0; do
        [ -d "$DOTFILES/$dir" ] && link_item "$DOTFILES/$dir" "$CFG/$dir"
      done

      mkdir -p "$CFG/mpv"
      for item in mpv.conf input.conf script-opts scripts; do
        [ -e "$DOTFILES/mpv/$item" ] && link_item "$DOTFILES/mpv/$item" "$CFG/mpv/$item"
      done

      mkdir -p "$CFG/clipse"
      for item in config.json custom_theme.json; do
        [ -e "$DOTFILES/clipse/$item" ] && link_item "$DOTFILES/clipse/$item" "$CFG/clipse/$item"
      done

      [ -L "$CFG/aichat" ] && rm -f "$CFG/aichat"
      mkdir -p "$CFG/aichat"
      [ -f "$DOTFILES/aichat/config.yaml" ] && link_item "$DOTFILES/aichat/config.yaml" "$CFG/aichat/config.yaml"

      [ -f "$DOTFILES/mimeapps.list" ] && link_item "$DOTFILES/mimeapps.list" "$CFG/mimeapps.list"

      HOST_DOTFILES="$DOTFILES/hosts/${config.networking.hostName}"
      if [ -d "$HOST_DOTFILES" ]; then
        cd "$HOST_DOTFILES"
        find . -type f -o -type l | while IFS= read -r rel; do
          rel="''${rel#./}"
          mkdir -p "$CFG/$(dirname "$rel")"
          link_item "$HOST_DOTFILES/$rel" "$CFG/$rel"
        done
      fi
    '';
  };
  };
}

```

## `nixos/modules/default.nix`
```nix
{ ... }:

{
  imports = [
    ./core/nix.nix
    ./core/locale.nix
    ./core/networking.nix
    ./core/users.nix
    ./desktop/wayland.nix
    ./desktop/audio.nix
    ./desktop/fonts.nix
    ./programs/shell
    ./programs/nixvim
    ./programs/ai.nix
    ./programs/kanata
    ./programs/virtualization.nix
    ./programs/net-lab.nix
    ./packages/cli.nix
    ./packages/gui.nix
    ./packages/dev.nix
  ];
}

```

## `nixos/modules/desktop/audio.nix`
```nix
{ config, pkgs, lib, ... }:

{
  services.pulseaudio.enable = false;
  security.rtkit.enable = true;

  services.pipewire = {
    enable = true;
    alsa = {
      enable = true;
      support32Bit = true;
    };
    pulse.enable = true;
        extraConfig.pipewire."92-low-latency" = {
      "context.properties" = {
        "default.clock.rate" = 48000;
        "default.clock.allowed-rates" = [
          44100
          48000
          88200
          96000
        ];
      };
    };
  };

  services.mpd = {
    enable = true;
    user = config.mySystem.user;
    settings = {
      music_directory = "${config.users.users.${config.mySystem.user}.home}/Audio";
      audio_output = [
        {
          type = "alsa";
          name = "Snowsky Nano Direct";
          device = "hw:CARD=NANO,DEV=0";
          mixer_type = "hardware";
          "auto_resample" = "no";
          "auto_format" = "no";
          "dop" = "yes";
        }
        {
          type = "fifo";
          name = "Visualizer Feed";
          path = "/tmp/mpd.fifo";
          format = "44100:16:2";
        }
      ];
    };
  };

  systemd.services.mpd.wantedBy = lib.mkForce [ ];
  systemd.sockets.mpd.wantedBy = [ "sockets.target" ];

  environment.systemPackages = with pkgs; [
    mpd
    ncmpcpp
    mpc
    pulsemixer
    wireplumber
    pulseaudio
    pipewire.jack
    easyeffects
    blanket
  ];
}

```

## `nixos/modules/desktop/fonts.nix`
```nix
{
  pkgs,
  ...
}:

{
  fonts.packages = with pkgs; [
    maple-mono.NF
    victor-mono
    maple-mono.truetype
    intel-one-mono
    nerd-fonts.blex-mono # IBM Plex Mono Nerd Font
    nerd-fonts.inconsolata
    nerd-fonts.jetbrains-mono
    nerd-fonts.geist-mono
    nerd-fonts.caskaydia-mono # Cascadia Mono Nerd Font
    nerd-fonts.iosevka
    nerd-fonts.symbols-only # Fallback symbols for any non-patched font
    nerd-fonts.comic-shanns-mono
    nerd-fonts.terminess-ttf
    nerd-fonts.gohufont
    nerd-fonts.hack
    nerd-fonts.monaspace
    source-code-pro
    tamsyn
    terminus_font
    font-awesome
    noto-fonts
    termsyn
    dina-font
    cascadia-code
    fira-code
    fira-code-symbols
  ];

  fonts.fontconfig = {
    enable = true;
    antialias = true;
    allowBitmaps = true;

    hinting = {
      enable = true;
      style = "full";
    };

    subpixel = {
      lcdfilter = "default";
      rgba = "rgb";
    };

    localConf = ''
      <match target="font">
        <test name="family" compare="contains">
          <string>Termsyn</string>
        </test>
        <test name="family" compare="contains">
          <string>Dina</string>
        </test>
        <test name="family" compare="contains">
          <string>Ohsnap</string>
        </test>
        <edit name="antialias" mode="assign">
          <bool>false</bool>
        </edit>
      </match>
    '';
  };
}

```

## `nixos/modules/desktop/scripts/waybar-widgets.go`
```go
package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"net"
	"fmt"
	"html"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type Output struct {
	Text    string `json:"text"`
	Tooltip string `json:"tooltip"`
	Class   string `json:"class"`
}

func emit(text, tooltip, cls string) {
	b, _ := json.Marshal(Output{Text: text, Tooltip: tooltip, Class: cls})
	fmt.Println(string(b))
}

func runCmd(name string, args ...string) string {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return ""
	}
	return string(out)
}

func readStr(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func readInt64(path string) (int64, bool) {
	s := readStr(path)
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseInt(s, 10, 64)
	return v, err == nil
}

func sep(width int) string {
	return `<span color="#414868">` + strings.Repeat("─", width) + `</span>`
}

func sepTitle(width int, title string) string {
	t := " " + title + " "
	r := []rune(t)
	center := 17
	dotIdx := -1
	for i, ch := range r {
		if ch == '·' {
			dotIdx = i
			break
		}
	}
	var l, right int
	if dotIdx != -1 {
		l = max(1, center-dotIdx)
		right = max(1, width-l-len(r))
	} else {
		rem := max(2, width-len(r))
		l = rem / 2
		right = rem - l
	}
	return fmt.Sprintf(`<span color="#414868">%s</span><span color="#c0caf5">%s</span><span color="#414868">%s</span>`,
		strings.Repeat("─", l), html.EscapeString(t), strings.Repeat("─", right))
}

func makeBar(pct, width int, col string) string {
	pct = max(0, min(100, pct))
	filled := max(0, min(width, int(math.Round(float64(pct*width)/100.0))))
	return fmt.Sprintf(`<span color="%s">%s</span><span color="#3b4261">%s</span>`,
		col, strings.Repeat("▰", filled), strings.Repeat("▱", width-filled))
}

func truncStr(s string, maxLen int) string {
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	return string(r[:maxLen-1]) + "…"
}

func readRaplWatts() (float64, bool) {
	if matches, _ := filepath.Glob("/sys/class/drm/card*/device/hwmon/hwmon*/power1_average"); len(matches) > 0 {
		if uw, ok := readInt64(matches[0]); ok && uw > 0 {
			return float64(uw) / 1e6, true
		}
	}
	for _, p := range []string{"/sys/class/powercap/intel-rapl:1/energy_uj", "/sys/class/powercap/intel-rapl:0/energy_uj"} {
		cur, ok := readInt64(p)
		if !ok {
			continue
		}
		now := time.Now().UnixNano()
		sf := "/tmp/waybar_rapl_prev.json"
		var prev struct {
			E int64 `json:"e"`
			T int64 `json:"t"`
		}
		if b, err := os.ReadFile(sf); err == nil {
			_ = json.Unmarshal(b, &prev)
		}
		b, _ := json.Marshal(struct {
			E int64 `json:"e"`
			T int64 `json:"t"`
		}{cur, now})
		_ = os.WriteFile(sf, b, 0644)
		if prev.T > 0 && now > prev.T && cur >= prev.E {
			dt := float64(now-prev.T) / 1e9
			return (float64(cur-prev.E) / 1e6) / dt, true
		}
		return 0, true
	}
	return 0, false
}

func readFan() string {
	fanRPM, fanLvl := "N/A", ""
	for _, line := range strings.Split(readStr("/proc/acpi/ibm/fan"), "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 && f[0] == "speed:" {
			fanRPM = f[1] + " RPM"
		} else if len(f) >= 2 && f[0] == "level:" {
			fanLvl = f[1]
		}
	}
	if fanLvl != "" && fanRPM != "N/A" {
		return fmt.Sprintf("%s (L%s)", fanRPM, fanLvl)
	}
	return fanRPM
}

func cpuColor(pct int) string {
	if pct >= 75 {
		return "#f7768e"
	}
	if pct >= 40 {
		return "#e0af68"
	}
	return "#9ece6a"
}

func fmtPct(p int) string {
	if p < 0 {
		p = 0
	}
	return fmt.Sprintf("%02d%%", p)
}

func runCPU() {
	type stat struct{ Idle, Total uint64 }
	cur := map[string]stat{}
	for _, line := range strings.Split(readStr("/proc/stat"), "\n") {
		if !strings.HasPrefix(line, "cpu") {
			continue
		}
		f := strings.Fields(line)
		if len(f) < 8 {
			continue
		}
		var tot uint64
		var vals [7]uint64
		for i := 0; i < 7; i++ {
			vals[i], _ = strconv.ParseUint(f[i+1], 10, 64)
			tot += vals[i]
		}
		cur[f[0]] = stat{Idle: vals[3] + vals[4], Total: tot}
	}
	sf := "/tmp/waybar_cpu_prev_go.json"
	prev := map[string]stat{}
	if b, err := os.ReadFile(sf); err == nil {
		_ = json.Unmarshal(b, &prev)
	}
	if b, err := json.Marshal(cur); err == nil {
		_ = os.WriteFile(sf, b, 0644)
	}
	usages := map[string]int{}
	var cores []string
	for k, c := range cur {
		if p, ok := prev[k]; ok && c.Total > p.Total {
			dt, di := c.Total-p.Total, c.Idle-p.Idle
			usages[k] = int(math.Round(100.0 * float64(dt-di) / float64(dt)))
		}
		if k != "cpu" {
			cores = append(cores, k)
		}
	}
	sort.Slice(cores, func(i, j int) bool {
		a, _ := strconv.Atoi(cores[i][3:])
		b, _ := strconv.Atoi(cores[j][3:])
		return a < b
	})
	ncpu := max(1, len(cores))
	temp := "N/A"
	if f := strings.Fields(readStr("/proc/acpi/ibm/thermal")); len(f) >= 1 && f[0] != "-128" {
		temp = f[0] + "°C"
	}
	var fSum float64
	var fCnt int
	matches, _ := filepath.Glob("/sys/devices/system/cpu/cpu[0-9]*/cpufreq/scaling_cur_freq")
	for _, m := range matches {
		if v, ok := readInt64(m); ok {
			fSum += float64(v)
			fCnt++
		}
	}
	freq := ""
	if fCnt > 0 {
		freq = fmt.Sprintf("%.2fG", (fSum/float64(fCnt))/1e6)
	}
	load := ""
	if f := strings.Fields(readStr("/proc/loadavg")); len(f) >= 3 {
		load = fmt.Sprintf("Load %s %s %s", f[0], f[1], f[2])
	}
	tot := usages["cpu"]
	rows := []string{
		sepTitle(36, load),
		"",
		fmt.Sprintf(`<span color="#7dcfff">CPU</span> %s <span color="%s">%02d%%</span> <span color="#bb9af7">%s</span> <span color="#7aa2f7">%s</span>`,
			makeBar(tot, 14, cpuColor(tot)), cpuColor(tot), tot, temp, freq),
		sep(36),
	}
	half := (len(cores) + 1) / 2
	for i := 0; i < half; i++ {
		u1 := usages[cores[i]]
		l := fmt.Sprintf(`<span color="#a9b1d6">C%02d</span> %s <span color="%s">%02d%%</span>`, i, makeBar(u1, 8, cpuColor(u1)), cpuColor(u1), u1)
		if i+half < len(cores) {
			u2 := usages[cores[i+half]]
			r := fmt.Sprintf(`<span color="#a9b1d6">C%02d</span> %s <span color="%s">%02d%%</span>`, i+half, makeBar(u2, 8, cpuColor(u2)), cpuColor(u2), u2)
			rows = append(rows, l+` <span color="#414868">│</span> `+r)
		} else {
			rows = append(rows, l)
		}
	}
	rows = append(rows, "", sepTitle(36, "Fan "+readFan()), "", sepTitle(36, "Top CPU"))
	var topCPU []string
	var totDelta uint64
	if p, ok := prev["cpu"]; ok && cur["cpu"].Total > p.Total {
		totDelta = cur["cpu"].Total - p.Total
	}
	if tot >= 15 && totDelta > 0 {
		type cpuProc struct {
			pcpu float64
			comm string
		}
		pf := "/tmp/waybar_proc_prev.json"
		prevProcs := map[string]uint64{}
		if b, err := os.ReadFile(pf); err == nil {
			_ = json.Unmarshal(b, &prevProcs)
		}
		curProcs := map[string]uint64{}
		var cpuList []cpuProc
		procDirs, _ := filepath.Glob("/proc/[0-9]*/stat")
		for _, sp := range procDirs {
			raw := readStr(sp)
			lp, rp := strings.IndexByte(raw, '('), strings.LastIndexByte(raw, ')')
			if lp < 0 || rp <= lp+1 {
				continue
			}
			comm := raw[lp+1 : rp]
			if strings.Contains(comm, "waybar-wrap") || comm == "waybar-widgets" {
				continue
			}
			f := strings.Fields(raw[rp+2:])
			if len(f) < 13 {
				continue
			}
			utime, _ := strconv.ParseUint(f[11], 10, 64)
			stime, _ := strconv.ParseUint(f[12], 10, 64)
			pid := filepath.Base(filepath.Dir(sp))
			ticks := utime + stime
			curProcs[pid] = ticks
			if pt, ok := prevProcs[pid]; ok && ticks > pt {
				pcpu := 100.0 * float64(ticks-pt) * float64(ncpu) / float64(totDelta)
				if pcpu >= 0.5 {
					cpuList = append(cpuList, cpuProc{pcpu: pcpu, comm: comm})
				}
			}
		}
		if b, err := json.Marshal(curProcs); err == nil {
			_ = os.WriteFile(pf, b, 0644)
		}
		sort.Slice(cpuList, func(i, j int) bool { return cpuList[i].pcpu > cpuList[j].pcpu })
		gradCols := []string{"#f7768e", "#f98982", "#fb9c76", "#e0af68", "#c8be69", "#b3c669", "#9ece6a", "#86c97c"}
		for i := 0; i < len(cpuList) && len(topCPU) < 8; i++ {
			col := gradCols[min(i, len(gradCols)-1)]
			topCPU = append(topCPU, fmt.Sprintf(`<span color="%s">%4.1f%%</span> <span color="#cfc9c2">%-10s</span>`,
				col, cpuList[i].pcpu/float64(ncpu), html.EscapeString(truncStr(cpuList[i].comm, 10))))
		}
	}
	for len(topCPU) < 8 {
		lbl := "..."
		if len(topCPU) == 0 {
			lbl = "idle"
		}
		topCPU = append(topCPU, fmt.Sprintf(`<span color="#565f89">%-16s</span>`, lbl))
	}
	for i := 0; i < 4; i++ {
		rows = append(rows, topCPU[i]+` <span color="#414868">│</span> `+topCPU[i+4])
	}
	cls := "normal"
	if tot >= 85 {
		cls = "critical"
	} else if tot >= 60 {
		cls = "warning"
	}
	emit(fmt.Sprintf(" %02d", tot), "<tt>"+strings.Join(rows, "\n")+"</tt>", cls)
}
func fmtBytesShort(b uint64) string {
	gib := float64(b) / (1024 * 1024 * 1024)
	if gib >= 1.0 {
		return fmt.Sprintf("%.1fG", gib)
	}
	return fmt.Sprintf("%.0fM", float64(b)/(1024*1024))
}

func memColor(pct int) string {
	if pct >= 85 {
		return "#f7768e"
	}
	if pct >= 65 {
		return "#e0af68"
	}
	return "#9ece6a"
}

func runMem() {
	info := map[string]uint64{}
	for _, line := range strings.Split(readStr("/proc/meminfo"), "\n") {
		p := strings.SplitN(line, ":", 2)
		if len(p) == 2 {
			if f := strings.Fields(p[1]); len(f) > 0 {
				v, _ := strconv.ParseUint(f[0], 10, 64)
				info[p[0]] = v * 1024
			}
		}
	}
	mTot := max(uint64(1), info["MemTotal"])
	mUsed := uint64(0)
	if mTot > info["MemAvailable"] {
		mUsed = mTot - info["MemAvailable"]
	}
	mPct := int(math.Round(float64(mUsed*100) / float64(mTot)))
	cached := info["Cached"] + info["Buffers"] + info["SReclaimable"]
	sTot := info["SwapTotal"]
	sUsed := uint64(0)
	if sTot > info["SwapFree"] {
		sUsed = sTot - info["SwapFree"]
	}
	sPct := 0
	if sTot > 0 {
		sPct = int(math.Round(float64(sUsed*100) / float64(sTot)))
	}
	rows := []string{
		fmt.Sprintf(`<span color="#7dcfff">%-4s</span> %s <span color="%s">%02d%%</span> <span color="#cfc9c2">%s/%s</span>`,
			"RAM", makeBar(mPct, 12, memColor(mPct)), memColor(mPct), mPct, fmtBytesShort(mUsed), fmtBytesShort(mTot)),
	}
	if sTot > 0 {
		rows = append(rows, fmt.Sprintf(`<span color="#bb9af7">%-4s</span> %s <span color="%s">%02d%%</span> <span color="#cfc9c2">%s/%s</span>`,
			"Swap", makeBar(sPct, 12, memColor(sPct)), memColor(sPct), sPct, fmtBytesShort(sUsed), fmtBytesShort(sTot)))
	}
	rows = append(rows,
		sep(34),
		func() string {
			center := func(txt string, w int) (int, int) {
				pad := max(0, w-len([]rune(txt)))
				return pad / 2, pad - pad/2
			}
			cStr, aStr := fmtBytesShort(cached), fmtBytesShort(info["MemAvailable"])
			l1, r1 := center("Cache "+cStr, 16)
			l2, r2 := center("Avail "+aStr, 16)
			return fmt.Sprintf(`%s<span color="#a9b1d6">Cache</span> <span color="#cfc9c2">%s</span>%s<span color="#414868">│</span>%s<span color="#a9b1d6">Avail</span> <span color="#cfc9c2">%s</span>%s`,
				strings.Repeat(" ", l1), cStr, strings.Repeat(" ", r1),
				strings.Repeat(" ", l2), aStr, strings.Repeat(" ", r2))
		}(),
	)
	rows = append(rows, "", sepTitle(34, "Top Memory (RSS)"))
	var topMem []string
	if mUsed >= 4*1024*1024*1024 {
		type memProc struct {
			rss  uint64
			comm string
		}
		var memList []memProc
		pageSz := uint64(os.Getpagesize())
		statmFiles, _ := filepath.Glob("/proc/[0-9]*/statm")
		for _, mp := range statmFiles {
			f := strings.Fields(readStr(mp))
			if len(f) < 2 {
				continue
			}
			pages, _ := strconv.ParseUint(f[1], 10, 64)
			if pages == 0 {
				continue
			}
			comm := readStr(filepath.Dir(mp) + "/comm")
			if comm == "" {
				continue
			}
			memList = append(memList, memProc{rss: pages * pageSz, comm: comm})
		}
		sort.Slice(memList, func(i, j int) bool { return memList[i].rss > memList[j].rss })
		gradCols := []string{"#f7768e", "#f98982", "#fb9c76", "#e0af68", "#c8be69", "#b3c669", "#9ece6a", "#86c97c"}
		for i := 0; i < len(memList) && len(topMem) < 8; i++ {
			col := gradCols[min(i, len(gradCols)-1)]
			topMem = append(topMem, fmt.Sprintf(`<span color="%s">%5s</span> <span color="#cfc9c2">%-9s</span>`,
				col, fmtBytesShort(memList[i].rss), html.EscapeString(truncStr(memList[i].comm, 9))))
		}
	}
	for len(topMem) < 8 {
		lbl := "..."
		if len(topMem) == 0 {
			lbl = "idle"
		}
		topMem = append(topMem, fmt.Sprintf(`<span color="#565f89">%-15s</span>`, lbl))
	}
	for i := 0; i < 4; i++ {
		rows = append(rows, topMem[i]+` <span color="#414868">│</span> `+topMem[i+4])
	}
	cls := "normal"
	if mPct >= 85 {
		cls = "critical"
	} else if mPct >= 70 {
		cls = "warning"
	}
	emit(fmt.Sprintf(" %02d", mPct), "<tt>"+strings.Join(rows, "\n")+"</tt>", cls)
}
func batColor(pct int, chg bool) string {
	if chg {
		return "#7dcfff"
	}
	if pct <= 15 {
		return "#f7768e"
	}
	if pct <= 35 {
		return "#e0af68"
	}
	return "#9ece6a"
}

func runBat() {
	bats, _ := filepath.Glob("/sys/class/power_supply/BAT*")
	sort.Strings(bats)
	if len(bats) == 0 {
		emit(" AC", "<tt><span color=\"#7dcfff\">AC Power</span></tt>", "normal")
		return
	}
	b := bats[0]
	cap64, _ := readInt64(b + "/capacity")
	cap := int(cap64)
	st := readStr(b + "/status")
	if st == "" {
		st = "Unknown"
	}
	pUW, hasP := readInt64(b + "/power_now")
	vUV, hasV := readInt64(b + "/voltage_now")
	cUA, hasC := readInt64(b + "/current_now")
	if !hasP && hasV && hasC {
		pUW = (vUV * cUA) / 1_000_000
	}
	watts := float64(pUW) / 1e6
	pwrLabel := "Bat"
	if watts < 0.05 {
		if rw, ok := readRaplWatts(); ok && rw > 0 {
			watts = rw
			pwrLabel = "Sys"
		} else if out := strings.TrimSpace(runCmd("sudo", "-n", "/run/current-system/sw/bin/cat", "/sys/class/powercap/intel-rapl:1/energy_uj")); out != "" {
			if cur, err := strconv.ParseInt(out, 10, 64); err == nil {
				now := time.Now().UnixNano()
				sf := "/tmp/waybar_rapl_prev.json"
				var prev struct {
					E int64 `json:"e"`
					T int64 `json:"t"`
				}
				if raw, err := os.ReadFile(sf); err == nil {
					_ = json.Unmarshal(raw, &prev)
				}
				raw, _ := json.Marshal(struct {
					E int64 `json:"e"`
					T int64 `json:"t"`
				}{cur, now})
				_ = os.WriteFile(sf, raw, 0644)
				if prev.T > 0 && now > prev.T && cur >= prev.E {
					watts = (float64(cur-prev.E) / 1e6) / (float64(now-prev.T) / 1e9)
					pwrLabel = "Sys"
				}
			}
		}
	}
	eNow, hasEN := readInt64(b + "/energy_now")
	eFull, hasEF := readInt64(b + "/energy_full")
	eDes, hasED := readInt64(b + "/energy_full_design")
	tStr := st
	if pUW > 100_000 && hasEN {
		if st == "Discharging" {
			hrs := float64(eNow) / float64(pUW)
			tStr = fmt.Sprintf("%dh %02dm left", int(hrs), int((hrs-float64(int(hrs)))*60))
		} else if st == "Charging" && hasEF && eFull > eNow {
			hrs := float64(eFull-eNow) / float64(pUW)
			tStr = fmt.Sprintf("%dh %02dm full", int(hrs), int((hrs-float64(int(hrs)))*60))
		}
	}
	chg := st == "Charging"
	icons := []string{"󰁺", "󰁼", "󰁾", "󰂀", "󰁹"}
	icon := icons[min(4, cap/20)]
	if chg {
		icon = "󰂄"
	} else if st == "Full" || st == "Not charging" {
		icon = "󰚥"
	}
	h, _ := readInt64(b + "/cycle_count")
	hlth := 0
	if hasEF && hasED && eDes > 0 {
		hlth = int(math.Round(float64(eFull*100) / float64(eDes)))
	}
	tlpMode := "TLP BAT"
	if pwr := readStr("/run/tlp/last_pwr"); pwr != "" {
		if pwr == "0" {
			tlpMode = "TLP AC"
		}
	} else if readStr("/sys/class/power_supply/AC/online") == "1" {
		tlpMode = "AC (no-tlp)"
	} else {
		tlpMode = "BAT (no-tlp)"
	}
	if prof := readStr("/sys/firmware/acpi/platform_profile"); prof != "" {
		shortProf := map[string]string{
			"low-power":   "low",
			"balanced":    "bal",
			"performance": "perf",
		}[prof]
		if shortProf == "" {
			shortProf = prof
		}
		tlpMode += " · " + shortProf
	}
	rows := []string{
		fmt.Sprintf(`<span color="#7dcfff">BAT</span> %s <span color="%s">%02d%%</span> <span color="#bb9af7">%s</span>`,
			makeBar(cap, 13, batColor(cap, chg)), batColor(cap, chg), cap, tlpMode),
		sepTitle(33, tStr),
		fmt.Sprintf(`<span color="#a9b1d6">%-4s</span> <span color="#e0af68">%-10s</span> <span color="#414868">│</span> <span color="#a9b1d6">Volt</span> <span color="#cfc9c2">%.2f V</span>`,
			pwrLabel, fmt.Sprintf("%.2f W", watts), float64(vUV)/1e6),
		fmt.Sprintf(`<span color="#a9b1d6">Cap </span> <span color="#cfc9c2">%-10s</span> <span color="#414868">│</span> <span color="#a9b1d6">Hlth</span> <span color="#9ece6a">%02d%% (%d)</span>`,
			fmt.Sprintf("%.1f/%.1fW", float64(eNow)/1e6, float64(eFull)/1e6), hlth, h),
	}
	cls := "normal"
	if chg {
		cls = "charging"
	} else if cap <= 15 {
		cls = "critical"
	} else if cap <= 35 {
		cls = "warning"
	}
	emit(fmt.Sprintf("%s %02d", icon, cap), "<tt>"+strings.Join(rows, "\n")+"</tt>", cls)
}
func runNet() {
	rt := runCmd("ip", "-4", "route", "show", "default")
	iface, gw := "", "none"
	if m := regexp.MustCompile(`dev\s+(\S+)`).FindStringSubmatch(rt); len(m) > 1 {
		iface = m[1]
	}
	if m := regexp.MustCompile(`via\s+(\S+)`).FindStringSubmatch(rt); len(m) > 1 {
		gw = m[1]
	}
	if iface == "" {
		emit("\uf071", "<tt><span color=\"#f7768e\">Offline</span>\n"+sep(32)+"\n<span color=\"#565f89\">No default route</span></tt>", "disconnected")
		return
	}
	ipAddr := "none"
	if m := regexp.MustCompile(`inet\s+(\S+)`).FindStringSubmatch(runCmd("ip", "-4", "-o", "addr", "show", "dev", iface)); len(m) > 1 {
		ipAddr = strings.Split(m[1], "/")[0]
	}
	rxB, _ := readInt64("/sys/class/net/" + iface + "/statistics/rx_bytes")
	txB, _ := readInt64("/sys/class/net/" + iface + "/statistics/tx_bytes")
	var vpns []string
	for _, line := range strings.Split(runCmd("ip", "-4", "-o", "addr", "show"), "\n") {
		f := strings.Fields(line)
		if len(f) >= 4 {
			for _, p := range []string{"wg", "tun", "tap", "ppp", "tailscale", "vortix"} {
				if strings.HasPrefix(f[1], p) {
					vpns = append(vpns, f[1])
					break
				}
			}
		}
	}
	iw := runCmd("iw", "dev", iface, "link")
	iwd := ""
	if !strings.Contains(iw, "Connected to") {
		iwd = runCmd("iwctl", "station", iface, "show")
	}
	var rows []string
	icon, cls := "\uf0c1", "ethernet"
	if strings.Contains(iw, "Connected to") || strings.Contains(iwd, "Connected network") {
		ssid := "Wi-Fi"
		if m := regexp.MustCompile(`SSID:\s*(.+)`).FindStringSubmatch(iw); len(m) > 1 {
			ssid = strings.TrimSpace(m[1])
		} else if m := regexp.MustCompile(`Connected network\s+(.+)`).FindStringSubmatch(iwd); len(m) > 1 {
			ssid = strings.TrimSpace(m[1])
		}
		dbm := -65
		if m := regexp.MustCompile(`signal:\s*(-?\d+)\s*dBm`).FindStringSubmatch(iw); len(m) > 1 {
			dbm, _ = strconv.Atoi(m[1])
		} else if m := regexp.MustCompile(`RSSI\s+(-?\d+)\s*dBm`).FindStringSubmatch(iwd); len(m) > 1 {
			dbm, _ = strconv.Atoi(m[1])
		}
		pct := max(0, min(100, 2*(dbm+100)))
		sc := "#9ece6a"
		if pct < 40 {
			sc = "#f7768e"
		} else if pct < 70 {
			sc = "#e0af68"
		}
		rows = append(rows,
			fmt.Sprintf(`<span color="#7dcfff">Wi-Fi</span> %s <span color="%s">%3d%%</span> <span color="#bb9af7">%s</span>`,
				makeBar(pct, 10, sc), sc, pct, html.EscapeString(truncStr(ssid, 13))),
			sep(36),
			fmt.Sprintf(`<span color="#a9b1d6">Iface</span> <span color="#cfc9c2">%-12s</span> <span color="#414868">│</span> <span color="#a9b1d6">Sig</span> <span color="#cfc9c2">%d dBm</span>`,
				html.EscapeString(iface), dbm),
		)
		icon, cls = "\uf1eb", "wifi"
	} else {
		speed := readStr("/sys/class/net/" + iface + "/speed")
		spdStr := "Up"
		if speed != "" && speed != "-1" {
			spdStr = speed + "M"
		}
		rows = append(rows,
			fmt.Sprintf(`<span color="#7dcfff">Net</span> <span color="#9ece6a">Connected</span> <span color="#414868">·</span> <span color="#bb9af7">%s</span> <span color="#a9b1d6">(%s)</span>`,
				html.EscapeString(iface), spdStr),
			sep(36),
		)
	}
	rows = append(rows,
		fmt.Sprintf(`<span color="#a9b1d6">IP</span> <span color="#7aa2f7">%-15s</span> <span color="#414868">│</span> <span color="#a9b1d6">RX</span> <span color="#9ece6a">%s</span>`, ipAddr, fmtBytesShort(uint64(rxB))),
		fmt.Sprintf(`<span color="#a9b1d6">GW</span> <span color="#cfc9c2">%-15s</span> <span color="#414868">│</span> <span color="#a9b1d6">TX</span> <span color="#e0af68">%s</span>`, gw, fmtBytesShort(uint64(txB))),
	)
	if len(vpns) > 0 {
		rows = append(rows, fmt.Sprintf(`<span color="#a9b1d6">VPN</span> <span color="#9ece6a">%s</span>`, html.EscapeString(strings.Join(vpns, ", "))))
		icon = `<span color="#9ece6a"></span> ` + icon
		cls += " vpn"
	}
	emit(icon, "<tt>"+strings.Join(rows, "\n")+"</tt>", cls)
}

func runAudio() {
	getVol := func(t string) (int, bool) {
		out := runCmd("wpctl", "get-volume", t)
		vol := 0
		if m := regexp.MustCompile(`Volume:\s*([\d.]+)`).FindStringSubmatch(out); len(m) > 1 {
			v, _ := strconv.ParseFloat(m[1], 64)
			vol = int(math.Round(v * 100))
		}
		return vol, strings.Contains(out, "[MUTED]")
	}
	getName := func(t string) string {
		cf := "/tmp/waybar_audio_name_" + strings.Trim(t, "@")
		if st, err := os.Stat(cf); err == nil && time.Since(st.ModTime()) < 15*time.Second {
			if b, err := os.ReadFile(cf); err == nil && len(b) > 0 {
				return string(b)
			}
		}
		out := runCmd("wpctl", "inspect", t)
		for _, k := range []string{"node.nick", "node.description", "device.description"} {
			if m := regexp.MustCompile(k + `\s*=\s*"([^"]+)"`).FindStringSubmatch(out); len(m) > 1 {
				_ = os.WriteFile(cf, []byte(m[1]), 0644)
				return m[1]
			}
		}
		return "Default Audio"
	}
	sVol, sMute := getVol("@DEFAULT_AUDIO_SINK@")
	mVol, mMute := getVol("@DEFAULT_AUDIO_SOURCE@")
	sName, mName := getName("@DEFAULT_AUDIO_SINK@"), getName("@DEFAULT_AUDIO_SOURCE@")

	col := "#9ece6a"
	if sMute {
		col = "#565f89"
	} else if sVol > 100 {
		col = "#f7768e"
	} else if sVol >= 70 {
		col = "#e0af68"
	}
	text, cls, sSt := fmt.Sprintf("\uf026 %02d", sVol), "muted", `<span color="#f7768e">Muted</span>`
	if !sMute {
		ic := "\uf028"
		if sVol == 0 {
			ic = "\uf026"
		} else if sVol < 50 {
			ic = "\uf027"
		}
		text, cls = fmt.Sprintf("%s %02d", ic, sVol), "normal"
		if sVol > 100 {
			cls = "boost"
		}
		sSt = fmt.Sprintf(`<span color="%s">%02d%%</span>`, col, sVol)
	}
	mCol := "#9ece6a"
	mSt := fmt.Sprintf(`<span color="#9ece6a">%02d%%</span>`, mVol)
	if mMute {
		mCol = "#565f89"
		mSt = `<span color="#f7768e">Muted</span>`
		text = `<span color="#f7768e"></span> ` + text
	}
	rows := []string{
		fmt.Sprintf(`<span color="#7dcfff">Out</span> %s %s`, makeBar(min(100, sVol), 18, col), sSt),
		fmt.Sprintf(`<span color="#bb9af7">%s</span>`, html.EscapeString(truncStr(sName, 28))),
		sep(28),
		fmt.Sprintf(`<span color="#7dcfff">Mic</span> %s %s`, makeBar(min(100, mVol), 18, mCol), mSt),
		fmt.Sprintf(`<span color="#cfc9c2">%s</span>`, html.EscapeString(truncStr(mName, 28))),
	}
	emit(text, "<tt>"+strings.Join(rows, "\n")+"</tt>", cls)
}

func scanDirsBg() {
	lockFile := "/tmp/waybar_dir_scan.lock"
	if st, err := os.Stat(lockFile); err == nil && time.Since(st.ModTime()) < 15*time.Minute {
		return
	}
	_ = os.WriteFile(lockFile, []byte("1"), 0644)
	defer os.Remove(lockFile)

	type cacheData struct {
		Ts    int64             `json:"ts"`
		Bytes map[string]uint64 `json:"bytes"`
	}
	saveCache := func(m map[string]uint64) {
		if b, err := json.Marshal(cacheData{Ts: time.Now().Unix(), Bytes: m}); err == nil {
			_ = os.WriteFile("/tmp/waybar_dir_bytes.json.tmp", b, 0644)
			_ = os.Rename("/tmp/waybar_dir_bytes.json.tmp", "/tmp/waybar_dir_bytes.json")
		}
	}
	saveCache(map[string]uint64{})

	homeDir, _ := os.UserHomeDir()
	dirs := map[string][]string{
		"Home":  {"-n", "19", "ionice", "-c", "3", "du", "-sxb", "--exclude=.cache", homeDir},
		"Cache": {"-n", "19", "ionice", "-c", "3", "du", "-sxb", filepath.Join(homeDir, ".cache")},
	}
	res := map[string]uint64{}
	for k, args := range dirs {
		out, _ := exec.Command("nice", args...).Output()
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		if len(lines) > 0 {
			if f := strings.Fields(lines[len(lines)-1]); len(f) >= 1 {
				if sz, err := strconv.ParseUint(f[0], 10, 64); err == nil {
					res[k] = sz
				}
			}
		}
	}
	saveCache(res)
}

func dirBytesCached() map[string]uint64 {
	sf := "/tmp/waybar_dir_bytes.json"
	type cacheData struct {
		Ts    int64             `json:"ts"`
		Bytes map[string]uint64 `json:"bytes"`
	}
	var c cacheData
	if b, err := os.ReadFile(sf); err == nil {
		_ = json.Unmarshal(b, &c)
	}
	if c.Bytes == nil {
		c.Bytes = map[string]uint64{}
	}
	if time.Now().Unix()-c.Ts >= 900 {
		if exe, err := os.Executable(); err == nil {
			_ = exec.Command(exe, "disk-scan").Start()
		}
	}
	return c.Bytes
}

func diskColor(pct int) string {
	if pct >= 85 {
		return "#f7768e"
	}
	if pct >= 70 {
		return "#e0af68"
	}
	return "#9ece6a"
}

func runDisk() {
	statFS := func(path string) (used, total uint64, pct int) {
		var st syscall.Statfs_t
		if err := syscall.Statfs(path, &st); err != nil || st.Blocks == 0 {
			return 0, 0, 0
		}
		total = st.Blocks * uint64(st.Bsize)
		avail := st.Bavail * uint64(st.Bsize)
		if total > avail {
			used = total - avail
		}
		pct = int(math.Round(float64(used*100) / float64(total)))
		return
	}

	rUsed, rTot, rPct := statFS("/")
	bUsed, bTot, bPct := statFS("/boot")

	nvmeTemp := "N/A"
	hwmons, _ := filepath.Glob("/sys/class/hwmon/hwmon*")
	for _, hw := range hwmons {
		if readStr(hw+"/name") == "nvme" {
			if t, ok := readInt64(hw + "/temp1_input"); ok {
				nvmeTemp = fmt.Sprintf("%d°C", t/1000)
				break
			}
		}
	}

	var rSect, wSect int64
	for _, line := range strings.Split(readStr("/proc/diskstats"), "\n") {
		f := strings.Fields(line)
		if len(f) >= 10 && (f[2] == "nvme0n1" || f[2] == "sda" || f[2] == "vda") {
			rSect, _ = strconv.ParseInt(f[5], 10, 64)
			wSect, _ = strconv.ParseInt(f[9], 10, 64)
			break
		}
	}
	now := time.Now().UnixNano()
	sf := "/tmp/waybar_disk_prev.json"
	var prev struct {
		R int64 `json:"r"`
		W int64 `json:"w"`
		T int64 `json:"t"`
	}
	if b, err := os.ReadFile(sf); err == nil {
		_ = json.Unmarshal(b, &prev)
	}
	if b, err := json.Marshal(struct {
		R int64 `json:"r"`
		W int64 `json:"w"`
		T int64 `json:"t"`
	}{rSect, wSect, now}); err == nil {
		_ = os.WriteFile(sf, b, 0644)
	}
	rRate, wRate := "0.0M/s", "0.0M/s"
	if prev.T > 0 && now > prev.T && rSect >= prev.R && wSect >= prev.W {
		dt := float64(now-prev.T) / 1e9
		rRate = fmt.Sprintf("%.1fM/s", (float64(rSect-prev.R)*512.0/1048576.0)/dt)
		wRate = fmt.Sprintf("%.1fM/s", (float64(wSect-prev.W)*512.0/1048576.0)/dt)
	}

	dBytes := dirBytesCached()
	dirRow := func(label, col string, bytes uint64) string {
		if bytes == 0 {
			return fmt.Sprintf(`<span color="%s">%-5s</span> %s <span color="#a9b1d6">  …  …</span>`,
				col, label, makeBar(0, 11, col))
		}
		pct := 0
		if rTot > 0 {
			pct = int(math.Round(float64(bytes*100) / float64(rTot)))
		}
		return fmt.Sprintf(`<span color="%s">%-5s</span> %s <span color="#cfc9c2">%02d%% %s</span>`,
			col, label, makeBar(pct, 11, col), pct, fmtBytesShort(bytes))
	}
	gens, _ := filepath.Glob("/nix/var/nix/profiles/system-*-link")
	rows := []string{
		fmt.Sprintf(`<span color="#7dcfff">%-5s</span> %s <span color="%s">%02d%%</span> <span color="#cfc9c2">%s/%s</span>`,
			"Root", makeBar(rPct, 11, diskColor(rPct)), diskColor(rPct), rPct, fmtBytesShort(rUsed), fmtBytesShort(rTot)),
		fmt.Sprintf(`<span color="#bb9af7">%-5s</span> %s <span color="%s">%02d%%</span> <span color="#cfc9c2">%s/%s</span>`,
			"Boot", makeBar(bPct, 11, diskColor(bPct)), diskColor(bPct), bPct, fmtBytesShort(bUsed), fmtBytesShort(bTot)),
		dirRow("Home", "#7aa2f7", dBytes["Home"]),
		dirRow("Store", "#e0af68", func() uint64 {
			h, c := dBytes["Home"], dBytes["Cache"]
			if (h > 0 || c > 0) && rUsed > h+c {
				return rUsed - h - c
			}
			return 0
		}()),
		dirRow("Cache", "#9ece6a", dBytes["Cache"]),
		sep(35),
		fmt.Sprintf(`<span color="#a9b1d6">Read </span> <span color="#9ece6a">%-9s</span> <span color="#414868">│</span> <span color="#a9b1d6">Temp</span> <span color="#bb9af7">%s</span>`,
			rRate, nvmeTemp),
		fmt.Sprintf(`<span color="#a9b1d6">Write</span> <span color="#e0af68">%-9s</span> <span color="#414868">│</span> <span color="#a9b1d6">Gens</span> <span color="#cfc9c2">%d</span>`,
			wRate, len(gens)),
	}
	cls := "normal"
	if rPct >= 85 {
		cls = "critical"
	} else if rPct >= 75 {
		cls = "warning"
	}
	emit(fmt.Sprintf("󰋊 %02d", rPct), "<tt>"+strings.Join(rows, "\n")+"</tt>", cls)
}

func runLang() {
	short, full, comp := "us", "English (US)", "sway"
	if os.Getenv("NIRI_SOCKET") != "" {
		comp = "niri"
		out := runCmd("niri", "msg", "-j", "keyboard-layouts")
		var res struct {
			Names      []string `json:"names"`
			CurrentIdx int      `json:"current_idx"`
		}
		if json.Unmarshal([]byte(out), &res) == nil && res.CurrentIdx >= 0 && res.CurrentIdx < len(res.Names) {
			full = res.Names[res.CurrentIdx]
		}
	} else {
		out := runCmd("swaymsg", "-t", "get_inputs", "-r")
		var inputs []struct {
			Type            string `json:"type"`
			XkbActiveLayout string `json:"xkb_active_layout_name"`
		}
		if json.Unmarshal([]byte(out), &inputs) == nil {
			for _, in := range inputs {
				if in.Type == "keyboard" && in.XkbActiveLayout != "" {
					full = in.XkbActiveLayout
					break
				}
			}
		}
	}
	low := strings.ToLower(full)
	if strings.Contains(low, "russian") || strings.Contains(low, "рус") {
		short = "ru"
	} else if len(low) >= 2 {
		short = low[:2]
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(Output{
		Text:    short,
		Tooltip: fmt.Sprintf("<b>Layout (%s):</b> %s\n<i>Click to switch</i>", comp, html.EscapeString(full)),
		Class:   short,
	})
}

func toggleLang() {
	if os.Getenv("NIRI_SOCKET") != "" {
		_ = exec.Command("niri", "msg", "action", "switch-layout", "next").Run()
	} else {
		_ = exec.Command("swaymsg", "input", "type:keyboard", "xkb_switch_layout", "next").Run()
	}
	_ = exec.Command("pkill", "-RTMIN+11", "-x", ".waybar-wrapped").Run()
}

func runBuild() {
	var active []string
	comms, _ := filepath.Glob("/proc/[0-9]*/comm")
	for _, cp := range comms {
		comm := readStr(cp)
		pid := filepath.Base(filepath.Dir(cp))
		rawCmd, err := os.ReadFile(filepath.Dir(cp) + "/cmdline")
		if err != nil || len(rawCmd) == 0 {
			continue
		}
		args := strings.Fields(strings.ReplaceAll(string(rawCmd), "\x00", " "))
		cmdStr := strings.Join(args, " ")

		matched := false
		switch comm {
		case "nh", "nixos-rebuild", "nix-build", "nix-shell", "nix-collect-garbage", "nix-store":
			matched = true
		case "nix":
			for _, sub := range []string{" build", " develop", " shell", " eval", " store", " flake", " copy"} {
				if strings.Contains(cmdStr, sub) {
					matched = true
					break
				}
			}
		case "flatpak":
			for _, sub := range []string{" update", " install", " uninstall"} {
				if strings.Contains(cmdStr, sub) {
					matched = true
					break
				}
			}
		}
		if matched {
			active = append(active, fmt.Sprintf("<span color='#a9b1d6'>[%s]</span> %s", pid, html.EscapeString(truncStr(cmdStr, 46))))
		}
	}
	if len(active) > 0 {
		tip := "<b>Active Nix / System tasks:</b>\n" + strings.Join(active, "\n") + "\n\n<i>LMB: nix-daemon log • RMB: nh clean</i>"
		emit("NIX", tip, "building")
		return
	}
	emit("", "", "idle")
}
func runRec() {
	if exec.Command("pgrep", "-x", "wf-recorder").Run() == nil {
		emit("● REC", "<b>Screen recording active</b>\n<i>Click to stop</i>", "recording")
		return
	}
	emit("", "", "idle")
}

func runSys() {
	aiActive := exec.Command("systemctl", "--user", "is-active", "-q", "llama-server").Run() == nil
	_, genErr := os.Stat("/tmp/llama_generating")
	aiGen := aiActive && genErr == nil
	if aiActive && !aiGen {
		c := http.Client{Timeout: 100 * time.Millisecond}
		if resp, err := c.Get("http://" + "127.0.0.1" + ":8080/slots"); err == nil {
			var slots []struct {
				IsProcessing bool `json:"is_processing"`
			}
			if json.NewDecoder(resp.Body).Decode(&slots) == nil {
				for _, s := range slots {
					if s.IsProcessing {
						aiGen = true
						break
					}
				}
			}
			resp.Body.Close()
		}
	}

	uFile := "/tmp/waybar_sys_units.json"
	var uCache struct {
		Ts int64 `json:"ts"`
		N  int   `json:"n"`
	}
	if b, err := os.ReadFile(uFile); err == nil {
		_ = json.Unmarshal(b, &uCache)
	}
	if time.Now().Unix()-uCache.Ts >= 10 {
		sysF := len(strings.Fields(runCmd("systemctl", "--failed", "--no-legend", "--plain"))) / 5
		usrF := len(strings.Fields(runCmd("systemctl", "--user", "--failed", "--no-legend", "--plain"))) / 5
		uCache.Ts = time.Now().Unix()
		uCache.N = sysF + usrF
		if b, err := json.Marshal(uCache); err == nil {
			_ = os.WriteFile(uFile, b, 0644)
		}
	}
	totalFailed := uCache.N

	class := "inactive"
	aiState := "<span color='#a9b1d6'>stopped (on-demand)</span>"
	if aiGen {
		class = "generating"
		aiState = "<span color='#bb9af7'>generating tokens…</span>"
	} else if aiActive {
		class = "active"
		aiState = "<span color='#7dcfff'>running in RAM</span>"
	}
	if totalFailed > 0 {
		class = "critical"
	}

	unitLine := fmt.Sprintf("<span color='#9ece6a'>0 failed units</span>")
	if totalFailed > 0 {
		unitLine = fmt.Sprintf("<span color='#f7768e'>%d failed units</span>", totalFailed)
	}

	tip := fmt.Sprintf("<b>Local AI (llama-server):</b> %s\n<b>Systemd:</b> %s\n<i>LMB: toggle AI • RMB: systemctl-tui</i>", aiState, unitLine)

	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(Output{
		Text:    "❄",
		Tooltip: tip,
		Class:   class,
	})
}

func runLangWatch() {
	runLang()
	if os.Getenv("NIRI_SOCKET") != "" {
		cmd := exec.Command("niri", "msg", "event-stream")
		stdout, err := cmd.StdoutPipe()
		if err == nil && cmd.Start() == nil {
			sc := bufio.NewScanner(stdout)
			for sc.Scan() {
				if strings.Contains(sc.Text(), "KeyboardLayoutSwitched") {
					runLang()
				}
			}
		}
		return
	}
	sock := os.Getenv("SWAYSOCK")
	if sock == "" {
		return
	}
	for {
		conn, err := net.Dial("unix", sock)
		if err != nil {
			time.Sleep(time.Second)
			continue
		}
		payload := []byte(`["input"]`)
		hdr := make([]byte, 14)
		copy(hdr[:6], "i3-ipc")
		binary.LittleEndian.PutUint32(hdr[6:10], uint32(len(payload)))
		binary.LittleEndian.PutUint32(hdr[10:14], 2) // SUBSCRIBE
		_, _ = conn.Write(append(hdr, payload...))
		for {
			h := make([]byte, 14)
			if _, err := conn.Read(h); err != nil {
				break
			}
			sz := binary.LittleEndian.Uint32(h[6:10])
			evType := binary.LittleEndian.Uint32(h[10:14])
			body := make([]byte, sz)
			var readTot uint32
			for readTot < sz {
				n, err := conn.Read(body[readTot:])
				if err != nil {
					break
				}
				readTot += uint32(n)
			}
			if evType == 0x80000015 && strings.Contains(string(body), "xkb_layout") {
				runLang()
			}
		}
		conn.Close()
		time.Sleep(500 * time.Millisecond)
	}
}

func runAudioWatch() {
	runAudio()
	for {
		cmd := exec.Command("pactl", "subscribe")
		stdout, err := cmd.StdoutPipe()
		if err != nil || cmd.Start() != nil {
			time.Sleep(time.Second)
			continue
		}
		sc := bufio.NewScanner(stdout)
		var lastEmit time.Time
		for sc.Scan() {
			line := sc.Text()
			if strings.Contains(line, "on sink") || strings.Contains(line, "on source") || strings.Contains(line, "on server") {
				if time.Since(lastEmit) >= 40*time.Millisecond {
					runAudio()
					lastEmit = time.Now()
				}
			}
		}
		_ = cmd.Wait()
		time.Sleep(500 * time.Millisecond)
	}
}


func main() {
	if len(os.Args) < 2 {
		os.Exit(1)
	}
	switch os.Args[1] {
	case "cpu":
		runCPU()
	case "mem":
		runMem()
	case "bat":
		runBat()
	case "bat-watch":
		runBat()
		go func() {
			for range time.Tick(15 * time.Second) {
				runBat()
			}
		}()
		cmd := exec.Command("udevadm", "monitor", "--kernel", "--subsystem-match=power_supply")
		cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
		if stdout, err := cmd.StdoutPipe(); err == nil && cmd.Start() == nil {
			buf := make([]byte, 4096)
			var timer *time.Timer
			for {
				n, err := stdout.Read(buf)
				if n > 0 {
					if timer != nil {
						timer.Stop()
					}
					timer = time.AfterFunc(200*time.Millisecond, runBat)
				}
				if err != nil {
					break
				}
			}
		}
	case "net":
		runNet()
	case "net-watch":
		runNet()
		go func() {
			for range time.Tick(30 * time.Second) {
				runNet()
			}
		}()
		cmd := exec.Command("ip", "monitor", "link", "address", "route")
		cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
		if stdout, err := cmd.StdoutPipe(); err == nil && cmd.Start() == nil {
			buf := make([]byte, 4096)
			var timer *time.Timer
			for {
				n, err := stdout.Read(buf)
				if n > 0 {
					if timer != nil {
						timer.Stop()
					}
					timer = time.AfterFunc(300*time.Millisecond, runNet)
				}
				if err != nil {
					break
				}
			}
		}
	case "audio":
		runAudio()
	case "disk":
		runDisk()
	case "disk-scan":
		scanDirsBg()
	case "sys":
		runSys()
	case "lang":
		runLang()
	case "lang-watch":
		runLangWatch()
	case "audio-watch":
		runAudioWatch()
	case "lang-next":
		toggleLang()
	case "rec":
		runRec()
	case "build":
		runBuild()
	}
}

```

## `nixos/modules/desktop/wayland.nix`
```nix
{ pkgs, lib, ... }:

{
  services.xserver.xkb.layout = "us";
  environment.variables = {
    EDITOR = "nvim";
    XCURSOR_PATH = lib.mkForce [
      "$HOME/.icons"
      "$HOME/.local/share/icons"
      "/run/current-system/sw/share/icons"
    ];
  };
  environment.sessionVariables = {
    XCURSOR_THEME = "Bibata-Modern-Classic";
    XCURSOR_SIZE = "24";
    PATH = [ "$HOME/.cargo/bin" ];
  };
  xdg.portal = {
    enable = true;
    wlr.enable = true;
    extraPortals = [
      pkgs.xdg-desktop-portal-gtk
      pkgs.xdg-desktop-portal-gnome
    ];
    config.common.default = "*";
  };
  programs = {
    sway = {
      enable = true;
      wrapperFeatures.gtk = true;
    };
    niri.enable = true;
    hyprland = {
      enable = true;
      xwayland.enable = true;
    };
    dconf = {
      enable = true;
      profiles.user.databases = [
        {
          settings."org/gnome/desktop/interface" = {
            color-scheme = "prefer-dark";
            gtk-theme = "Tokyonight-Dark";
            icon-theme = "Papirus-Dark";
            cursor-theme = "Bibata-Modern-Classic";
          };
        }
      ];
    };
    seahorse.enable = true;
  };
  environment.systemPackages = [
    (pkgs.runCommand "waybar-widgets" { nativeBuildInputs = [ pkgs.go ]; } ''
      mkdir -p $out/bin
      CGO_ENABLED=0 GOCACHE=/tmp go build -o $out/bin/waybar-widgets ${./scripts/waybar-widgets.go}
    '')
  ];
  security.polkit.enable = true;
  services = {
    gnome.gnome-keyring.enable = true;
    gnome.gcr-ssh-agent.enable = false;
    dbus.enable = true;
    udisks2.enable = true;
    gvfs.enable = true;
    getty.autologinUser = "user";
  };
  systemd.user.services.udiskie = {
    description = "udiskie automounter";
    wantedBy = [
      "graphical-session.target"
      "default.target"
    ];
    serviceConfig.ExecStart = "${pkgs.udiskie}/bin/udiskie";
  };

  systemd.user.services.polkit-gnome-authentication-agent-1 = {
    description = "polkit-gnome-authentication-agent-1";
    wantedBy = [
      "graphical-session.target"
      "default.target"
    ];
    wants = [ "graphical-session.target" ];
    after = [ "graphical-session.target" ];
    serviceConfig = {
      Type = "simple";
      ExecStart = "${pkgs.polkit_gnome}/libexec/polkit-gnome-authentication-agent-1";
      Restart = "on-failure";
      RestartSec = 1;
      TimeoutStopSec = 10;
    };
  };
  security.pam.services.login.enableGnomeKeyring = true;
}

```

## `nixos/modules/packages/cli.nix`
```nix
{ pkgs, ... }:

{
  environment.systemPackages = with pkgs; [
    nix-your-shell
    moreutils
    fd
    jq
    glow
    ipcalc
    zsh-fzf-tab
    wget
    inetutils
    curlie
    gping
    doggo
    tealdeer
    tldr
    iotop-c
    iotop
    xh
    vim
    dnsutils
    chafa
    libsixel
    file
    yazi
    poppler
    fontconfig
    imagemagick
    viu
    ncurses
    xdg-utils
    ncdu
    tmux
    screen
    byobu
    zellij
    yt-dlp
    sshuttle
    nix-search-cli
    fastfetch
    fetch
    dmidecode
    lm_sensors
    viddy
    btop
    bottom
    unzip
    p7zip
    ouch
    openvpn
    wireguard-tools
    tree
    glib
    git
    tig
    delta
    broot
    ranger
    android-tools
    scrcpy
    udiskie
    speedtest-cli
    socat
    sshpass
    translate-shell
    espeak-ng
    nh
    navi
    systemctl-tui
    bluetui
    bluetuith
    nvd
    nix-output-monitor
    nix-tree
    bat
    pv
    eza
    ripgrep
    nerdfetch
    termdown
    terminaltexteffects
    (runCommand "wtf-only" { } ''
      mkdir -p $out/bin $out/share
      cp -d ${bsdgames}/bin/wtf $out/bin/
      cp -rd ${bsdgames}/share/misc $out/share/
    '')
  ];
}

```

## `nixos/modules/packages/dev.nix`
```nix
{ pkgs, ... }:

{
  environment.systemPackages = with pkgs; [
    zed-editor
    nixd
    nixfmt
    shfmt
    yamlfmt
    rustc
    cargo
    go
    gcc
    gnumake
    pkg-config
    linuxHeaders
    lazygit
    gitleaks
    (python312.withPackages (ps: [ ps.pillow ]))
  ];
}

```

## `nixos/modules/packages/gui.nix`
```nix
{ pkgs, inputs, ... }:

{
  services.flatpak.enable = true;

  environment.systemPackages = with pkgs; [
    waybar
    # Терминалы, браузеры и лаунчеры
    foot
    foot.terminfo
    alacritty
    alacritty.terminfo
    wezterm
    qutebrowser
    firefox
    vivaldi
    google-chrome
    tor-browser
    rofi
    fuzzel

    # Утилиты Wayland / X11, скриншоты и буфер обмена
    wev
    wl-clipboard
    wlroots
    grim
    satty
    slurp
    ksnip
    copyq
    clipse
    cliphist
    clipman
    flameshot
    swaynotificationcenter
    libnotify
    autotiling-rs
    swaybg
    waypipe
    wtype
    xwayland-satellite
    brightnessctl
    nwg-look
    nwg-displays
    # Графика, медиа, CAD, GIS и звук
    feh
    sxiv
    swayimg
    imv
    graphicsmagick
    ffmpegthumbnailer
    ffmpeg
    (mpv.override {
      scripts = [
        mpvScripts.uosc
        mpvScripts.thumbfast
      ];
    })
    mpvpaper
    telegram-desktop
    qbittorrent
    (thunar.override { thunarPlugins = [ thunar-archive-plugin ]; })
    tumbler
    zathura
    mousepad
    filezilla
    vesktop
    qgis
    freecad
    xaos
    lue
    gaiasky
    moonlight-qt
    freerdp
    remmina
    qtractor
    qjackctl
    calf
    swh_lv2
    (pkgs.wrapOBS {
      plugins = with pkgs.obs-studio-plugins; [
        obs-pipewire-audio-capture
        obs-vkcapture
        obs-vaapi
      ];
    })

    # Курсоры и диагностика железа/GPU
    bibata-cursors
    (papirus-icon-theme.override { color = "violet"; })
    tokyonight-gtk-theme
    phinger-cursors
    clinfo
    vulkan-tools
    stress-ng

    # Кастомные флейк-пакеты
    inputs.vortix.packages.${pkgs.stdenv.hostPlatform.system}.default
    inputs.stream-tube.packages.${pkgs.stdenv.hostPlatform.system}.default
    kodi-wayland
  ];
}

```

## `nixos/modules/programs/ai.nix`
```nix
{ config, lib, pkgs, ... }:

let
  cfg = config.mySystem.ai;
  homeDir = config.users.users.${config.mySystem.user}.home;
  baseUrl = "http://localhost:${toString cfg.port}";
  envFile = "${homeDir}/.config/llama-models.env";
in
{
  options.mySystem.ai = {
    enable = lib.mkEnableOption "Local LLM stack (llama-server, Zsh helpers, CodeCompanion)";
    modelPath = lib.mkOption {
      type = lib.types.str;
      default = "${homeDir}/.local/share/llama-models/qwen2.5-coder-3b-instruct-q4_k_m.gguf";
      description = "Path to GGUF model file";
    };
    port = lib.mkOption {
      type = lib.types.port;
      default = 8080;
    };
    threads = lib.mkOption {
      type = lib.types.int;
      default = 4;
      description = "Number of CPU threads for llama-server";
    };
    contextSize = lib.mkOption {
      type = lib.types.int;
      default = 8192;
      description = "Context window size in tokens";
    };
    gpuAccel = lib.mkOption {
      type = lib.types.bool;
      default = false;
      description = "Enable Vulkan GPU offload (-ngl 99) for llama.cpp";
    };
  };

  config = lib.mkIf cfg.enable {
    nixpkgs.overlays = lib.mkIf cfg.gpuAccel [
      (final: prev: {
        llama-cpp = prev.llama-cpp.override { vulkanSupport = true; };
      })
    ];
    environment.systemPackages = with pkgs; [
      (pkgs.runCommand "pack-cli" { } ''
        mkdir -p $out/bin $out/share/man/man1
        cat << 'EOF' > $out/bin/pack
#!/usr/bin/env bash
exec /home/user/ai/pack.sh "$@"
EOF
        chmod +x $out/bin/pack

        cat << 'EOF' > $out/share/man/man1/pack.1
.TH PACK 1 "December 2026" "context-forge" "User Commands"
.SH NAME
pack \- deterministic LLM context bundler, token guard & KPI tracker
.SH SYNOPSIS
.B pack
.RI [ DIR ]
.RI [ SKILLS... ]
.RI [ OPTIONS ]
.SH DESCRIPTION
.B pack
collects project metadata, git history,
.IR AGENTS.md ,
skills, and selected source files into
.I CONTEXT_BUNDLE.md
with automatic token budget protection, secret scanning
.RB ( gitleaks ),
and cloud upload.
.SH COMMON WORKFLOWS
.TP
.B pack . -u
Bundle current directory (using local
.I .aipack
if present) and upload to dpaste.com / paste.rs, copying the raw .txt URL to clipboard.
.TP
.B pack . -F -u -f FILE1 -f FILE2 -t "Task"
Force full file inclusion (bypassing the 12k token Manifest guard) for a targeted context slice.
.TP
.B pack -i
Launch interactive curses TUI to pick files, directories, skills, and task description.
.TP
.B pack --stats
Show bundle KPI metrics (token savings, mode distribution, hot files) and optimization hints.
.TP
.B pack -S
Upload KPI summary and last 60 runs from
.I ~/ai/bundle-metrics.jsonl
for LLM audit.
.TP
.B sys-snap && pack . -F -u -f ~/.dotfiles/docs/runtime-thin-dump.md -t "Network debug"
Capture live runtime state (interfaces, routes, services, thermals) and attach it for network/P2P troubleshooting.
.TP
.B pack . -F -u -x "ip -br a" -x "ip r"
Execute one or more shell commands in place and embed their output directly into the bundle.
.TP
.B pack . -F -u -f ~/ai/ECOSYSTEM.md -f target.nix -t "Cross-repo architecture"
Include the global ecosystem topology map
.RI ( ~/ai/ECOSYSTEM.md )
for multi-project architectural decisions.
.SH OPTIONS
.TP
.BI "-d, --dir " DIR
Target project directory (can also be passed as the first positional argument).
.TP
.BI "-f, --file " PATH
Include specific file or directory (repeatable).
.TP
.BI "-x, --exec " CMD
Run shell command in target directory and attach stdout/stderr to the bundle (repeatable).
.TP
.BI "-t, --task " TEXT
Set the active task description at the bottom of the bundle.
.TP
.B -u, --upload
Upload resulting bundle to dpaste.com (fallback: paste.rs) and copy URL via wl-copy.
.TP
.B -F, --force
Bypass the token threshold and include full file contents instead of switching to Manifest mode.
.TP
.BI "--max-tokens " N
Token budget threshold before auto-switching to Compact Manifest + Prompt mode (default: 12000).
.TP
.B -c, --clip
Copy raw bundle markdown directly to system clipboard.
.TP
.B -n, --no-snap
Skip directory listing, git log, and sibling projects snapshot.
.TP
.B -i, --interactive
Open interactive TUI selector.
.TP
.B --stats
Print local KPI statistics from
.IR ~/ai/bundle-metrics.jsonl .
.TP
.B -S, --stats-upload
Upload KPI report and raw telemetry for LLM review.
.SH FILES
.TP
.I .aipack
Per-project defaults:
.BR SKILLS=(...) ,
.BR EXTRA_FILES=(...) ,
.BR IGNORE_PATTERNS=(...) .
.TP
.I ~/ai/bundle-metrics.jsonl
Append-only telemetry log for KPI tracking.
.SH SEE ALSO
.BR ctx-slice (1),
.BR aif (1)
EOF
      '')
      llama-cpp
      jq
      aichat
    ];

    systemd.user.services.llama-server = {
      description = "Local llama.cpp server";
      serviceConfig = {
        Environment = [ "LLAMA_MODEL=${cfg.modelPath}" ];
        EnvironmentFile = [ "-${envFile}" ];
        ExecStart = "${pkgs.llama-cpp}/bin/llama-server -m \${LLAMA_MODEL} --host 127.0.0.1 --port ${toString cfg.port} -c ${toString cfg.contextSize} -t ${toString cfg.threads} ${lib.optionalString cfg.gpuAccel "-ngl 99"} -np 1 -fa on -ctk q8_0 -ctv q8_0";
        Restart = "on-failure";
        RestartSec = 5;
      };
    };

    programs.zsh.interactiveShellInit = ''
      # Local AI helpers (llama-server :${toString cfg.port})
      _ai_ensure_running() {
        if ! systemctl --user is-active -q llama-server; then
          systemctl --user start llama-server && pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true
          for _ in {1..150}; do
            curl -sf "${baseUrl}/health" >/dev/null 2>&1 && return 0
            sleep 0.1
          done
        fi
      }

      _ai_query() {
        local sys_prompt="$1"
        local user_content="$2"
        local temp="''${3:-0.2}"
        local max_chars=$(( ${toString cfg.contextSize} * 11 / 4 ))
        if [ "''${#user_content}" -gt "$max_chars" ]; then
          printf "\033[33m[warn: input truncated from %d to %d chars to fit ${toString cfg.contextSize} context]\033[0m\n" "''${#user_content}" "$max_chars" >&2
          user_content="''${user_content:0:$max_chars}"
        fi
        touch /tmp/llama_generating
        _ai_ensure_running
        pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true
        trap 'rm -f /tmp/llama_generating; pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true; trap - INT; return 130' INT
        jq -n --arg sys "$sys_prompt" --arg usr "$user_content" --argjson t "$temp" \
          '{messages: [{role: "system", content: $sys}, {role: "user", content: $usr}], temperature: $t, max_tokens: 1024, repeat_penalty: 1.15, frequency_penalty: 0.3, stream: true}' |
          curl -sN "${baseUrl}/v1/chat/completions" -H "Content-Type: application/json" -d @- |
          sed -u -n 's/^data: //p' |
          jq -Rrj --unbuffered 'select(. != "[DONE]") | fromjson? | .choices[0].delta.content // empty' 2>/dev/null
        echo ""
        trap - INT
        rm -f /tmp/llama_generating
        pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true
      }

      ai() {
        local pipe_data=""
        [ ! -t 0 ] && pipe_data=$(cat)

        local role="default"
        local temp="0.3"
        local prompts_dir="$HOME/.dotfiles/docs/prompts"
        local context_file="$HOME/.dotfiles/docs/context.md"

        case "$1" in
          -n|--nix)  role="nix";  temp="0.2"; shift ;;
          -s|--sum)  role="sum";  temp="0.2"; shift ;;
          -g|--git)  role="git";  temp="0.1"; shift ;;
          -c|--code) role="code"; temp="0.2"; shift ;;
          -p|--pick)
            shift
            if [ -d "$prompts_dir" ]; then
              local picked
              picked=$(ls -1 "$prompts_dir" | sed 's/\.md$//' | fzf --height=30% --reverse --prompt="AI Role > " --preview "bat --color=always $prompts_dir/{}.md 2>/dev/null || cat $prompts_dir/{}.md")
              [ -z "$picked" ] && return 1
              role="$picked"
            fi
            ;;
          -h|--help)
            echo "Usage: ai [-n|--nix] [-s|--sum] [-g|--git] [-c|--code] [-p|--pick] [prompt]"
            return 0
            ;;
        esac

        local prompt="$*"
        if [ -z "$pipe_data" ] && [ -z "$prompt" ]; then
          if [ -t 0 ] && [ -d "$prompts_dir" ]; then
            local picked
            picked=$(ls -1 "$prompts_dir" | sed 's/\.md$//' | fzf --height=30% --reverse --prompt="AI Role > " --preview "bat --color=always $prompts_dir/{}.md 2>/dev/null || cat $prompts_dir/{}.md")
            [ -z "$picked" ] && return 1
            role="$picked"
            vared -p "[$role] > " -c prompt
            [ -z "$prompt" ] && return 1
          else
            return 1
          fi
        fi

        local sys_prompt=""
        if [ -f "$prompts_dir/$role.md" ]; then
          sys_prompt=$(cat "$prompts_dir/$role.md")
        else
          sys_prompt="You are a helpful, concise technical assistant."
        fi

        if [ "$role" = "nix" ] && [ -f "$context_file" ]; then
          sys_prompt="$(printf "%s

--- SYSTEM CONTEXT ---
%s" "$sys_prompt" "$(cat "$context_file")")"
        fi

        local full="$prompt"
        [ -n "$pipe_data" ] && full="$(printf "%s

%s" "$prompt" "$pipe_data")"

        _ai_query "$sys_prompt" "$full" "$temp"
      }

      alias ais='ai -s'
      alias ain='ai -n'
      alias aig='ai -g'
      alias aic='ai -c'
      alias aip='ai -p'
      chat() {
        _ai_ensure_running
        command aichat "$@"
      }
      alias ai-on='systemctl --user start llama-server && pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true'
      alias ai-off='systemctl --user stop llama-server && pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true'

      ctx-slice() {
        local root="$HOME/.dotfiles"
        local out="# CONTEXT SLICE\n\n## AGENTS.md\n$(cat "$root/AGENTS.md")\n"
        local f path
        for f in "$@"; do
          path="$f"
          [ ! -f "$path" ] && path="$root/$f"
          if [ -f "$path" ]; then
            out="$out\n## FILE: $f\n$(cat "$path")\n"
          else
            echo "warn: file not found: $f" >&2
          fi
        done
        printf "%b" "$out" | wl-copy
        echo "Copied AGENTS.md + $# file(s) to clipboard."
      }

      aif() {
        local log_file="/tmp/nix-build-fail.log"
        if nh os build -H "$(hostname)" 2>"$log_file"; then
          echo "Build succeeded — nothing to fix."
          return 0
        fi
        local trace=$(tail -n 45 "$log_file")
        local diff=$(git -C "$HOME/.dotfiles" diff -U2 | head -n 80)
        printf "Build error trace:\n%s\n\nRecent git diff:\n%s" "$trace" "$diff" |
          ai -n "Diagnose this NixOS/Lix build error and provide a minimal fix."
      }

      ai-model() {
        local models_dir="$HOME/.local/share/llama-models"
        local env_file="${envFile}"
        local picked=""

        if [ -n "$1" ]; then
          if [ -f "$1" ]; then
            picked=$(realpath "$1")
          elif [ -f "$models_dir/$1" ]; then
            picked="$models_dir/$1"
          else
            picked=$(find "$models_dir" -maxdepth 1 -name "*$1*.gguf" 2>/dev/null | head -n 1)
          fi
        else
          local cur="none"
          [ -f "$env_file" ] && cur=$(basename "$(cut -d= -f2- "$env_file")")
          picked=$(find "$models_dir" -maxdepth 1 -name "*.gguf" -printf "%f\n" 2>/dev/null | sort |
            fzf --height=35% --reverse --prompt="Model (current: $cur) > " \
              --preview-window="down:3:wrap" \
              --preview 'case "{}" in
                *gemma-3-4b*)        echo "Gemma 3 4B (~2.5G) — живой слог, письма, объяснения, общие темы" ;;
                *Phi-4-mini*)        echo "Phi-4 Mini (~2.5G) — строгие краткие ответы без воды, логика" ;;
                *coder-3b*)          echo "Qwen2.5 Coder 3B (~1.9G) — мгновенный отклик, лёгкие CLI-задачи" ;;
                *coder-7b*)          echo "Qwen2.5 Coder 7B (~4.7G) — NixOS, Bash, Go, Python, код-ревью (ain/aic)" ;;
                *Qwen3-4B*)          echo "Qwen3 4B (~2.6G) — быстрая универсальная модель, экономит RAM" ;;
                *Qwen3-8B*)          echo "Qwen3 8B (~5.0G) — глубокая логика и сложные темы (есть /think)" ;;
                *)                   ls -lh "$HOME/.local/share/llama-models/{}" | awk "{print \$5, \$9}" ;;
              esac')
          [ -n "$picked" ] && picked="$models_dir/$picked"
        fi

        [ -z "$picked" ] || [ ! -f "$picked" ] && echo "Model not found" >&2 && return 1
        printf "LLAMA_MODEL=%s\n" "$picked" > "$env_file"
        echo "Active model -> $(basename "$picked")"
        if systemctl --user is-active -q llama-server; then
          systemctl --user restart llama-server
          pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true
        fi
      }

      _ai_cmd_widget() {
        [ -z "$BUFFER" ] && return
        local prompt="$BUFFER"
        local phrases=(
          "thinking hard..."
          "cooking up a command..."
          "parsing flags..."
          "brewing bash magic..."
          "consulting the man pages..."
          "wiring pipes..."
          "crunching tokens..."
        )
        BUFFER="# ''${phrases[$((RANDOM % ''${#phrases[@]} + 1))]}"
        zle -R
        _ai_ensure_running
        local cmd=$(jq -n --arg content "$prompt" '{messages: [{role: "system", content: "Return ONLY a single valid Linux Zsh command. No markdown code blocks, no backticks, no explanations."}, {role: "user", content: $content}], temperature: 0.1}' |
          curl -s "${baseUrl}/v1/chat/completions" -H "Content-Type: application/json" -d @- |
          jq -r '.choices[0].message.content // empty | gsub("`"; "")' |
          sed -E 's/^[[:space:]]+//; s/[[:space:]]+$//' |
          head -n 1)
        rm -f /tmp/llama_generating
        pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true
        if [ -n "$cmd" ]; then
          BUFFER="$cmd"
          CURSOR=''${#BUFFER}
        else
          BUFFER="$prompt"
        fi
        zle redisplay
      }
      zle -N _ai_cmd_widget
      bindkey '^A' _ai_cmd_widget
      _ai_bind() { bindkey '^A' _ai_cmd_widget; }
      precmd_functions+=(_ai_bind)
    '';

    programs.nixvim = {
      plugins.codecompanion = {
        enable = true;
        settings = {
          adapters = {
            http = {
              llama = {
                __raw = ''
                  function()
                    return require("codecompanion.adapters").extend("openai_compatible", {
                      env = {
                        url = "${baseUrl}",
                        api_key = "sk-local",
                        chat_url = "/v1/chat/completions",
                      },
                      schema = {
                        model = { default = "local-model" },
                      },
                    })
                  end
                '';
              };
            };
          };
          interactions = {
            chat = { adapter = "llama"; };
            inline = { adapter = "llama"; };
          };
        };
      };

      keymaps = [
        {
          mode = [ "n" "v" ];
          key = "<leader>aa";
          action = "<cmd>CodeCompanionChat Toggle<CR>";
          options.desc = "AI: Toggle Chat";
        }
        {
          mode = "v";
          key = "<leader>as";
          action = ":CodeCompanion Summarize the selected text or code concisely<CR>";
          options.desc = "AI: Summarize selection";
        }
        {
          mode = "v";
          key = "<leader>ae";
          action = ":CodeCompanion Explain what this code or config does<CR>";
          options.desc = "AI: Explain selection";
        }
      ];

      autoCmd = [
        {
          event = "User";
          pattern = "CodeCompanionRequestStarted";
          command = "silent !sh -c 'touch /tmp/llama_generating; (systemctl --user is-active -q llama-server || (systemctl --user start llama-server && for i in $(seq 1 150); do curl -sf ${baseUrl}/health >/dev/null 2>&1 && break; sleep 0.1; done)); pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true'";
        }
        {
          event = "User";
          pattern = "CodeCompanionRequestFinished";
          command = "silent !sh -c 'rm -f /tmp/llama_generating; pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true'";
        }
      ];
    };
  };
}

```

## `nixos/modules/programs/kanata/default.nix`
```nix
{ config, lib, ... }:

{
  options.mySystem.kanata = {
    device = lib.mkOption {
      type = lib.types.str;
      default = "/dev/input/by-path/platform-i8042-serio-0-event-kbd";
      description = "Path to the keyboard input device";
    };
    configFile = lib.mkOption {
      type = lib.types.path;
      default = ./kanata.kbd;
      description = "Path to the host-specific kanata.kbd configuration";
    };
  };

  config = {
    services.kanata = {
      enable = true;
      keyboards.keys = {
        devices = [ config.mySystem.kanata.device ];
        configFile = config.mySystem.kanata.configFile;
        extraArgs = [ "-q" ];
      };
    };

    systemd.services."kanata-keys".serviceConfig = {
      Type = lib.mkForce "simple";
      Nice = -10;
    };
  };
}

```

## `nixos/modules/programs/kanata/kanata.kbd`
```kbd
(defcfg
  linux-dev /dev/input/by-path/platform-i8042-serio-0-event-kbd
  ;;danger-enable-cmd yes
  ;;linux-x11-repeat-delay-rate 200,50
)

(defsrc
  esc
  grv  1    2    3    4    5    6    7    8    9    0    -    =    bspc
  tab  q    w    e    r    t    y    u    i    o    p    [    ]    \
  caps a    s    d    f    g    h    j    k    l    ;    '    ret
  lsft z    x    c    v    b    n    m    ,    .    /    rsft
  lctl lmet lalt           spc            ralt cmps rctl
)

(defalias
  esc (tap-hold-release 200 200 esc (layer-toggle extra))
  ;;mod (tap-hold-release 200 200 spc lmet)
  mod (multi f13 (tap-hold-release 200 200 spc lmet))
  ' (multi f13 (tap-hold-release 200 200 ' rctl))
  num (layer-toggle numpad)
  off (layer-switch disabled)
  on  (layer-switch main)
)

(deflayer main
  caps
  grv  1    2    3    4    5    6    7    8    9    0    -    =    bspc
  tab  q    w    e    r    t    y    u    i    o    p    [    ]    \
  @esc a    s    d    f    g    h    j    k    l    ;    @'   ret
  lsft z    x    c    v    b    n    m    ,    .    /    rsft
  lctl @off lalt           @mod           ralt cmps rctl
)

(deflayer extra
  _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    @num _    _    home end  pgup pgdn _    _    _    _
  _    lctl spc  del  bspc _    left down up   rght _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _              lsft           _    _    _
)

(deflayer numpad
  _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    _    _    _    7    8    9    0    _    _    _
  _    _    _    _    bspc _    _    4    5    6    _    _    _
  _    _    _    _    _    _    _    1    2    3    _    _
  _    _    _              lsft           _    _    _
)

(deflayer disabled
  _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _
  _    @on  _              _              _    _    _
)

(deflayer empty
  _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _    _    f    _    _    j    _    _    _    _    _
  _    _    _    _    _    _    _    _    _    _    _    _
  _    _    _              _              _    _    _
)


```

## `nixos/modules/programs/net-lab.nix`
```nix
{
  config,
  pkgs,
  lib,
  ...
}:

let
  cfg = config.mySystem.netLab;
in
{
  options.mySystem.netLab.enable = lib.mkEnableOption "Network lab tools (GNS3, Wireshark)";

  config = lib.mkIf cfg.enable {
    services.gns3-server = {
      enable = true;
      ubridge.enable = true;
      vpcs.enable = true;
    };

    systemd.services.gns3-server.wantedBy = lib.mkForce [ ];

    security.polkit.extraConfig = ''
      polkit.addRule(function(action, subject) {
        if (action.id == "org.freedesktop.systemd1.manage-units" &&
            action.lookup("unit") == "gns3-server.service" &&
            subject.isInGroup("gns3")) {
          return polkit.Result.YES;
        }
      });
    '';

    systemd.services.gns3-server.path = with pkgs; [
      dynamips
      vpcs
      ubridge
    ];

    programs.wireshark = {
      enable = true;
      package = pkgs.wireshark;
    };

    users.users.${config.mySystem.user}.extraGroups = [
      "gns3"
      "ubridge"
      "wireshark"
    ];

    environment.systemPackages = with pkgs; [
      (lib.hiPrio (pkgs.writeShellScriptBin "gns3" ''
        systemctl is-active -q gns3-server.service || systemctl start gns3-server.service
        exec ${pkgs.gns3-gui}/bin/gns3 "$@"
      ''))
      gns3-gui
      vpcs
      dynamips
      tcpdump
      tshark
      termshark
      trippy
      sniffnet
      bandwhich
      iperf3
    ];
  };
}

```

## `nixos/modules/programs/nixvim/default.nix`
```nix
# NixVim entry point: core options, leader key, and colorscheme
{ pkgs, ... }:
{
  imports = [
    ./plugins.nix
    ./lsp.nix
    ./keymaps.nix
  ];

  programs.nixvim = {
    nixpkgs.source = pkgs.path;
    enable = true;
    defaultEditor = true;
    extraPackages = with pkgs; [ ripgrep fd ];
    globals.mapleader = " ";

    opts = {
      number = true;
      relativenumber = true;
      shiftwidth = 2;
      tabstop = 2;
      expandtab = true;
      smartindent = true;
      timeoutlen = 200;
      termguicolors = true;
      clipboard = "unnamedplus";
      scrolloff = 8;
      cursorline = true;
      wrap = false;
      cmdheight = 1;
      laststatus = 3;
      hlsearch = false;
      incsearch = true;
      undofile = true;
    };

    colorschemes.catppuccin = {
      enable = true;
      settings.flavour = "mocha";
    };
  };

}

```

## `nixos/modules/programs/nixvim/keymaps.nix`
```nix
# Custom keybindings and which-key descriptions
{ ... }:
{
  programs.nixvim.keymaps = [
      { mode = "n"; key = "<leader>fb"; action = "<cmd>Telescope buffers<CR>"; options.desc = "Open buffers"; }
      { mode = "n"; key = "<leader>bd"; action = "<cmd>bdelete<CR>"; options.desc = "Close buffer"; }
      { mode = "n"; key = "<C-h>"; action = "<C-w>h"; options.desc = "Window left"; }
      { mode = "n"; key = "<C-j>"; action = "<C-w>j"; options.desc = "Window down"; }
      { mode = "n"; key = "<C-k>"; action = "<C-w>k"; options.desc = "Window up"; }
      { mode = "n"; key = "<C-l>"; action = "<C-w>l"; options.desc = "Window right"; }
      { mode = "n"; key = "gd"; action = "<cmd>lua vim.lsp.buf.definition()<CR>"; options.desc = "Go to definition"; }
      { mode = "n"; key = "K"; action = "<cmd>lua vim.lsp.buf.hover()<CR>"; options.desc = "Symbol documentation"; }
      { mode = "n"; key = "<leader>ca"; action = "<cmd>lua vim.lsp.buf.code_action()<CR>"; options.desc = "Code Action"; }
      { mode = "n"; key = "<leader>cr"; action = "<cmd>lua vim.lsp.buf.rename()<CR>"; options.desc = "Rename symbol"; }
      { mode = "n"; key = "<leader>xx"; action = "<cmd>Trouble diagnostics toggle<CR>"; options.desc = "Diagnostics list (Trouble)"; }
      { mode = "n"; key = "<S-h>"; action = "<cmd>bprevious<CR>"; options.desc = "Previous buffer"; }
      { mode = "n"; key = "<S-l>"; action = "<cmd>bnext<CR>"; options.desc = "Next buffer"; }
      {
        mode = "n";
        key = "<leader>e";
        action = ":Neotree toggle<CR>";
        options.desc = "Toggle file tree";
      }
      {
        mode = "n";
        key = "<leader>ff";
        action = ":Telescope find_files<CR>";
        options.desc = "Find files";
      }
      {
        mode = "n";
        key = "<leader>fg";
        action = ":Telescope live_grep<CR>";
        options.desc = "Live grep";
      }
      {
        mode = "n";
        key = "-";
        action = "<CMD>Oil<CR>";
        options.desc = "Open parent directory in Oil";
      }
      {
        mode = "n";
        key = "[d";
        action = "<cmd>lua vim.diagnostic.goto_prev()<CR>";
        options.desc = "Previous diagnostic";
      }
      {
        mode = "n";
        key = "]d";
        action = "<cmd>lua vim.diagnostic.goto_next()<CR>";
        options.desc = "Next diagnostic";
      }
      {
        mode = "n";
        key = "<leader>gp";
        action = ":Gitsigns preview_hunk<CR>";
        options.desc = "Preview git hunk";
      }
      {
        mode = "n";
        key = "<leader>gr";
        action = ":Gitsigns reset_hunk<CR>";
        options.desc = "Reset git hunk";
      }
      {
        mode = [
          "n"
          "x"
          "o"
        ];
        key = "s";
        action = "<cmd>lua require('flash').jump()<cr>";
        options.desc = "Flash Jump";
      }
      {
        mode = [
          "n"
          "x"
          "o"
        ];
        key = "S";
        action = "<cmd>lua require('flash').treesitter()<cr>";
        options.desc = "Flash Treesitter";
      }

  ];
}

```

## `nixos/modules/programs/nixvim/lsp.nix`
```nix
# Language Server Protocol (LSP) servers configuration
{ ... }:
{
  programs.nixvim.plugins.lsp = {
        enable = true;
        servers = {
          nil_ls.enable = true;
          yamlls.enable = true;
          terraformls.enable = true;
          bashls.enable = true;
          dockerls.enable = true;
          gopls.enable = true;
        };
  };
}

```

## `nixos/modules/programs/nixvim/plugins.nix`
```nix
# Neovim plugins, UI components, and completion settings
{ ... }:
{
  programs.nixvim.plugins = {
      luasnip.enable = true;
      friendly-snippets.enable = true;
      lsp-format.enable = true;

      lualine = {
        enable = true;
        settings = {
          sections.lualine_c = [
            ""
            {
              __unkeyed-1 = "filename";
              symbols = {
                modified = "●";
                readonly = "  ";
                unnamed = "[No Name]";
                newfile = "[New]";
              };
            }
            "%="
          ];
          options = {
            globalstatus = true;
            section_separators = {
              left = "";
              right = "";
            };
            component_separators = {
              left = "";
              right = "";
            };
          };
        };
      };

      web-devicons.enable = true;

      noice = {
        enable = true;
        settings = {
          cmdline.view = "cmdline";
          presets.command_palette = false;
          lsp.override = {
            "vim.lsp.util.convert_input_to_markdown_lines" = true;
            "vim.lsp.util.stylize_markdown" = true;
          };
          presets = {
            bottom_search = true;
            long_message_to_split = true;
          };
          views.cmdline_popup = {
            position = {
              row = "110%";
              col = "50%";
            };
          };
        };
      };

      notify.enable = true;
      nui.enable = true;

      telescope.enable = true;
      treesitter.enable = true;

      neo-tree = {
        enable = true;
        settings.enable_git_status = true;
        settings.close_if_last_window = true;
      };

      oil = {
        enable = true;
        settings = {
          skip_confirm_for_simple_edits = true;
          view_options.show_hidden = true;
        };
      };

      flash = {
        enable = true;
        settings = {
          labels = "asdfghjklweruiovm";
          search.enabled = true;
        };
      };

      which-key = {
        enable = true;
        settings.spec = [
          { __unkeyed-1 = "<leader>c"; group = "Code"; }
          { __unkeyed-1 = "<leader>f"; group = "Find"; }
          { __unkeyed-1 = "<leader>g"; group = "Git"; }
          { __unkeyed-1 = "<leader>x"; group = "Diagnostics"; }
          { __unkeyed-1 = "<leader>b"; group = "Buffer"; }
        { __unkeyed-1 = "<leader>a"; group = "AI"; }
        ];
      };
      ts-comments.enable = true;

      nvim-autopairs.enable = true;
      indent-blankline.enable = true;
      trouble.enable = true;

      cmp = {
        enable = true;
        autoEnableSources = true;
        settings = {
          sources = [
            { name = "nvim_lsp"; }
            { name = "path"; }
            { name = "luasnip"; }
            { name = "buffer"; }
          ];
          mapping = {
            "<C-Space>" = "cmp.mapping.complete()";
            "<CR>" = "cmp.mapping.confirm({ select = true })";
            "<Tab>" = "cmp.mapping(cmp.mapping.select_next_item(), {'i', 's'})";
            "<S-Tab>" = "cmp.mapping(cmp.mapping.select_prev_item(), {'i', 's'})";
          };
        };
      };

      gitsigns = {
        enable = true;
        settings = {
          current_line_blame = true;
          signs = {
            add = {
              text = "▎";
            };
            change = {
              text = "▎";
            };
          };
        };
      };


    render-markdown = {
      enable = true;
      settings = {
        file_types = [ "markdown" "codecompanion" ];
      };
    };
  };
}

```

## `nixos/modules/programs/shell/default.nix`
```nix
{ config, pkgs, ... }:
{
  imports = [
    ./zsh.nix
    ./leader.nix
  ];
  programs.bash = {
    enable = true;
    vteIntegration = false;

    interactiveShellInit = ''
        export ATUIN_NOBIND="true"
        export STARSHIP_ASYNC="1"

        alias ssh="TERM=xterm-256color ssh"

      if grep -qv zsh /proc/$PPID/comm && [[ $SHLVL == 1 ]]; then
        SHELL=${pkgs.zsh}/bin/zsh
        exec ${pkgs.zsh}/bin/zsh
      fi

    '';
  };

  programs.bash.completion.enable = true;
  #  programs.bash.promptInit = ''
  #    PS1='\n [\e[1;34m]\w/[\e[0m]\n[\e[$(if [ $UID -eq 0 ]; then echo "1;31"; else echo "1;32"; fi)m] \$ [\e[0m]'
  #  '';

  programs.bash.loginShellInit = ''
    if [[ -z "$DISPLAY" && -z "$WAYLAND_DISPLAY" && "$(tty)" == "/dev/tty1" ]]; then
      export DBUS_SESSION_BUS_ADDRESS="unix:path=$XDG_RUNTIME_DIR/bus"
      exec sway
    fi
  '';

  programs.starship = {
    enable = true;
    interactiveOnly = true;
    settings = {
      format = " \${env_var.STARSHIP_ERR_CODE}\${env_var.STARSHIP_WARN_CODE}\${env_var.STARSHIP_INT_CODE}\${env_var.STARSHIP_TIME}\${env_var.STARSHIP_FAST_ERR}\${env_var.STARSHIP_FAST_WARN}\${env_var.STARSHIP_FAST_INT}$line_break $username$hostname$directory$git_branch$git_status$nix_shell$direnv$container$python$golang$rust$terraform$kubernetes$jobs$line_break\${env_var.SHLVL_PREFIX}$character";
      add_newline = false;
      scan_timeout = 30;

      directory = {
      style = "bold cyan";
      truncate_to_repo = true;
      format = "[$path]($style)[$read_only]($read_only_style) ";
    };

      git_branch = {
        format = "on [$branch]($style) ";
        style = "bold magenta";
      };

      git_status = {
      format = "([$all_status$ahead_behind]($style) )";
      style = "bold red";
      conflicted = "=";
      ahead = "⇡\${count}";
      behind = "⇣\${count}";
      diverged = "⇕⇡\${ahead_count}⇣\${behind_count}";
      modified = "!";
      staged = "+";
      renamed = "»";
      deleted = "✘";
      untracked = "?";
      stashed = "\\$";
    };

      nix_shell = {
      symbol = "nix";
      format = "via [$symbol]($style) ";
      style = "bold blue";
    };

      direnv = {
        disabled = false;
        symbol = "direnv";
        format = "via [$symbol]($style) ";
        style = "bold yellow";
      };

      container = {
        symbol = "box";
        format = "via [$symbol [$name]]($style) ";
        style = "bold dimmed white";
      };

      python = {
        symbol = "py";
        detect_extensions = [];
        detect_files = [ "pyproject.toml" "requirements.txt" "Pipfile" "setup.py" ];
        format = "via [$symbol \${version}( ($virtualenv))]($style) ";
        style = "bold yellow";
      };

      golang = {
        symbol = "go";
        format = "via [$symbol \${version}]($style) ";
        style = "bold cyan";
      };

      rust = {
        symbol = "rs";
        format = "via [$symbol \${version}]($style) ";
        style = "bold red";
      };

      terraform = {
        symbol = "tf";
        format = "via [$symbol \${version}]($style) ";
        style = "bold purple";
      };

      kubernetes = {
        disabled = false;
        symbol = "k8s";
        detect_env_vars = [ "KUBECONFIG" "STARSHIP_K8S" ];
        format = "via [$symbol $context]($style) ";
        style = "bold blue";
      };

      jobs = {
      symbol = "+";
      style = "bold blue";
    };
      username = {
        style_user = "white bold";
        style_root = "red bold";
        format = "[$user]($style)";
        disabled = false;
        show_always = false;
      };

      hostname = {
        ssh_only = true;
        format = "@[$hostname]($style) ";
        style = "green bold";
        disabled = false;
      };

      cmd_duration.disabled = true;

      env_var.STARSHIP_ERR_CODE = {
        variable = "STARSHIP_ERR_CODE";
        format = "[✗ ](bold #ea6962)[\\[](dimmed #ea6962)[$env_value](bold #ea6962)[\\]](dimmed #ea6962) ";
      };

      env_var.STARSHIP_WARN_CODE = {
        variable = "STARSHIP_WARN_CODE";
        format = "[! ](bold #e78a4e)[\\[](#e78a4e)[$env_value](bold #e78a4e)[\\]](#e78a4e) ";
      };

      env_var.STARSHIP_FAST_WARN = {
        variable = "STARSHIP_FAST_WARN";
        format = "[! ](bold #e78a4e)[\\[](#e78a4e)[$env_value](bold #e78a4e)[\\]](#e78a4e)\n";
      };

      env_var.STARSHIP_INT_CODE = {
        variable = "STARSHIP_INT_CODE";
        format = "[✖ ](bold #928374)[\\[](#928374)[$env_value](bold #928374)[\\]](#928374) ";
      };

      env_var.STARSHIP_FAST_INT = {
        variable = "STARSHIP_FAST_INT";
        format = "[✖ ](bold #928374)[\\[](#928374)[$env_value](bold #928374)[\\]](#928374)\n";
      };

      env_var.STARSHIP_TIME = {
        variable = "STARSHIP_TIME";
        format = "[∑ ](#928374)[$env_value](bold yellow)\n";
      };

      env_var.STARSHIP_FAST_ERR = {
        variable = "STARSHIP_FAST_ERR";
        format = "[✗ ](bold #ea6962)[\\[](dimmed #ea6962)[$env_value](bold #ea6962)[\\]](dimmed #ea6962)\n";
      };

      character = {
        success_symbol = "[↳](bold green)";
        error_symbol = "[↳](bold green)";
      };

      env_var.SHLVL_PREFIX = {
        variable = "SHLVL_PREFIX";
        default = " ";
        format = "[$env_value](bold blue)";
      };
    };
  };

  programs.fzf = {
    fuzzyCompletion = true;
    keybindings = true;
  };

  environment.variables = {
    FZF_DEFAULT_OPTS = "--color=bg+:#32302f,fg+:#d4be98,hl:#d8a657,hl+:#ea6962,pointer:#ea6962,info:#928374,prompt:#a9b665,marker:#a9b665";
    FZF_DEFAULT_COMMAND = "fd --type f --strip-cwd-prefix --hidden --follow --exclude .git --exclude .cache --exclude .local --exclude .mozilla --exclude .cargo --exclude .npm --exclude GNS3 --exclude node_modules --exclude .steam --exclude '.chrome-*'";
    FZF_CTRL_T_COMMAND = "fd --strip-cwd-prefix --hidden --follow --exclude .git --exclude .cache --exclude .local --exclude .mozilla --exclude .cargo --exclude .npm --exclude GNS3 --exclude node_modules --exclude .steam --exclude '.chrome-*' --exclude '*.tmp'";
    FZF_CTRL_T_OPTS = "--preview 'if [ ! -e {} ]; then echo Broken symlink; elif [ -d {} ]; then eza -1 --icons --color=always {}; elif file --mime-encoding -b {} | grep -qv binary; then bat -n --color=always --line-range :200 {}; else file -b {} && ls -lh {}; fi'";
    FZF_ALT_C_COMMAND = "fd --type d --strip-cwd-prefix --hidden --follow --exclude .git --exclude .cache --exclude .local --exclude .mozilla --exclude .cargo --exclude .npm --exclude GNS3 --exclude node_modules --exclude .steam --exclude '.chrome-*'";
    FZF_ALT_C_OPTS = "--preview 'eza -T -L 2 --icons --color=always {}'";
  };

  programs.atuin = {
    enable = true;
    enableBashIntegration = true;
    enableZshIntegration = false;
    settings = {
      auto_sync = true;
      update_check = false;
      search_mode = "fuzzy";
      filter_mode = "global";
      history_filter = [
        "(?s).+\\n.+"
        "^#"
        "^python3 -c"
      ];
    };
  };

  programs.direnv = {
    enable = true;
    nix-direnv.enable = true;
  };

  security.sudo.extraConfig = ''
    Defaults env_keep += "_SHELL_DEPTH"
  '';
}
```

## `nixos/modules/programs/shell/leader.nix`
```nix
{ ... }:
{
  programs.zsh.interactiveShellInit = ''
    # --- Лидер-префикс Ctrl+Space (как в tmux) ---
    _zleader() {
      local key
      local nl=$'\n'
      local menu="╭─ Ctrl+Space ────────────────────────────────────────────────────────╮''${nl}"
      menu+="│ Jobs : [z] fg        [j] list/fg     [k] kill                       │''${nl}"
      menu+="│ Git  : [s] status    [d] diff        [l] log    [b] branch  [m] mrg │''${nl}"
      menu+="│ Sys  : [n] nrs       [c] ~/.dotfiles [i] ip     [p] ports           │''${nl}"
      menu+="╰─────────────────────────────────────────────────────────────────────╯"

      zle -M "$menu"
      zle -R
      read -k 1 key || return
      zle -M ""
      zle -R

      case "$key" in
        z|я|Z|Я|$'\C-z'|' '|$'\0')
          if [[ -n $(jobs) ]]; then
            BUFFER="fg"
            zle accept-line
          else
            zle -M "Нет фоновых задач"
          fi
          ;;
        j|о|J|О)
          if [[ -z $(jobs) ]]; then
            zle -M "Нет фоновых задач"
            return
          fi
          local job_line
          job_line=$(jobs -l | fzf --height=30% --reverse --prompt="Jobs (Enter = fg) > ")
          if [[ -n "$job_line" ]]; then
            local job_id=$(echo "$job_line" | sed -E 's/^\[([0-9]+)\].*/%\1/')
            BUFFER="fg $job_id"
            zle accept-line
          fi
          zle reset-prompt
          ;;
        k|л|K|Л)
          if [[ -z $(jobs) ]]; then
            zle -M "Нет фоновых задач"
            return
          fi
          local job_line
          job_line=$(jobs -l | fzf --height=30% --reverse --prompt="Kill job > ")
          if [[ -n "$job_line" ]]; then
            local job_id=$(echo "$job_line" | sed -E 's/^\[([0-9]+)\].*/%\1/')
            BUFFER="kill $job_id"
            zle accept-line
          fi
          zle reset-prompt
          ;;
        s|ы|S|Ы) BUFFER="git status -sb"; zle accept-line ;;
        d|в|D|В) BUFFER="git diff"; zle accept-line ;;
        l|д|L|Д) BUFFER="git log --oneline --graph -n 10"; zle accept-line ;;
        b|и|B|И)
          local branch
          branch=$(git branch --all --format='%(refname:short)' 2>/dev/null | fzf --height=30% --reverse --prompt="Checkout branch > ")
          if [[ -n "$branch" ]]; then
            BUFFER="git checkout ''${branch#origin/}"
            zle accept-line
          fi
          zle reset-prompt
          ;;
        m|ь|M|Ь)
          local br=$(git branch --show-current 2>/dev/null); BUFFER="git push origin $br && git checkout main && git merge $br && git push origin main && git checkout $br"
          zle accept-line
          ;;
        n|т|N|Т) BUFFER="nrs"; zle accept-line ;;
        c|с|C|С) BUFFER="cd ~/.dotfiles"; zle accept-line ;;
        i|ш|I|Ш) BUFFER="ip -c -br a"; zle accept-line ;;
        p|з|P|З) BUFFER="ss -tulpn"; zle accept-line ;;
        '?') zle -M "$menu" ;;
        *) zle -M "Отменено" ;;
      esac
    }
    zle -N _zleader
    bindkey -M emacs '^@' _zleader
    bindkey -M viins '^@' _zleader
  '';
}

```

## `nixos/modules/programs/shell/zsh.nix`
```nix
{ config, pkgs, ... }:
{
  programs.zsh = {
    enable = true;
    enableCompletion = true;
    autosuggestions.enable = true;
    syntaxHighlighting = {
      enable = true;
      styles = {
        "command" = "fg=green,bold";
        "builtin" = "fg=green,bold";
        "alias" = "fg=green,bold";
        "function" = "fg=green,bold";
        "precommand" = "fg=yellow,bold";
        "single-hyphen-option" = "fg=cyan";
        "double-hyphen-option" = "fg=cyan";
        "single-quoted-argument" = "fg=yellow";
        "double-quoted-argument" = "fg=yellow";
        "path" = "fg=white";
        "unknown-token" = "fg=red";
      };
    };

    shellAliases = {
      lg = "lazygit";
      ls = "eza --icons --group-directories-first";
      ll = "eza -la --icons --group-directories-first --git";
      lt = "eza -T -L 2 --icons --group-directories-first";
      cat = "bat --paging=never";
      gs = "git status -sb";
      gd = "git diff";
      gp = "git push";
      gl = "git log --oneline --graph --decorate -n 15";
      nrs = "nh os switch -H $(hostname)";
      nrb = "nh os build -H $(hostname)";
      sys-snap = "~/.dotfiles/scripts/build-runtime.sh";
      ssh = "TERM=xterm-256color ssh";
    ".." = "cd ..";
    "..." = "cd ../..";
    "...." = "cd ../../..";
    fif = "rg --files-with-matches --no-messages";
    };

    interactiveShellInit = ''
      zmodload zsh/datetime
      unset STARSHIP_ERR_CODE STARSHIP_TIME STARSHIP_FAST_ERR STARSHIP_INT_CODE STARSHIP_FAST_INT STARSHIP_WARN_CODE STARSHIP_FAST_WARN
    _timer_preexec() { _CMD_START=$EPOCHSECONDS; }
      export _SHELL_DEPTH=$(( ''${_SHELL_DEPTH:-0} + 1 ))
    _update_shlvl_prefix() {
      if [ "$_SHELL_DEPTH" -le 1 ]; then
        export SHLVL_PREFIX=" "
      elif [ "$_SHELL_DEPTH" -eq 2 ]; then
        export SHLVL_PREFIX=" ↳"
      else
        export SHLVL_PREFIX=" +$((_SHELL_DEPTH - 1)) "
      fi
    }
    _update_shlvl_prefix
    _timer_precmd() {
        local -a ps=($pipestatus)
      _update_shlvl_prefix
      local rc=$ps[-1]
      for code in $ps; do [[ $code -ne 0 ]] && rc=$code && break; done
        unset STARSHIP_ERR_CODE STARSHIP_TIME STARSHIP_FAST_ERR STARSHIP_INT_CODE STARSHIP_FAST_INT STARSHIP_WARN_CODE STARSHIP_FAST_WARN
        if [ -n "$_CMD_START" ]; then
          local diff=$(( EPOCHSECONDS - _CMD_START ))
      local time_str
      if [ "$diff" -ge 60 ]; then
        time_str="$(( diff / 60 ))m $(( diff % 60 ))s"
      else
        time_str="''${diff}s"
      fi
          local err_label="$rc"
          case $rc in
            1)   err_label="1:ERR" ;;
            2)   err_label="2:ARG" ;;
            126) err_label="126:PERM" ;;
            127) err_label="127:CMD?" ;;
            128) err_label="128:EXIT" ;;
            129) err_label="129:HUP" ;;
            130) err_label="130:INT" ;;
            131) err_label="131:QUIT" ;;
            134) err_label="134:ABRT" ;;
            137) err_label="137:KILL" ;;
            139) err_label="139:SEGV" ;;
            141) err_label="141:PIPE" ;;
            143) err_label="143:TERM" ;;
            255) err_label="255:SSH" ;;
          *)
            if [ "$rc" -ge 3 ] && [ "$rc" -le 125 ]; then
              local ename=$(errno "$rc" 2>/dev/null | awk '{print $1}')
              [ -n "$ename" ] && err_label="$rc:$ename"
            fi
            ;;
          esac

          case "$rc" in
            0)
              [ "$diff" -ge 2 ] && export STARSHIP_TIME="$time_str"
              ;;
            130|141|143|148)
              if [ "$diff" -ge 2 ]; then
                export STARSHIP_INT_CODE=$err_label
                export STARSHIP_TIME="$time_str"
              else
                export STARSHIP_FAST_INT=$err_label
              fi
              ;;
            2|126|127)
              if [ "$diff" -ge 2 ]; then
                export STARSHIP_WARN_CODE=$err_label
                export STARSHIP_TIME="$time_str"
              else
                export STARSHIP_FAST_WARN=$err_label
              fi
              ;;
            *)
              if [ "$diff" -ge 2 ]; then
                export STARSHIP_ERR_CODE=$err_label
                export STARSHIP_TIME="$time_str"
              else
                export STARSHIP_FAST_ERR=$err_label
              fi
              ;;
          esac
          unset _CMD_START
        fi
      }
      preexec_functions+=(_timer_preexec)
      precmd_functions=(_timer_precmd $precmd_functions)
                export STARSHIP_ASYNC="1"

                # 1. Принудительно включаем стандартный режим ввода (отключаем Vi-mode)
                bindkey -e

                # 2. Убираем задержку ожидания Esc и отключаем одиночный Esc как префикс
                KEYTIMEOUT=1
                bindkey -s '\e' ""

                # Atuin продолжает записывать историю из Zsh в общую базу, но не перехватывает Ctrl+R
                eval "$(atuin init zsh --disable-ctrl-r --disable-up-arrow)"

                # Кастомный виджет fzf для Ctrl+R, берущий общую историю из Atuin (в цветах Fish)
                atuin-fzf-history-widget() {
                  local selected
                  setopt localoptions noglobsubst noposixbuiltins pipefail no_aliases 2>/dev/null

                                  local atuin_cmd=(atuin)
        [ "$EUID" -eq 0 ] && atuin_cmd=(sudo -H -u ${config.mySystem.user} env -u XDG_DATA_HOME -u ATUIN_CONFIG_DIR -u ATUIN_DB_PATH ATUIN_SESSION="''${ATUIN_SESSION:-00000000000000000000000000000000}" atuin)
        selected=$("''${atuin_cmd[@]}" search --reverse --limit 3000 --format $'{time}\t{command}' |
                    awk -F'\t' '{
                      if ($1 !~ /^[0-9]{4}-[0-9]{2}-[0-9]{2}/) next
                      cmd = $2
                      sub(/^[ \t]+/, "", cmd)
                      space = index(cmd, " ")
                      if (space > 0) {
                        first = substr(cmd, 1, space - 1)
                        rest  = substr(cmd, space)

                        # Если команда начинается с sudo/doas/env — красим префикс в жёлтый, а саму команду в зелёный
                        if (first == "sudo" || first == "doas" || first == "env") {
                          sub(/^[ \t]+/, "", rest)
                          sp2 = index(rest, " ")
                          if (sp2 > 0) {
                            real_cmd = substr(rest, 1, sp2 - 1)
                            args = substr(rest, sp2)
                            prefix = sprintf("\033[1;33m%s \033[1;32m%s\033[0;37m", first, real_cmd)
                          } else {
                            prefix = sprintf("\033[1;33m%s \033[1;32m%s\033[0m", first, rest)
                            args = ""
                          }
                        } else {
                          prefix = sprintf("\033[1;32m%s\033[0;37m", first)
                          args = rest
                        }

                        if (args != "") {
                          # 1. Флаги (-s, --flag) голубым (cyan)
                          gsub(/[[:space:]]--?[a-zA-Z0-9_-]+/, "\033[0;36m&\033[0;37m", args)
                          # 2. Строки в кавычках жёлтым
                          gsub(/"[^"]*"/, "\033[0;33m&\033[0;37m", args)
                          gsub(/\047[^\047]*\047/, "\033[0;33m&\033[0;37m", args)
                        }

                        printf "\033[38;5;246m%s\033[0m  %s%s\033[0m\n", $1, prefix, args
                      } else {
                        printf "\033[38;5;246m%s\033[0m  \033[1;32m%s\033[0m\n", $1, cmd
                      }
                    }' |
                    FZF_DEFAULT_OPTS="--ansi --height ''${FZF_TMUX_HEIGHT:-40%} $FZF_DEFAULT_OPTS --scheme=history --tiebreak=index --bind=ctrl-r:toggle-sort $FZF_CTRL_R_OPTS --query=''${(qqq)LBUFFER} +m" $(__fzfcmd))
                  local ret=$?
                  if [ -n "$selected" ]; then
                    # Отрезаем дату и время в начале строки (первые 21 символ) и вставляем чистую команду
                    LBUFFER="''${selected:21}"
                  fi
                  zle reset-prompt
                  return $ret
                }
                zle -N atuin-fzf-history-widget

                # Привязываем виджет и клавиши навигации после инициализации fzf
                _atuin_fzf_late_bind() {
                  bindkey '^r' atuin-fzf-history-widget
                  bindkey '^[OH' beginning-of-line
                  bindkey '^[OF' end-of-line
                  bindkey '^[[H' beginning-of-line
                  bindkey '^[[F' end-of-line
                  bindkey '^[[3~' delete-char
                  bindkey '^[[5~' history-beginning-search-backward
                  bindkey '^[[6~' history-beginning-search-forward
                  precmd_functions=(''${precmd_functions:#_atuin_fzf_late_bind})
                }
                precmd_functions+=(_atuin_fzf_late_bind)

                # 1. Включаем интерактивное меню выбора при нажатии Tab (как в Fish)
                zstyle ':completion:*' menu select
                zmodload zsh/complist

                # 2. Показывать подсказки и описания для команд/флагов, и группировать их
                zstyle ':completion:*' verbose yes
                zstyle ':completion:*:descriptions' format '[%d]'
                zstyle ':completion:*' group-name ""

                # 3. Умный поиск без учёта регистра при дополнении (например, down -> Downloads)
                zstyle ':completion:*' matcher-list 'm:{a-zA-Z}={A-Za-z}' 'r:|[._-]=* r:|=*' 'l:|=* r:|=*'

                # 4. Разрешаем Tab открывать меню дополнения даже в пустой строке (вместо вставки отступа)
                zstyle ':completion:*' insert-tab false

                  # Load fzf-tab (must come after compinit, before syntax-highlighting/autosuggestions)
            source ${pkgs.zsh-fzf-tab}/share/fzf-tab/fzf-tab.plugin.zsh

            # Use your Gruvbox FZF_DEFAULT_OPTS inside fzf-tab
            zstyle ':fzf-tab:*' use-fzf-default-opts yes
            zstyle ':fzf-tab:*' fzf-flags --select-1 --exit-0
            zstyle ':fzf-tab:*' show-group brief

            # Disable default zsh menu sort when using git checkout
            zstyle ':completion:*:git-checkout:*' sort false

            # Live previews when tab-completing cd, nvim, cat, etc.
            zstyle ':fzf-tab:complete:(cd|eza|ls|ll|lt):*' fzf-preview 'eza -1 --icons --color=always "$realpath"'
            zstyle ':fzf-tab:complete:(nvim|vim|cat|bat|glow|less|rm):*' fzf-preview 'bat -n --color=always --line-range :200 "$realpath" 2>/dev/null || eza -1 --icons --color=always "$realpath"'

          
            export NH_FLAKE="$HOME/.dotfiles"
            export NAVI_PATH="$HOME/.dotfiles/cheats"
            eval "$(${pkgs.navi}/bin/navi widget zsh)"
  
      # Динамический заголовок окна терминала (текущий путь в простое / команда при выполнении)
  autoload -Uz add-zsh-hook
  _set_win_title_idle() { print -Pn "\e]0;%n@%m: %~\a" }
  _set_win_title_cmd() { printf "\e]0;%s@%s: %s\a" "$USER" "$HOST" "''${1%% *}" }
  add-zsh-hook precmd _set_win_title_idle
  add-zsh-hook preexec _set_win_title_cmd

  # Опции шелла и коррекция опечаток
    setopt AUTO_CD MULTIOS LONG_LIST_JOBS NOTIFY NO_BG_NICE INC_APPEND_HISTORY SHARE_HISTORY CORRECT
    SPROMPT="Исправить '%R' на '%r'? [Y/n/e/a]: "
    CORRECT_IGNORE='_*'

    # Перемещение по словам (Ctrl+Left/Right), удаление слова (Ctrl+BS) и Alt+S (sudo)
    bindkey '^[[1;5D' backward-word
    bindkey '^[[1;5C' forward-word
    bindkey '^H' backward-kill-word

    sudo-command-line() {
      [[ -z $BUFFER ]] && zle up-history
      if [[ $BUFFER != sudo\ * ]]; then
        BUFFER="sudo $BUFFER"
        CURSOR=$(( CURSOR + 5 ))
      fi
    }
    zle -N sudo-command-line
    bindkey '^[s' sudo-command-line

    # Умная распаковка архивов и быстрое создание директории
    extract() {
      if [ -f "$1" ]; then
        case "$1" in
          *.tar.bz2|*.tbz2) tar xjf "$1" ;;
          *.tar.gz|*.tgz)   tar xzf "$1" ;;
          *.tar.xz|*.txz)   tar xJf "$1" ;;
          *.tar.zst)        tar --zstd -xf "$1" ;;
          *.bz2)            bunzip2 "$1" ;;
          *.rar)            unrar x "$1" ;;
          *.gz)             gunzip "$1" ;;
          *.tar)            tar xf "$1" ;;
          *.zip)            unzip "$1" ;;
          *.Z)              uncompress "$1" ;;
          *.7z)             7z x "$1" ;;
          *)                echo "'$1' не поддерживается extract()" ;;
        esac
      else
        echo "'$1' не является файлом"
      fi
    }

    mkd() {
      mkdir -p "$1" && cd "$1"
    }

    fatrun() {
      ssh user@10.100.0.1 "WAYLAND_DISPLAY=wayland-1 nohup foot -e zsh -ic '$*; exec zsh' >/dev/null 2>&1 &"
    }

    sys-push() {
      ~/.dotfiles/scripts/build-runtime.sh "$@" && \
      git -C ~/.dotfiles add docs/runtime-$(hostname)-dump.md && \
      git -C ~/.dotfiles commit -m "chore(docs): update runtime snapshot ($(hostname))" && \
      git -C ~/.dotfiles push
    }

    # Yazi wrapper: sync shell cwd on exit ('q' changes dir, 'Q' keeps original)
      y() {
        local tmp="$(mktemp -t "yazi-cwd.XXXXXX")" cwd
        yazi "$@" --cwd-file="$tmp"
        IFS= read -r -d ''' cwd < "$tmp"
        [ -n "$cwd" ] && [ "$cwd" != "$PWD" ] && builtin cd -- "$cwd"
        rm -f -- "$tmp"
      }

    command -v nix-your-shell >/dev/null && nix-your-shell zsh | source /dev/stdin
  '';
  };

  systemd.tmpfiles.rules = [
    "f ${config.users.users.${config.mySystem.user}.home}/.zshrc 0644 ${config.mySystem.user} users - # Managed declaratively via /etc/zshrc"
  ];
}

```

## `nixos/modules/programs/virtualization.nix`
```nix
{
  config,
  pkgs,
  lib,
  ...
}:

let
  cfg = config.mySystem.virtualization;
in
{
  options.mySystem.virtualization.enable = lib.mkEnableOption "Virtualization and containers (Libvirt, Podman)";

  config = lib.mkIf cfg.enable {
    virtualisation.libvirtd = {
      enable = true;
      onShutdown = "suspend";
      qemu = {
        swtpm.enable = true;
        vhostUserPackages = with pkgs; [ virtiofsd ];
      };
    };
    systemd.services.libvirtd.wantedBy = lib.mkForce [ ];
    systemd.sockets.libvirtd.wantedBy = [ "sockets.target" ];
    systemd.services.systemd-machined.wantedBy = lib.mkForce [ ];
    programs.virt-manager.enable = true;

    virtualisation.podman = {
      enable = true;
      dockerCompat = true;
      defaultNetwork.settings.dns_enabled = true;
    };
    systemd.user.settings.Manager.DefaultDelegate = "yes";
    environment.etc."containers/containers.conf".text = lib.mkForce ''
      [engine]
      cgroup_manager = "cgroupfs"
      events_logger = "file"
    '';

    users.users.${config.mySystem.user}.extraGroups = [
      "libvirtd"
      "kvm"
      "qemu-libvirtd"
      "podman"
    ];

    environment.systemPackages = with pkgs; [
      virt-viewer
      virtio-win
      quickemu
      distrobox
    ];
  };
}

```

## `README.md`
```md
# Declarative NixOS Dotfiles (Keyboard-Driven & Local-AI Ready)

Чистая декларативная конфигурация **NixOS (`nixos-unstable`, Flakes + Lix)** без использования **Home Manager**. Система построена вокруг сквозного клавиатурного управления от браузера и Wayland-композиторов (`Sway` / `Niri`) до голого `TTY`, кастомных системных демонов на **C** и **Go**, а также локального офлайн AI-стека на базе `llama.cpp`.

---

## Хосты и аппаратные профили

Вся общая логика вынесена в `nixos/hosts/common-laptop.nix`, а различия железа и теплопакетов изолированы в профилях хостов:

| Хост | Модель | Платформа и GPU | Роль и особенности |
| :--- | :--- | :--- | :--- |
| **`thin`** | ThinkPad X390 | Intel Core + i915 | Ультрамобильный терминал и основной хост разработки: кастомный C-демон сглаживания TrackPoint (240 Гц), андервольтинг (`-70 mV`), `Qwen2.5-Coder-7B` (`8k` контекст). |
| **`fat`** | ThinkPad P14s Gen 5 | AMD Ryzen + Radeon 780M | Вычислительная станция и игровой/лабораторный хост: `Qwen2.5-Coder-14B` (`16k` контекст), `Steam` + `Gamescope` + `Gamemode`, прямой P2P-линк по Thunderbolt 4 (`10.100.0.1/30` ↔ `10.100.0.2/30`, MTU `65520`). |

---

## Ключевые архитектурные фичи

### 1. Сквозной Keyboard-Driven UX (`Kanata` + `Sway` / `Niri` + `Zsh`)
* **Уровень ядра (`evdev` / [`kanata-homerow`](https://github.com/99v/kanata-homerow)):** раскладка и слои работают независимо от графического сервера — одинаково в браузере, `Niri`/`Sway` и чистом `TTY`:
  * `CapsLock` — короткое нажатие `Esc`, удержание активирует слой `extra` (`HJKL` → стрелки, `UIOP` → `Home/End/PgUp/PgDn`, `A/S/D/F` → `Ctrl / Space / Del / Backspace`, `E` → цифровой блок `numpad` под правой рукой).
  * `Space` — пробел при тапе, `Super` (`LMet`) при удержании; `'` — кавычка при тапе, `RCtrl` при удержании.
  * `LMet` — аппаратный переключатель в слой `disabled` (чистый passthrough для игр и ВМ).
* **Композиторы Wayland (`Sway` + `Niri`):** унифицированные бинды (`Mod+Return` → `kitty`, `Mod+~` → выпадающий терминал-скретчпад, `Mod+y` → `yazi`, `Mod+Shift+d` → визуальный менеджер буфера обмена `clipse`, `Mod+o` → изолированные окна YouTube).
* **Терминал и шелл (`Zsh` + `Starship` + `Atuin`):**
  * **Leader-меню (`Ctrl+Space`):** быстрый запуск операций с фоновыми задачами, Git и NixOS с поддержкой русской раскладки.
  * **Общая история (`Ctrl+R`):** поиск через `fzf` с подсветкой синтаксиса поверх базы `Atuin` (включая команды `root`).
  * **Минималистичный промпт (`Starship`):** чистый ASCII/Unicode без лишнего визуального шума, точный таймер выполнения команд и декодирование кодов возврата (`errno` и сигналы).

### 2. Кастомные системные демоны и телеметрия (`C` + `Go` + `Python`)
* **`trackpoint-smooth.c` (240 Гц uinput-драйвер):** перехватывает сырой поток датчика Elan TrackPoint (`EVIOCGRAB`) и эмулирует виртуальное устройство с субпиксельной интерполяцией, подавлением дрейфа, магнитной доводкой по осям, защитой от отскока (`anti-snapback`) и попиксельным Hi-Res скроллом по средней кнопке.
* **`scripts/tp-tui.py`:** интерактивный TUI-тюнер с 4 вкладками параметров, нелинейным морфингом кривых Эрмита и мгновенным применением настроек без пересборки NixOS.
* **`thinkpad-daemon.go`:** фоновый Go-демон, синхронизирующий аппаратные светодиоды ThinkPad (`power LED` как индикатор раскладки RU/US, диоды `mute`/`micmute` с PipeWire, пульсация при низком заряде АКБ) и запоминающий раскладку для каждого окна.
* **`waybar-widgets.go`:** единый скомпилированный бинарник на Go для всех модулей и rich-тултипов Waybar (чтение `/proc` и `sysfs` напрямую без спавна `ps`/`awk`, event-driven подписки на `udevadm`, `ip monitor`, `pactl` и IPC композиторов).

### 3. Локальный офлайн AI-стек (`mySystem.ai`)
* **On-Demand архитектура:** `llama-server` (`127.0.0.1:8080`, Flash Attention, квантизованный KV-кэш `q8_0`) не занимает RAM на старте сессии и поднимается автоматически при первом запросе или по команде `ai-on` / клику по снежинке в Waybar.
* **Интеграция в CLI (`Zsh`):**
  * `Ctrl+A` — генерация готовой shell-команды прямо в буфер командной строки.
  * `ain` / `aic` / `aig` / `ais` / `aip` — специализированные роли (NixOS-архитектор с автоподгрузкой `docs/context.md`, код-ревью, генерация Conventional Commits по `git diff`, суммаризация логов, интерактивный выбор промпта через `fzf`).
  * `ai-model` — переключение GGUF-моделей на лету (`Qwen2.5-Coder`, `Qwen3`, `Gemma 3`, `Phi-4 Mini`).
* **Интеграция в редактор (`NixVim` + `CodeCompanion`):** чат (`<Space>aa`), суммаризация (`<Space>as`), объяснение (`<Space>ae`) и inline-рефакторинг с аппаратной индикацией генерации токенов через LED ноутбука.

### 4. Сеть, виртуализация и Living Docs
* **On-Demand лабы (`mySystem.netLab`, `mySystem.virtualization`):** `GNS3` (`ubridge`, `vpcs`, `dynamips`), `Wireshark`/`Termshark`, `libvirtd` и rootless `Podman` активируются по сокету или при запуске GUI, не расходуя ресурсы в простое.
* **Автосинхронизация контекста (`scripts/pre-commit`):** каждый коммит проходит проверку на секреты через `gitleaks`, автоматически обновляет дерево файлов в `README.md`, список алиасов/опций в `docs/context.md` и формирует актуальные слепки системы (`docs/system-dump.md`, `docs/config-dump.md`).

---

### 5. Удалённое управление `fat` по Thunderbolt 4 и гейминг (`Sunshine` + `Moonlight` + `Steam`)
* **Стриминг рабочего стола и 3D-игр (`10.100.0.1` ↔ `10.100.0.2`):** on-demand сервер `services.sunshine` (`capture = "kms"`, аппаратный энкодер Radeon 780M `vaapi`) на `fat` + `moonlight-qt` на `thin` (задержка `< 3 мс`).
* **Управление фокусом и Kanata без конфликтов:**
  * На `thin` в Sway задано `for_window [app_id="(?i).*moonlight.*"] shortcuts_inhibitor disable` — окно Moonlight не блокирует локальные хоткеи `thin` (`Mod+Shift+q`, `Mod+1..0`), а полный проброс клавиатуры в `fat` включается/выключается через `Mod+p` / `Mod+Escape` (аварийный сброс стрима — `Ctrl+Alt+Shift+Q`).
  * На `fat` в `kanata.kbd` добавлено `linux-dev-names-exclude ("libvirtualhid Keyboard")` для исключения двойной фильтрации виртуальной клавиатуры Sunshine.
* **Быстрый запуск команд на экране `fat` (`fatrun`):** Zsh-функция `fatrun <cmd>` открывает интерактивный `foot` внутри Wayland-сессии `fat` поверх Thunderbolt SSH без проблем с буфером обмена.
* **Игровой стек `fat`:** `Steam` + `Gamescope` + `GameMode` + `MangoHud` + планировщик ядра `scx_lavd` (`/etc/scx_loader.toml`). Оптимальные параметры запуска Dota 2: `MANGOHUD=1 MANGOHUD_DLSYM=1 gamemoderun %command% -vulkan -nojoy -high`.

## Roadmap и развитие (в планах)
* **Локальная агентская архитектура (`fat` / P14s Gen 5):** перевод `llama-server` на GPU-бэкенд (Vulkan `-ngl 99` на Radeon 780M с контекстом `24k` и моделями `Qwen3-30B-A3B` / `Qwen2.5-Coder-14B`), внедрение единого стандарта `AGENTS.md` и ролевой модели (Архитектор / Диагност / Документалист) с автоматической валидацией правок через `nixfmt` и `nh os build`.
* **Аппаратное рабочее место (`XREAL 1S` + Dual ThinkPad):** программный KVM (`input-leap`) с `X390` на `P14s` поверх Thunderbolt 4 P2P и автопрофили экранов через `kanshi`.
* **Системные улучшения:** переход на `tmpfs` root (`Impermanence`), планировщик ядра `scx_lavd` и единый TUI-пульт управления системой `sys-panel`.

---

## Архитектура репозитория

<!-- AUTO:TREE -->
<details>
<summary><b>Полное дерево файлов репозитория (нажмите, чтобы развернуть)</b></summary>

```text
.dotfiles/
└── .aipack
├── .github/
│   ├── workflows/
│   │   └── ci.yml
└── .gitignore
└── AGENTS.md
└── AI.md
└── CLAUDE.md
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
│   └── hardware-map.md
│   ├── prompts/
│   │   └── nix.md
│   │   └── refactor-nix.md
│   └── runtime-thin-dump.md
│   └── system-dump.md
│   └── todo.md
│   └── tools.md
└── flake.lock
└── flake.nix
├── nixos/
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
│   └── build-dump.sh
│   └── build-runtime.sh
│   └── pre-commit
│   └── sync-docs.py
│   └── tp-tui.py
```

</details>
<!-- /AUTO:TREE -->

## Команды управления (`nh` / `nix`)

Переменная `NH_FLAKE="$HOME/.dotfiles"` экспортирована в Zsh, поэтому путь к флейку указывать не требуется:

```bash
# Применить конфигурацию системы
nh os switch -H $(hostname)

# Собрать конфигурацию без активации (тестовая сборка / проверка)
nh os build -H $(hostname)

# Обновить все входы flake.lock и пересобрать систему
nh os switch --update -H $(hostname)

# Обновить только один конкретный input в flake.lock (например, nixpkgs или nixvim)
nix flake update nixpkgs --flake ~/.dotfiles

# Развёртывание на чистой системе (без установленного nh)
sudo nixos-rebuild switch --flake ~/.dotfiles#fat  # или #thin

# Проверить синтаксис и оценку флейка без сборки
nix flake check ~/.dotfiles --no-build

# Посмотреть список всех поколений системы
nh os info

# Сравнить изменения пакетов между текущей системой и тестовой сборкой (result)
nvd diff /run/current-system result

# Очистить старые поколения (оставить последние 3) и запустить сборку мусора
nh clean all --keep 3
```

```

## `scripts/build-dump.sh`
```sh
#!/usr/bin/env bash
set -euo pipefail

SYS_OUT="docs/system-dump.md"
CFG_OUT="docs/config-dump.md"
mkdir -p "$(dirname "$SYS_OUT")"

dump_files() {
  while IFS= read -r file; do
    [ -f "$file" ] || continue
    base="${file##*/}"
    ext="${base##*.}"
    [ "$ext" = "$base" ] && ext="text"
    if [ "$file" = "docs/todo.md" ]; then
      echo "## \`$file\` (BACKLOG ONLY — NOT IMPLEMENTED)"
    else
      echo "## \`$file\`"
    fi
    echo "\`\`\`$ext"
    cat "$file"
    echo ""
    echo "\`\`\`"
    echo ""
  done
}

# 1. Системный дамп (всё кроме config/, flake.lock и самих дампов)
{
  echo "# System Configuration Dump"
  echo ""
  echo "> Auto-generated on commit. Contains NixOS modules, scripts, cheats, and docs."
  echo ""
  echo "## Repository Tree"
  echo '```text'
  git ls-files | sort
  echo '```'
  echo ""

  echo "## Commit History (all branches)"
  echo '```text'
  git log --all --oneline --graph --decorate
  echo '```'
  echo ""

  git ls-files | grep -Ev '(^|/)flake\.lock$|^docs/(system|config|runtime)-dump\.md$|^config/|^docs/wallpaper/|^nixos/modules/desktop/scripts/pulsar_wallpaper\.go$' | sort | dump_files
} > "$SYS_OUT"

# 2. Дамп пользовательских конфигов (волько config/)
{
  echo "# User Configs Dump (\`config/\`)"
  echo ""
  echo "> Auto-generated on commit. Contains tracked dotfiles from \`config/\`."
  echo ""
  echo "## Config Tree"
  echo '```text'
  git ls-files config/ | sort
  echo '```'
  echo ""

  git ls-files config/ | grep -Ev '^config/mpv/scripts/osd_clock\.lua$' | sort | dump_files
} > "$CFG_OUT"

```

## `scripts/build-runtime.sh`
```sh
#!/usr/bin/env bash
set -euo pipefail

LINES="${1:-15}"
OUT="docs/runtime-$(hostname)-dump.md"
mkdir -p "$(dirname "$OUT")"

sanitize() {
  sed -E \
    -e 's/(SSID:|Connected network[[:space:]]+|station[[:space:]]+wlan[0-9]+[[:space:]]+show).*/\1 <REDACTED>/g' \
    -e 's/([0-9a-fA-F]{2}:){5}[0-9a-fA-F]{2}/<MAC>/g'
}

section() {
  echo "## $1"
  echo "\`\`\`text"
  "${@:2}" 2>/dev/null | sanitize || echo "N/A"
  echo "\`\`\`"
  echo ""
}

{
  echo "# Runtime System Snapshot (\`$(hostname)\`)"
  echo ""
  echo "> Generated on demand via \`sys-snap\` (log depth: $LINES lines). Contains live hardware, compositor, network, and service telemetry."
  echo ""

  echo "## 1. Host, Kernel & NixOS Generation"
  echo "\`\`\`text"
  echo "Host:       $(hostname)"
  echo "Timestamp:  $(date -Iseconds)"
  echo "Kernel:     $(uname -r)"
  echo "Uptime:     $(uptime | sed -E "s/^.*up[[:space:]]+//; s/,[[:space:]]+[0-9]+ user.*//")"
  echo "Cmdline:    $(cat /proc/cmdline)"
  echo "Current:    $(readlink -f /run/current-system)"
  echo "Repo HEAD:  $(git rev-parse --short HEAD 2>/dev/null || echo N/A) ($(git branch --show-current 2>/dev/null || echo N/A))"
  echo "Repo dirty: $(git status -s 2>/dev/null | wc -l) uncommitted file(s)"
  echo "--- Recent Generations ---"
  ls -ld --time-style=long-iso /nix/var/nix/profiles/system-*-link 2>/dev/null | tail -n 3 | awk '{print $6, $7, $8, "->", $10}' || true
  echo "\`\`\`"
  echo ""

  echo "## 2. Power, Thermals, CPU & Fan"
  echo "\`\`\`text"
  echo "ACPI Profile: $(cat /sys/firmware/acpi/platform_profile 2>/dev/null || echo N/A)"
  echo "TLP Last Pwr: $(cat /run/tlp/last_pwr 2>/dev/null || echo N/A) (0=AC, 1=BAT)"
  for bat in /sys/class/power_supply/BAT*; do
    [ -d "$bat" ] || continue
    bname=$(basename "$bat")
    bst=$(cat "$bat/status" 2>/dev/null || echo "?")
    bcap=$(cat "$bat/capacity" 2>/dev/null || echo "?")
    bcyc=$(cat "$bat/cycle_count" 2>/dev/null || echo "?")
    bstart=$(cat "$bat/charge_control_start_threshold" 2>/dev/null || echo "?")
    bstop=$(cat "$bat/charge_control_end_threshold" 2>/dev/null || echo "?")
    bpwr=$(awk '{printf "%.2f W", $1/1e6}' "$bat/power_now" 2>/dev/null || echo "0.00 W")
    echo "$bname: $bst | $bcap% | $bpwr | cycles: $bcyc | thresholds: $bstart-$bstop%"
  done
  echo "--- ThinkPad Thermal & Fan ---"
  cat /proc/acpi/ibm/thermal /proc/acpi/ibm/fan 2>/dev/null || echo "N/A"
  echo "--- CPU Frequency & Governor ---"
  gov=$(cat /sys/devices/system/cpu/cpu0/cpufreq/scaling_governor 2>/dev/null || echo "N/A")
  epp=$(cat /sys/devices/system/cpu/cpu0/cpufreq/energy_performance_preference 2>/dev/null || echo "N/A")
  freqs=$(awk '{sum+=$1; n++; if(min==""||$1<min)min=$1; if($1>max)max=$1} END{if(n>0) printf "min=%.2fG avg=%.2fG max=%.2fG (%d threads)", min/1e6, (sum/n)/1e6, max/1e6, n}' /sys/devices/system/cpu/cpu[0-9]*/cpufreq/scaling_cur_freq 2>/dev/null || echo "N/A")
  echo "Governor: $gov | EPP: $epp | Freq: $freqs"
  echo "\`\`\`"
  echo ""

  echo "## 3. Memory, ZRAM, Disk & Top Processes"
  echo "\`\`\`text"
  free -h
  echo "--- ZRAM ---"
  zramctl 2>/dev/null || echo "N/A"
  echo "--- Disk ---"
  df -h / /boot 2>/dev/null
  echo "--- Top 8 RSS ---"
  ps -eo pid,pcpu,rss,comm --sort=-rss | head -n 9 | awk 'NR==1{printf "%-7s %6s %10s  %s\n", "PID", "%CPU", "RSS", "COMMAND"; next} {pid=$1; cpu=$2; rss=$3/1024; $1=$2=$3=""; sub(/^[[:space:]]+/, ""); printf "%-7s %5.1f%% %7.1f MiB  %s\n", pid, cpu, rss, $0}'
  echo "--- Top 8 CPU ---"
  ps -eo pid,pcpu,rss,comm --sort=-%cpu | head -n 9 | awk 'NR==1{printf "%-7s %6s %10s  %s\n", "PID", "%CPU", "RSS", "COMMAND"; next} {pid=$1; cpu=$2; rss=$3/1024; $1=$2=$3=""; sub(/^[[:space:]]+/, ""); printf "%-7s %5.1f%% %7.1f MiB  %s\n", pid, cpu, rss, $0}'
  echo "\`\`\`"
  echo ""

  echo "## 4. Wayland, Outputs, Input Devices & GPU"
  echo "\`\`\`text"
  echo "Desktop: ${XDG_CURRENT_DESKTOP:-unknown} | Wayland: ${WAYLAND_DISPLAY:-none}"
  echo "--- Outputs ---"
  if [ -n "${SWAYSOCK:-}" ]; then
    swaymsg -t get_outputs -r 2>/dev/null | jq -r '.[] | "\(.name): active=\(.active) \(.current_mode.width // 0)x\(.current_mode.height // 0)@\(((.current_mode.refresh // 0)/1000))Hz scale=\(.scale // 1)"' || true
  elif [ -n "${NIRI_SOCKET:-}" ]; then
    niri msg outputs 2>/dev/null || true
  fi
  echo "--- Keyboards & Input Paths ---"
  if [ -n "${SWAYSOCK:-}" ]; then
    swaymsg -t get_inputs -r 2>/dev/null | jq -r '.[] | select(.type=="keyboard") | "\(.identifier) | layout=\(.xkb_active_layout_name)"' || true
  fi
  ls -la /dev/input/by-path/*kbd* 2>/dev/null || true
  echo "--- Loaded Key Modules ---"
  lsmod | grep -E '^(thinkpad_acpi|amdgpu|i915|kvm_amd|kvm_intel|zram|snd_usb_audio) ' || true
  echo "\`\`\`"
  echo ""

  echo "## 5. Audio (PipeWire & LEDs)"
  echo "\`\`\`text"
  wpctl get-volume @DEFAULT_AUDIO_SINK@ 2>/dev/null | sed 's/^/Sink:   /' || true
  wpctl get-volume @DEFAULT_AUDIO_SOURCE@ 2>/dev/null | sed 's/^/Source: /' || true
  echo "LEDs: mute=$(cat /sys/class/leds/platform::mute/brightness 2>/dev/null || echo ?) micmute=$(cat /sys/class/leds/platform::micmute/brightness 2>/dev/null || echo ?) power=$(cat /proc/acpi/ibm/led 2>/dev/null | awk '/status:/{print $2}' || echo ?)"
  echo "MPD socket: $(systemctl --user is-active mpd.socket 2>/dev/null || true) | service: $(systemctl --user is-active mpd.service 2>/dev/null || true)"
  echo "\`\`\`"
  echo ""

  echo "## 6. Network, DNS & Listening Ports"
  echo "\`\`\`text"
  ip -br a | sanitize
  echo "--- Default Route ---"
  ip -4 route show default | sanitize
  echo "--- Resolved DNS ---"
  resolvectl status 2>/dev/null | grep -E '(Global|Link [0-9]+|Current Scopes|DNSOverTLS|DNSSEC|Current DNS Server|DNS Servers)' | sanitize || true
  echo "--- Listening Sockets ---"
  ss -tulnp 2>/dev/null | head -n 25
  echo "\`\`\`"
  echo ""

  echo "## 7. Systemd Units & Recent Errors"
  echo "\`\`\`text"
  echo "Failed system units: $(systemctl --failed --no-legend --plain | wc -l)"
  systemctl --failed --no-pager --no-legend || true
  echo "Failed user units:   $(systemctl --user --failed --no-legend --plain | wc -l)"
  systemctl --user --failed --no-pager --no-legend || true
  echo "--- Key Services ---"
  for u in kanata-keys thinkfan tlp systemd-resolved nftables; do
    printf "sys  %-20s %s\n" "$u" "$(systemctl is-active "$u" 2>/dev/null || true)"
  done
  for u in thinkpad-daemon llama-server swaync udiskie; do
    printf "user %-20s %s\n" "$u" "$(systemctl --user is-active "$u" 2>/dev/null || true)"
  done
  echo "--- Kernel Errors (last $LINES) ---"
  journalctl -k -b -p err..emerg -n "$LINES" --no-pager --output=short-iso 2>/dev/null | sanitize || true
  echo "--- System Errors (last $LINES) ---"
  journalctl -b -p err..emerg -n 100 --no-pager --output=short-iso 2>/dev/null | grep -v "Ignoring duplicate name" | tail -n "$LINES" | sanitize || true
  echo "--- User Session Errors (last $LINES) ---"
  journalctl --user -b -p err..emerg -n 100 --no-pager --output=short-iso 2>/dev/null | grep -v "Ignoring duplicate name" | tail -n "$LINES" | sanitize || true
  echo "\`\`\`"
  echo ""

  echo "## 8. Local AI Stack & Tool Versions"
  echo "\`\`\`text"
  echo "Active env: $(cat ~/.config/llama-models.env 2>/dev/null || echo "default (host config)")"
  echo "Models dir:"
  ls -lh ~/.local/share/llama-models/*.gguf 2>/dev/null | awk '{print "  ", $5, $9}' || echo "   none"
  echo "llama-server health: $(curl -sf http://127.0.0.1:8080/health 2>/dev/null || echo offline)"
  echo "Versions: $(nix --version 2>/dev/null | head -n 1) | $(sway --version 2>/dev/null) | $(nvim --version 2>/dev/null | head -n 1)"
  echo "\`\`\`"
} > "$OUT"

if command -v gitleaks >/dev/null 2>&1; then
  gitleaks detect --source "$OUT" --no-git --no-banner --redact
fi

echo "Saved $OUT ($(du -h "$OUT" | cut -f1))"

```

## `scripts/pre-commit`
```text
#!/usr/bin/env bash
set -e
if command -v gitleaks >/dev/null 2>&1; then
  gitleaks protect --staged --no-banner --redact
fi
python3 ./scripts/sync-docs.py
./scripts/build-dump.sh
git add README.md docs/context.md docs/system-dump.md docs/config-dump.md
if command -v gitleaks >/dev/null 2>&1; then
  gitleaks protect --staged --no-banner --redact
fi

```

## `scripts/sync-docs.py`
```py
#!/usr/bin/env python3
from pathlib import Path
import re
import subprocess

def replace_marker(file_path: Path, marker: str, new_body: str) -> None:
    if not file_path.exists():
        return
    text = file_path.read_text()
    pattern = re.compile(rf"(<!-- AUTO:{marker} -->\n).*?(<!-- /AUTO:{marker} -->)", re.DOTALL)
    updated, count = pattern.subn(rf"\1{new_body}\n\2", text, count=1)
    if count == 1 and updated != text:
        file_path.write_text(updated)

# 1. Собираем актуальное дерево из git ls-files
files = subprocess.check_output(["git", "ls-files"], text=True).splitlines()
files = sorted(files)

tree_lines = [".dotfiles/"]
dirs_seen = set()
for f in files:
    parts = f.split("/")
    for i in range(1, len(parts)):
        d = "/".join(parts[:i])
        if d not in dirs_seen:
            dirs_seen.add(d)
            indent = "│   " * (i - 1)
            tree_lines.append(f"{indent}├── {parts[i-1]}/")
    indent = "│   " * (len(parts) - 1)
    tree_lines.append(f"{indent}└── {parts[-1]}")

tree_block = (
    "<details>\n"
    "<summary><b>Полное дерево файлов репозитория (нажмите, чтобы развернуть)</b></summary>\n\n"
    "```text\n" + "\n".join(tree_lines) + "\n```\n\n"
    "</details>"
)
replace_marker(Path("README.md"), "TREE", tree_block)

# 2. Парсим алиасы из zsh.nix и ai.nix
alias_lines = []
for src in [Path("nixos/modules/programs/shell/zsh.nix"), Path("nixos/modules/programs/ai.nix")]:
    if not src.exists():
        continue
    content = src.read_text()
    # Nix shellAliases: name = "cmd";
    for m in re.finditer(r'^\s+([a-zA-Z0-9_-]+)\s*=\s*"([^"]+)";', content, re.MULTILINE):
        if m.group(1) in {"lg", "ls", "ll", "lt", "cat", "gs", "gd", "gp", "gl", "nrs", "nrb", "ssh"}:
            alias_lines.append(f"- `{m.group(1)}` -> `{m.group(2)}`")
    # Zsh aliases: alias name='cmd'
    for m in re.finditer(r"^\s+alias\s+([a-zA-Z0-9_-]+)='([^']+)'", content, re.MULTILINE):
        alias_lines.append(f"- `{m.group(1)}` -> `{m.group(2)}`")

alias_lines.append("- `watts` -> live RAPL power draw monitor (`viddy` + `watts-step.sh`)")
alias_lines.append("- `ai-on` / `ai-off` -> start/stop user `llama-server`")
replace_marker(Path("docs/context.md"), "ALIASES", "\n".join(alias_lines))

# 3. Сканируем опции mySystem.*
opt_lines = []
for nix_file in sorted(Path("nixos").rglob("*.nix")):
    txt = nix_file.read_text()
    for m in re.finditer(r"options\.(mySystem\.[a-zA-Z0-9_.]+)", txt):
        opt_lines.append(f"- `{m.group(1)}` (`{nix_file}`)")

if opt_lines:
    replace_marker(Path("docs/context.md"), "OPTIONS", "\n".join(sorted(set(opt_lines))))


# 4. Авто-экстракт хоткеев Sway и Niri в AGENTS.md
kb_lines = ["### Sway (`config/sway/config`)"]
sway_cfg = Path("config/sway/config")
if sway_cfg.exists():
    for line in sway_cfg.read_text().splitlines():
        s = line.strip()
        if s.startswith("bindsym "):
            parts = s.split()
            idx = 1
            while idx < len(parts) and parts[idx].startswith("--"):
                idx += 1
            if idx + 1 < len(parts):
                key, act = parts[idx], " ".join(parts[idx+1:])
                if any(x in key for x in ["Left", "Right", "Up", "Down"]) or re.search(r"\+[0-9]$", key):
                    continue
                kb_lines.append(f"- `{key}` -> `{act[:75]}`")

kb_lines.append("\n### Niri (`config/niri/config.kdl`)")
niri_cfg = Path("config/niri/config.kdl")
if niri_cfg.exists():
    for m in re.finditer(r"^\s*((?:Mod|Print|Ctrl|Alt|XF86)[A-Za-z0-9+_-]+)\s*(?:repeat=false\s*|allow-when-locked=true\s*|allow-inhibiting=false\s*)*\{\s*([^;\}]+)", niri_cfg.read_text(), re.MULTILINE):
        key, act = m.group(1), m.group(2).strip()
        if any(x in key for x in ["Left", "Right", "Up", "Down"]) or re.search(r"\+[0-9]$", key):
            continue
        kb_lines.append(f"- `{key}` -> `{act[:75]}`")

replace_marker(Path("AGENTS.md"), "KEYBINDS", "\n".join(kb_lines))

```

## `scripts/tp-tui.py`
```py
#!/usr/bin/env python3
import curses, json, os, re, subprocess, time
from pathlib import Path

REPO = Path(__file__).resolve().parent.parent
C_SRC = REPO / "nixos/hosts/scripts/trackpoint-smooth.c"
THIN_NIX = REPO / "nixos/hosts/thin/default.nix"
TMP_BIN = "/tmp/tp-tui-bin"

TABS = [
    ("Speed", [
        ("base",            "Base Speed",     3.48, 0.50, 6.00, 0.05, 0.25, False),
        ("slope",           "Accel Slope",    0.93, 0.00, 3.00, 0.05, 0.25, False),
        ("power",           "Curve Power",    1.10, 0.30, 2.50, 0.05, 0.25, False),
        ("knee",            "Knee Threshold", 0.00, 0.00, 5.00, 0.05, 0.25, False),
        ("max-gain",        "Max Gain Clamp",  15.6,  2.0, 25.0,  0.5,  2.0, False),
        ("scale",           "Output Scale",   0.10, 0.10, 2.00, 0.05, 0.25, False),
    ]),
    ("Inertia", [
        ("alpha",           "EMA Smoothing",  0.30, 0.05, 1.00, 0.05, 0.25, False),
        ("dyn-alpha",       "Dynamic Alpha",  0.25, 0.00, 1.00, 0.05, 0.20, False),
        ("release-brake",   "Release Brake",  0.55, 0.00, 1.00, 0.05, 0.20, False),
        ("phase-lead",      "Phase Lead",     0.25, 0.00, 1.00, 0.05, 0.20, False),
        ("trend-lead",      "Trend Lead",     0.20, 0.00, 1.00, 0.05, 0.20, False),
        ("dt-weight",       "dt Weighting",   0.40, 0.00, 1.00, 0.05, 0.20, False),
    ]),
    ("Vector", [
        ("deadzone",        "Deadzone",       0.00, 0.00, 3.00, 0.05, 0.25, False),
        ("micro-step",      "Micro-Step Lock",0.73, 0.00, 1.00, 0.05, 0.20, False),
        ("vec-smooth",      "Vector Angle",   0.73, 0.00, 1.00, 0.05, 0.20, False),
        ("ortho-damp",      "Ortho Corridor", 0.49, 0.00, 1.00, 0.05, 0.20, False),
        ("spline-up",       "Spline Upscale", 0.60, 0.00, 1.00, 0.05, 0.20, False),
        ("snapback-ms",     "Snapback (ms)",    35,    0,   80,    5,   15, True),
    ]),
    ("Hardware", [
        ("y-ratio",         "Y-Axis Ratio",   0.50, 0.50, 2.00, 0.05, 0.25, False),
        ("up-boost",        "Up Boost",       1.00, 0.60, 1.40, 0.02, 0.10, False),
        ("right-boost",     "Right Boost",    1.00, 0.60, 1.40, 0.02, 0.10, False),
        ("scroll-speed",    "Hi-Res Scroll",  0.25, 0.00, 3.00, 0.01, 0.10, False),
        ("mid-debounce-ms", "Mid Debounce ms",  40,    0,  150,    5,   20, True),
        ("mid-max-ms",      "Mid Click Max",   260,  100,  600,   20,   60, True),
        ("hz",              "Frequency (Hz)",  240,   60,  500,   10,   50, True),
    ]),
]

ALL_PARAMS = [item for _, items in TABS for item in items]
INT_KEYS = {k for k, _, _, _, _, _, _, is_int in ALL_PARAMS if is_int}

PRESETS = {
    "1": ("Active",    {"base": 3.48, "slope": 0.93, "power": 1.10, "knee": 0.00, "max-gain": 15.6, "scale": 0.10, "alpha": 0.30, "dyn-alpha": 0.25, "release-brake": 0.55, "phase-lead": 0.25, "trend-lead": 0.20, "dt-weight": 0.40, "deadzone": 0.00, "micro-step": 0.73, "vec-smooth": 0.73, "ortho-damp": 0.49, "spline-up": 0.60, "snapback-ms": 35, "y-ratio": 0.50, "up-boost": 1.00, "right-boost": 1.00, "scroll-speed": 0.25, "mid-debounce-ms": 40, "mid-max-ms": 260, "hz": 240}),
    "2": ("Balanced",  dict(hz=250, alpha=0.41, **{"dyn-alpha":0.20}, base=2.50, slope=0.98, power=0.88, **{"max-gain":12.0, "deadzone":0.0, "y-ratio":1.15, "scale":0.35})),
    "3": ("Flat",      dict(hz=250, alpha=0.40, **{"dyn-alpha":0.10}, base=2.40, slope=0.08, power=1.00, **{"max-gain":4.0, "deadzone":0.0, "y-ratio":1.15, "scale":0.25})),
    "4": ("Precision", dict(hz=250, alpha=0.26, **{"dyn-alpha":0.35}, base=1.80, slope=0.35, power=0.75, **{"max-gain":6.2, "deadzone":0.0, "y-ratio":1.15, "scale":0.25})),
}

TAB_MORPHS = {
    0: [
        ("Linear-Gain", [
            (0,   dict(knee=0.00, base=2.10, slope=0.25, power=0.85, **{"max-gain":6.5,  "scale":0.30})),
            (50,  dict(knee=0.00, base=3.15, slope=0.45, power=0.98, **{"max-gain":9.1,  "scale":0.50})),
            (100, dict(knee=0.00, base=3.60, slope=1.10, power=1.15, **{"max-gain":18.0, "scale":0.55})),
        ]),
        ("Sniper-Knee", [
            (0,   dict(knee=2.20, base=1.80, slope=0.20, power=0.85, **{"max-gain":5.5,  "scale":0.25})),
            (50,  dict(knee=1.40, base=2.60, slope=0.40, power=0.95, **{"max-gain":8.5,  "scale":0.40})),
            (100, dict(knee=0.70, base=3.40, slope=0.65, power=1.05, **{"max-gain":12.0, "scale":0.50})),
        ]),
        ("Exponential", [
            (0,   dict(knee=0.00, base=1.85, slope=0.45, power=1.15, **{"max-gain":8.0,  "scale":0.30})),
            (50,  dict(knee=0.00, base=2.25, slope=1.30, power=1.55, **{"max-gain":18.0, "scale":0.40})),
            (100, dict(knee=0.00, base=2.55, slope=2.30, power=2.00, **{"max-gain":28.0, "scale":0.50})),
        ]),
    ],
    1: [
        ("Silky-Clamp", [
            (0,   dict(alpha=0.20, **{"dyn-alpha":0.10, "release-brake":0.30, "phase-lead":0.10, "trend-lead":0.05, "dt-weight":0.70})),
            (50,  dict(alpha=0.30, **{"dyn-alpha":0.25, "release-brake":0.55, "phase-lead":0.25, "trend-lead":0.20, "dt-weight":0.40})),
            (100, dict(alpha=0.45, **{"dyn-alpha":0.45, "release-brake":0.80, "phase-lead":0.40, "trend-lead":0.35, "dt-weight":0.15})),
        ]),
        ("Zero-Lag", [
            (0,   dict(alpha=0.28, **{"dyn-alpha":0.25, "release-brake":0.50, "phase-lead":0.25, "trend-lead":0.20, "dt-weight":0.30})),
            (50,  dict(alpha=0.42, **{"dyn-alpha":0.45, "release-brake":0.75, "phase-lead":0.50, "trend-lead":0.45, "dt-weight":0.10})),
            (100, dict(alpha=0.65, **{"dyn-alpha":0.70, "release-brake":0.95, "phase-lead":0.75, "trend-lead":0.65, "dt-weight":0.00})),
        ]),
    ],
    2: [
        ("Rail-Assist", [
            (0,   dict(**{"micro-step":0.00, "vec-smooth":0.20, "ortho-damp":0.00, "spline-up":0.20})),
            (50,  dict(**{"micro-step":0.55, "vec-smooth":0.65, "ortho-damp":0.35, "spline-up":0.50})),
            (100, dict(**{"micro-step":1.00, "vec-smooth":0.85, "ortho-damp":0.70, "spline-up":0.75})),
        ]),
    ],
}

def get_morph_name(tab_idx, mode_idx):
    modes = TAB_MORPHS.get(tab_idx, ())
    if not modes:
        return ""
    entry = modes[mode_idx % len(modes)]
    return entry[0]

def apply_tab_morph(vals, tab_idx, pct, mode_idx):
    modes = TAB_MORPHS.get(tab_idx, ())
    if not modes:
        return
    pct = max(0, min(100, int(pct)))
    entry = modes[mode_idx % len(modes)]
    nodes = entry[1]
    p0, n0 = nodes[0] if pct <= 50 else nodes[1]
    p1, n1 = nodes[1] if pct <= 50 else nodes[2]
    t = (pct - p0) / float(p1 - p0)
    t = t * t * (3.0 - 2.0 * t)
    for k in n0:
        v = n0[k] + (n1[k] - n0[k]) * t
        vals[k] = round(v, 1) if k == "max-gain" else round(v, 2)

def load_current():
    vals = {k: d for k, _, d, *_ in ALL_PARAMS}
    tm_pct = {0: 50, 1: 50, 2: 50}
    tm_mode = {0: 0, 1: 0, 2: 0}
    env_file = Path("/var/lib/trackpoint-smooth/profile.env")
    if env_file.exists():
        raw = env_file.read_text()
        m_state = re.search(r"^TP_TUI_STATE='([^']+)'", raw, re.MULTILINE)
        if m_state:
            try:
                st = json.loads(m_state.group(1))
                st_pct = st.get("tm_pct", {})
                st_mode = st.get("tm_mode", {})
                for ti in (0, 1, 2):
                    if str(ti) in st_pct: tm_pct[ti] = int(st_pct[str(ti)])
                    if str(ti) in st_mode: tm_mode[ti] = int(st_mode[str(ti)])
                for k, v in st.get("vals", {}).items():
                    if k in vals:
                        vals[k] = int(v) if k in INT_KEYS else float(v)
                return tm_pct, tm_mode, vals
            except Exception:
                pass
    sources = ([env_file.read_text()] if env_file.exists() else []) + ([THIN_NIX.read_text()] if THIN_NIX.exists() else [])
    if sources:
        txt = sources[0]
        for k in vals:
            m = re.search(rf"--{k}\s+([0-9.]+)", txt)
            if m:
                vals[k] = int(float(m.group(1))) if k in INT_KEYS else float(m.group(1))
    return tm_pct, tm_mode, vals

def build_flags(vals):
    parts = []
    for k, _, _, _, _, _, _, is_int in ALL_PARAMS:
        if is_int:
            parts.append(f"--{k} {int(vals[k])}")
        elif k == "max-gain":
            parts.append(f"--{k} {vals[k]:.1f}")
        else:
            parts.append(f"--{k} {vals[k]:.2f}")
    return " ".join(parts)

def apply_live(vals):
    subprocess.run(["sudo", "systemctl", "stop", "trackpoint-smooth"], stderr=subprocess.DEVNULL)
    subprocess.run(["sudo", "pkill", "-9", "-x", "tp-tui-bin"], stderr=subprocess.DEVNULL)
    cmd = ["sudo", TMP_BIN] + build_flags(vals).split()
    subprocess.Popen(cmd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    time.sleep(0.20)

def save_to_repo(tm_pct, tm_mode, vals):
    flags = build_flags(vals)
    state_json = json.dumps({"tm_pct": tm_pct, "tm_mode": tm_mode, "vals": vals}, separators=(",", ":"))
    env_payload = f'TP_ARGS="{flags}"\nTP_TUI_STATE=\'{state_json}\'\n'
    subprocess.run(["sudo", "mkdir", "-p", "/var/lib/trackpoint-smooth"], stderr=subprocess.DEVNULL)
    subprocess.run(["sudo", "install", "-m", "0755", TMP_BIN, "/var/lib/trackpoint-smooth/trackpoint-smooth"], stderr=subprocess.DEVNULL)
    subprocess.run(
        ["sudo", "tee", "/var/lib/trackpoint-smooth/profile.env"],
        input=env_payload.encode(),
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )
    if THIN_NIX.exists():
        t_nix = THIN_NIX.read_text()
        t_nix = re.sub(r'(?:--engine\s+v[12]\s+)?--hz\s+\d+[^"\';]*', flags, t_nix, count=1)
        THIN_NIX.write_text(t_nix)

def safe_addstr(win, y, x, text, attr=0):
    h, w = win.getmaxyx()
    if 0 <= y < h and x < w:
        try: win.addstr(y, x, text[:max(0, w - x - 1)], attr)
        except curses.error: pass


PARAM_HELP = {
    "morph": [
        "Локальный морф вкладки (0..100%):",
        "0% [мягко/точно] --- 100% [остро]",
        "Меняет только параметры текущей",
        "вкладки, не сбивая остальные.",
        "Клавиша m: профиль кривой:",
        "1:Speed -> Linear / Sniper / Exp",
        "2:Inertia -> Silky / Zero-Lag",
        "3:Vector -> Rail-Assist",
    ],
    "base": [
        "Стартовая полка (Base Speed):",
        "gain = BASE + slope * mag^power",
        "Определяет ход при легком касании:",
        "2.0-2.6: ювелирный старт (1-2 пкс)",
        "3.0-3.5: быстрый подхват с места",
        "> 4.0 (при Scale 0.45): риск",
        "  перепрыгнуть 1 пкс при наводке.",
    ],
    "slope": [
        "Наклон разгона (Accel Slope):",
        "  ^ gain   / (высокий slope)",
        "  |      /  __ (низкий slope)",
        "  +----------> сила нажатия",
        "0.00: плоская скорость без разгона",
        "0.35-0.65: мягкий подхват на ходе",
        "> 1.20: мощный флик при нажиме.",
    ],
    "power": [
        "Форма кривой (mag / 1.5)^power:",
        "  p<1: выпуклая  |  p>1: вогнутая",
        "  (быстрый старт)  (спокойный низ)",
        "0.65-0.85: легко страгивать,",
        "  спокойно сверху.",
        "1.00: строго линейный рост.",
        "1.40-2.00: точный низ + резкий верх.",
    ],
    "knee": [
        "Порог двухзонной кривой (Knee):",
        "  gain |        / (турбо-зона)",
        "       |_______/  <-- Knee",
        "       +-------------> усилие",
        "0.00: разгон начинается с нуля.",
        "1.2-2.2: до порога скорость равна",
        "  ровно Base (плато для наводки).",
    ],
    "max-gain": [
        "Потолок множителя (Max Clamp):",
        "       |    _______ <-- Max Gain",
        "  gain |   /",
        "       +--/-----------> усилие",
        "Срезает пики при резком ударе.",
        "5.0-7.5: жесткий контроль в окне.",
        "12.0-25.0: свободный перелет.",
    ],
    "scale": [
        "Финишный масштаб (Output Scale):",
        "Умножает итог перед Wayland.",
        "Независим от Sway / Niri / DE.",
        "0.25-0.30: 1 тик = строго 1 пкс.",
        "0.40-0.50: сбалансированный ход.",
        "Совет: сначала настрой Scale,",
        "затем подгоняй Base Speed.",
    ],
    "alpha": [
        "Базовая инерция (EMA Smoothing):",
        "Доля пути, проходимая за 1 тик:",
        "0.18-0.25: бархатный, вязкий ход,",
        "  гасит микро-дрожание пальца.",
        "0.30-0.42: золотая середина.",
        "0.60-1.00: сухой отклик без",
        "  остаточного доезда.",
    ],
    "dyn-alpha": [
        "Динамическая Alpha (на бросках):",
        "  медленно -> alpha (мягко)",
        "  бросок   -> до 0.86 (без киселя)",
        "Снимает вязкость на фликах,",
        "сохраняя плавность на наводке.",
        "0.00: статичная alpha.",
        "0.25-0.45: оптимум под X390.",
    ],
    "release-brake": [
        "Тормоз отпускания (Attack/Release):",
        "Палец снят (>14 мс) -> alpha",
        "резко растет до 0.92:",
        "  движение: ~~~~> (плавно)",
        "  стоп:     ~~~~| (как вкопанный)",
        "0.00: обычный выбег EMA.",
        "0.55-0.85: убирает проскок цели.",
    ],
    "phase-lead": [
        "Упреждение фазы (Phase Lead):",
        "  палец:  ----->",
        "  фильтр: --->   (+lead => ----->)",
        "Компенсирует задержку сглаживания",
        "на 1-2 тика по дельте импульса.",
        "0.00: выкл | 0.25-0.45: острый",
        "  отклик без резинового хвоста.",
    ],
    "trend-lead": [
        "Предиктор тренда (Holt alpha-beta):",
        "Оценивает ускорение потока и",
        "прогнозирует следующий шаг с",
        "автозатуханием при остановке.",
        "Позволяет снизить EMA до 0.20",
        "без ощущения тяжести курсора.",
        "0.00: выкл | 0.25-0.50: оптимум.",
    ],
    "dt-weight": [
        "Вес интервала тиков (dt Weight):",
        "Ослабляет редкие одиночные тики",
        "на медленной доводке (dt > 12мс):",
        "  плотно (8мс): 100% импульса",
        "  редко (35мс): мягкий микрошаг",
        "0.00: выкл | 0.40-0.75: шелковая",
        "  плавность на малых скоростях.",
    ],
    "deadzone": [
        "Мертвая зона датчика (Deadzone):",
        "Отсекает тики с mag <= dz.",
        "0.00: ловит каждый 1-пкс импульс.",
        "0.50-1.10: убирает фантомное",
        "  ползание курсора в покое,",
        "  если шляпка уставшая.",
    ],
    "micro-step": [
        "Попиксельный старт (Micro-Step):",
        "После паузы (>110 мс) первый",
        "слабый тик зажимается в 1 пкс:",
        "  [пауза] -> касание -> ровно 1 пкс",
        "  далее   -> полная кривая скорости",
        "0.00: выкл | 0.75-1.00: ювелирное",
        "  попадание в рамки и чекбоксы.",
    ],
    "vec-smooth": [
        "Радиальное сглаживание угла:",
        "  без: _/- (лесенка 1:0, 1:1)",
        "  с:   --- (ровная диагональ)",
        "Выравнивает вектор на пологих",
        "углах, автоматически отключаясь",
        "на резких поворотах и фликах.",
        "0.00: выкл | 0.60-0.80: оптимум.",
    ],
    "ortho-damp": [
        "Коридор доводки (Ortho Corridor):",
        "  курс:  ================>",
        "  дрожь:  ^v (гасится поперек)",
        "Подавляет боковое рыскание",
        "перпендикулярно курсу движения,",
        "не трогая продольную скорость.",
        "0.00: выкл | 0.35-0.65: рельсы.",
    ],
    "spline-up": [
        "Сплайн-апскейл (Catmull-Rom):",
        "Достраивает гладкую дугу по 3",
        "последним точкам датчика Elan,",
        "превращая ломаную в плавную",
        "кривую без срезания углов.",
        "0.00: ломаная | 0.45-0.65: дуга.",
    ],
    "snapback-ms": [
        "Защита от отскока (Anti-Snapback):",
        "После резкого броска резинка",
        "шляпки пружинит назад на 1 тик:",
        "  бросок ======> | <-- отскок",
        "Окно (мс) игнорирует этот тик.",
        "0: выкл | 30-45 мс: чистый стоп.",
    ],
    "y-ratio": [
        "Пропорция осей (Y-Axis Ratio):",
        "Множитель вертикали Y к X.",
        "1.00: 1:1 как отдает датчик.",
        "1.12-1.18: компенсирует широкий",
        "  экран 16:9 (круг пальцем =",
        "  ровный круг на мониторе).",
    ],
    "up-boost": [
        "Баланс вверх/вниз (Up Boost):",
        "Действует только при dy < 0.",
        "< 1.00 (0.85): ослабить толчок",
        "  от себя (на низкопрофильном).",
        "1.00: нейтрально (центр шкалы).",
        "> 1.00 (1.15): усилить ход вверх.",
    ],
    "right-boost": [
        "Баланс право/лево (Right Boost):",
        "Действует только при dx > 0.",
        "< 1.00 (0.90): приглушить право.",
        "1.00: нейтрально (центр шкалы).",
        "> 1.00 (1.12): компенсировать",
        "  отведение указательного пальца.",
    ],
    "scroll-speed": [
        "Плавный Hi-Res скролл (СКМ):",
        "120 ед. = 1 щелчок колеса.",
        "Встроена жесткая фиксация оси",
        "X или Y (не уводит вбок).",
        "0.00: выкл (отдать СКМ в DE).",
        "0.80-1.40: попиксельный ход.",
    ],
    "mid-debounce-ms": [
        "Антидребезг кнопки СКМ (мс):",
        "  контакт: [===_===] -> [=======]",
        "Склеивает микро-разрывы микрика",
        "под пробелом при ослаблении",
        "нажима во время скролла.",
        "55-75 мс: нет ложных вставок.",
    ],
    "mid-max-ms": [
        "Макс. время среднего клика (мс):",
        "  тап < 260 мс  -> средний клик",
        "  удержание > 260 мс -> отмена",
        "Защищает от случайной вставки",
        "PRIMARY-буфера, если зажал СКМ",
        "и передумал скроллить.",
    ],
    "hz": [
        "Частота опроса/вывода (Hz):",
        "Частота отправки микрошагов в",
        "Wayland (шаг EMA нормирован).",
        "240-250 Гц: кратно 60 Гц экрану",
        "  X390 (оптимум по CPU/плавности).",
        "480 Гц: ультра-дробление шага.",
    ],
}

def draw_help_panel(win, key, val):
    _, w = win.getmaxyx()
    start_x = 59
    if w <= start_x + 18:
        return
    box_w = min(42, w - start_x - 2)
    lines = PARAM_HELP.get(key, [])
    safe_addstr(win, 4, start_x, "+" + "-" * (box_w - 2) + "+", curses.color_pair(1))
    title = f" Info: {key} ({val}) "
    safe_addstr(win, 4, start_x + 2, title[:box_w - 4], curses.A_BOLD | curses.color_pair(1))
    for row in range(10):
        y = 5 + row
        text = lines[row] if row < len(lines) else ""
        padded = f" {text:<{box_w - 3}}"[:box_w - 2]
        safe_addstr(win, y, start_x, "|", curses.color_pair(1))
        safe_addstr(win, y, start_x + 1, padded, curses.A_BOLD if row == 0 else 0)
        safe_addstr(win, y, start_x + box_w - 1, "|", curses.color_pair(1))
    safe_addstr(win, 15, start_x, "+" + "-" * (box_w - 2) + "+", curses.color_pair(1))

def prompt_value(stdscr, label, current, vmin, vmax, is_int):
    h, w = stdscr.getmaxyx()
    safe_addstr(stdscr, h - 2, 2, " " * max(0, w - 4), 0)
    prompt = f"Enter {label} [{vmin}..{vmax}] (cur {current}): "
    safe_addstr(stdscr, h - 2, 2, prompt, curses.A_BOLD)
    curses.echo(); curses.curs_set(1); stdscr.refresh()
    try:
        raw = stdscr.getstr(h - 2, min(w - 12, 2 + len(prompt)), 16).decode("utf-8", errors="ignore").strip()
        if not raw: return None
        val = max(vmin, min(vmax, int(float(raw)) if is_int else float(raw.replace(",", "."))))
        return val if is_int else round(val, 4)
    except Exception: return None
    finally: curses.noecho(); curses.curs_set(0)

def main(stdscr):
    curses.curs_set(0); stdscr.keypad(True)
    if hasattr(curses, "set_escdelay"): curses.set_escdelay(25)
    curses.use_default_colors()
    curses.init_pair(1, curses.COLOR_CYAN, -1); curses.init_pair(2, curses.COLOR_GREEN, -1); curses.init_pair(3, curses.COLOR_YELLOW, -1)
    subprocess.run(["gcc", "-O2", str(C_SRC), "-lm", "-o", TMP_BIN], check=True)
    saved_pct, saved_mode, saved = load_current()
    tm_pct, tm_mode, vals = dict(saved_pct), dict(saved_mode), dict(saved)
    tab_idx, idx, dirty = 0, 0, False
    status = "Ready (4 tabs + local morph)"
    apply_live(vals)
    try:
        while True:
            _, base_params = TABS[tab_idx]
            has_morph = tab_idx in TAB_MORPHS
            params = ([("morph", "Morph (%)", 50, 0, 100, 1, 10, True)] + base_params) if has_morph else base_params
            idx %= len(params)
            stdscr.erase()
            safe_addstr(stdscr, 1, 2, "Elan TrackPoint Unified Tuner", curses.A_BOLD | curses.color_pair(1))
            safe_addstr(stdscr, 2, 2, "Tab: tab | m: morph mode | j/k: select | h/l: step | e: type", curses.A_DIM)
            safe_addstr(stdscr, 3, 2, "Enter: apply | 1-4: presets | r: reset | s: save to nix | q: quit", curses.A_DIM)
            safe_addstr(stdscr, 4, 2, "Tabs:", curses.color_pair(3))
            tx = 8
            for ti, (tname, _) in enumerate(TABS):
                tag = " " + tname + " "
                attr = (curses.A_REVERSE | curses.A_BOLD | curses.color_pair(1)) if ti == tab_idx else curses.A_DIM
                safe_addstr(stdscr, 4, tx, tag, attr)
                tx += len(tag) + 1
            for row_i, (key, label, _, vmin, vmax, step, big, is_int) in enumerate(params):
                v = tm_pct[tab_idx] if key == "morph" else vals[key]
                ratio = max(0.0, min(1.0, (v - vmin) / (vmax - vmin)))
                filled = int(round(ratio * 24))
                bar = "#" * filled + "-" * (24 - filled)
                v_str = f"{int(v):4d}" if is_int else f"{v:6.2f}"
                if key == "morph":
                    mname = get_morph_name(tab_idx, tm_mode[tab_idx])
                    label = f"Morph ({mname})"
                safe_addstr(stdscr, 6 + row_i, 2, f" {label:<18} [{bar}] {v_str} ", curses.A_REVERSE | curses.A_BOLD if row_i == idx else 0)
            cur_row = params[idx]
            cur_key = cur_row[0]
            cur_val = tm_pct[tab_idx] if cur_key == "morph" else vals[cur_key]
            draw_help_panel(stdscr, cur_key, cur_val)
            footer_y = 14
            p_bar = "  ".join("[" + k + "] " + v[0] for k, v in PRESETS.items())
            safe_addstr(stdscr, footer_y, 2, f"Presets: {p_bar}"[:55], curses.color_pair(3))
            safe_addstr(stdscr, footer_y + 1, 2, f"Status: {status}"[:55], curses.color_pair(3 if dirty else 2))
            stdscr.refresh()
            ch = stdscr.getch()
            if ch in (-1, curses.KEY_RESIZE): continue
            key, label, _, vmin, vmax, step, big, is_int = params[idx]
            if ch in (ord("q"), ord("Q"), 27): break
            elif ch in (9, ord("]")):
                tab_idx = (tab_idx + 1) % len(TABS); idx = 0
            elif ch in (curses.KEY_BTAB, ord("[")):
                tab_idx = (tab_idx - 1) % len(TABS); idx = 0
            elif ch in (ord("m"), ord("M")) and has_morph:
                m_idx = tm_mode[tab_idx] + 1
                tm_mode[tab_idx] = m_idx
                m_pct = tm_pct[tab_idx]
                apply_tab_morph(vals, tab_idx, m_pct, m_idx)
                mname = get_morph_name(tab_idx, m_idx)
                dirty = True; status = f"Morph: {mname} ({m_pct}%)"
            elif ch in (curses.KEY_UP, ord("k"), ord("K")): idx = (idx - 1) % len(params)
            elif ch in (curses.KEY_DOWN, ord("j"), ord("J")): idx = (idx + 1) % len(params)
            elif ch in (curses.KEY_LEFT, ord("h"), curses.KEY_SLEFT, ord("H")):
                cur = tm_pct[tab_idx] if key == "morph" else vals[key]
                nv = max(vmin, cur - (big if ch in (curses.KEY_SLEFT, ord("H")) else step))
                nv = int(round(nv)) if is_int else round(nv, 4)
                if key == "morph":
                    tm_pct[tab_idx] = nv
                    apply_tab_morph(vals, tab_idx, nv, tm_mode[tab_idx])
                else:
                    vals[key] = nv
                dirty = True; status = f"Pending: {label} = {nv}"
            elif ch in (curses.KEY_RIGHT, ord("l"), curses.KEY_SRIGHT, ord("L")):
                cur = tm_pct[tab_idx] if key == "morph" else vals[key]
                nv = min(vmax, cur + (big if ch in (curses.KEY_SRIGHT, ord("L")) else step))
                nv = int(round(nv)) if is_int else round(nv, 4)
                if key == "morph":
                    tm_pct[tab_idx] = nv
                    apply_tab_morph(vals, tab_idx, nv, tm_mode[tab_idx])
                else:
                    vals[key] = nv
                dirty = True; status = f"Pending: {label} = {nv}"
            elif ch in (ord("e"), ord("E")):
                cur = tm_pct[tab_idx] if key == "morph" else vals[key]
                nv = prompt_value(stdscr, label, cur, vmin, vmax, is_int)
                if nv is not None:
                    if key == "morph":
                        tm_pct[tab_idx] = nv
                        apply_tab_morph(vals, tab_idx, nv, tm_mode[tab_idx])
                    else:
                        vals[key] = nv
                    dirty = True; status = f"Pending: {label} = {nv}"
            elif ch in (10, 13, curses.KEY_ENTER): apply_live(vals); dirty = False; status = "Applied live!"
            elif 49 <= ch <= 52 and chr(ch) in PRESETS:
                pname, pvals = PRESETS[chr(ch)]; vals.update(pvals); apply_live(vals); dirty = False; status = f"Preset: {pname}"
            elif ch in (curses.KEY_BACKSPACE, 127, 8):
                if key == "morph":
                    tm_pct[tab_idx] = saved_pct[tab_idx]
                    tm_mode[tab_idx] = saved_mode[tab_idx]
                    apply_tab_morph(vals, tab_idx, tm_pct[tab_idx], tm_mode[tab_idx])
                else:
                    vals[key] = saved[key]
                dirty = True; status = f"Reset {label}"
            elif ch in (ord("r"), ord("R")):
                tm_pct, tm_mode, vals = dict(saved_pct), dict(saved_mode), dict(saved)
                apply_live(vals); dirty = False; status = "Reset to saved"
            elif ch in (ord("s"), ord("S")):
                if dirty: apply_live(vals); dirty = False
                save_to_repo(tm_pct, tm_mode, vals)
                saved_pct, saved_mode, saved = dict(tm_pct), dict(tm_mode), dict(vals)
                status = "Saved to thin/default.nix!"
    finally:
        subprocess.run(["sudo", "pkill", "-9", "-x", "tp-tui-bin"], stderr=subprocess.DEVNULL)
        if os.path.exists(TMP_BIN): os.remove(TMP_BIN)
        subprocess.run(["sudo", "systemctl", "start", "trackpoint-smooth"], stderr=subprocess.DEVNULL)

if __name__ == "__main__":
    curses.wrapper(main)

```


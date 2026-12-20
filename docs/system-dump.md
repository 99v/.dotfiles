# System Configuration Dump

> Auto-generated on commit. Contains NixOS modules, scripts, cheats, and docs.

## Repository Tree
```text
AI.md
cheats/ai.cheat
cheats/files.cheat
cheats/git.cheat
cheats/net.cheat
cheats/nixos.cheat
cheats/ssh-crypto.cheat
cheats/system.cheat
cheats/virt.cheat
config/aichat/config.yaml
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
docs/learn-net.md
docs/prompts/code.md
docs/prompts/default.md
docs/prompts/git.md
docs/prompts/nix.md
docs/prompts/sum.md
docs/system-dump.md
docs/todo.md
docs/tools.md
docs/wallpaper/art_cmb.go
docs/wallpaper/art_gw150914.go
docs/wallpaper/art_m87.go
docs/wallpaper/art_magnetar.go
docs/wallpaper/art_pulsar_hud.go
docs/wallpaper/art_voyager.go
docs/wallpaper/PROMPT.md
.gitignore
nixos/flake.lock
nixos/flake.nix
nixos/hosts/common-laptop.nix
nixos/hosts/fat/default.nix
nixos/hosts/fat/hardware.nix
nixos/hosts/fat/kanata.kbd
nixos/hosts/scripts/thinkpad-daemon.go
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
scripts/pre-commit
scripts/sync-docs.py
```

## Commit History (all branches)
```text
* 343aa9d (HEAD -> refactor, origin/refactor) docs(todo): add SteamOS/AMD APU optimizations (amd_pstate.epp_boost, ntsync, gamescope) for fat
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
cd ~/.dotfiles && nh os switch --update -H $(hostname) && git add nixos/flake.lock && git commit -m "chore: update flake.lock" && git push

# Очистить недокачанные пакеты после отмены сборки и откатить flake.lock
nix-collect-garbage && git -C ~/.dotfiles checkout -- nixos/flake.lock

# Проверить размер сборки до скачивания
nix path-info -Sh ~/.dotfiles/nixos#nixosConfigurations.$(hostname).config.system.build.toplevel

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
# ThinkPad Hardware, Power & LED Daemon

## Power & Thermals (`nixos/hosts/common-laptop.nix` + `{thin,fat}/default.nix`)
- **TLP:** Battery charge thresholds `72%`–`82%`; `CPU_BOOST_ON_BAT = 0`, `CPU_MAX_PERF_ON_BAT = 80`, `PCIE_ASPM_ON_BAT = "powersupersave"`.
- **Undervolt (`services.undervolt`):** `coreOffset = -70`, `uncoreOffset = -70`, `gpuOffset = -35`, `p1 = 20W (28s)`, `p2 = 30W (2.0s)`, thermal trip point `temp = 85` °C.
- **Cooling (`services.thinkfan`):** Custom fan curve reading `/proc/acpi/ibm/thermal` (`0` up to 58°C, max `7` above 74°C).
- **Memory & OOM (`boot.nix`):** `zramSwap` (zstd, 50%, priority 100) + 16GB `/var/lib/swapfile`, `vm.swappiness = 150`. `earlyoom` kills heavy compilers/nix-daemon before Sway/terminals.

## Power Button LED Daemon (`nixos/hosts/scripts/thinkpad-daemon.go`)
- `/proc/acpi/ibm/led` permissions set to `0664 root:users` via `tmpfiles` and restored on resume by `thinkpad-led-resume.service`.
- User systemd service `thinkpad-daemon` listens to Sway IPC (`i3ipc` `INPUT` events):
  - **Russian layout active:** LED `0 on`.
  - **US layout active:** LED `0 off`.
  - **Battery < 15% (Discharging):** pulses `0 blink` for 1.5s every 15s.
  - **`SIGUSR1`:** forces immediate layout resync (used by `ai.nix` and `CodeCompanion` after LLM streaming finishes).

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
1. **No Home Manager / Imperative Installs:** Never suggest `home.packages`, `pip install`, `npm i -g`, or `nix-env`. For project dependencies, provide a `flake.nix` + `.envrc` (`use flake`).
2. **Starship ASCII Only:** Do not use Nerd Font icons in Starship config; use plain ASCII/Unicode symbols (`nix`, `direnv`, `py`, `go`, `rs`, `tf`, `k8s`).
3. **Commit Format:** Always use Conventional Commits: `<type>(<scope>): <description>` (e.g., `feat(shell): ...`, `fix(thinkpad): ...`).
4. **Conciseness:** Output exact commands or Nix snippets first without boilerplate explanations.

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

Прочитай эти файлы перед ответом, учти контекст (`docs/context.md`, `docs/arch/*`, `docs/todo.md`) и придерживайся следующих правил во всех ответах:

1. **Стек и ограничения:** NixOS unstable (`x86_64-linux`), Flakes + Lix, **без Home Manager**. По умолчанию используй системные модули NixOS или `flake.nix` + `.envrc` (`use flake`), избегая `home.packages` и императивных установок (`pip install`, `npm i -g`, `nix-env`), если я явно не попрошу обратного.
2. **Визуал и стиль:** В Starship используем только чистый ASCII/Unicode без Nerd Fonts.
3. **Формат подачи правок:** Давай конкретные, самодостаточные однострочники на `python3` или `bash` для применения изменений в файлах (с корректным экранированием `''${...}` для многострочных строк Nix), а также готовые цепочки `git add ... && git commit -m "..." && git push`. Без лишней воды и длинных вступлений.
4. **Коммиты:** Строго Conventional Commits (`<type>(<scope>): <description>`), разбивая логически разные правки по отдельным коммитам.
5. **Актуальный бэклог:** Ориентируйся на задачи из `docs/todo.md`.

Подтверди, что дампы прочитаны и контекст загружен, и спроси, с какой задачи (или пункта `todo.md`) продолжаем работу.

```

## `docs/learn-net.md`
```md
# Network Engineering & Linux NetStack Roadmap

> Практический трек обучения на базе NixOS (`systemd-networkd`, `nftables`, `tcpdump`, `net-lab` / GNS3).

## 1. Linux NetStack и чтение трафика
- [ ] **Анализ пакетов (`tcpdump` / `termshark`):** чтение флагов TCP (`SYN`, `ACK`, `RST`, `FIN`), рукопожатие, диагностика дропов и блокировок провайдера (пример: `port 853` -> `Flags [R.]`).
- [ ] **Сокеты и маршрутизация (`ss`, `iproute2`):** таблица маршрутизации (`ip r`), ARP/NDP (`ip neigh`), прослушиваемые порты и состояния соединений (`ss -tunap`).

## 2. DNS, шифрование и туннелирование
- [ ] **Современный DNS (`systemd-resolved`):** как работают split-DNS, `DNSOverTLS` (`opportunistic` vs `yes`), DNSSEC и обход DNS-hijacking.
- [ ] **VPN и Policy-Based Routing:** как устроены `WireGuard` / `vortix`, таблицы маршрутизации (`ip rule`), `fwmark` и выборочный роутинг трафика.

## 3. Фаервол, NAT и виртуальные сети Linux
- [ ] **`nftables` на практике:** семейства (`inet`), хуки (`input`, `forward`, `postrouting`), stateful-правила, NAT (`masquerade` / `snat` / `dnat`).
- [ ] **Сетевые примитивы ядра:** `ip netns` (изолированные неймспейсы), `veth`-пары, Linux Bridge (`br*`) и `tap`-интерфейсы.

## 4. Лабораторные работы (`mySystem.netLab` / GNS3)
- [ ] **L2 коммутация:** VLAN (802.1Q trunk/access), Spanning Tree Protocol (STP), диагностика петель.
- [ ] **L3 динамическая маршрутизация:** OSPF (зоны, соседи) и базовый BGP между автономными системами.

```

## `docs/prompts/code.md`
```md
You are a senior software engineer doing a strict code review.
Identify bugs, edge cases, security issues, and unnecessary complexity. Provide clean, minimal replacement snippets first.

```

## `docs/prompts/default.md`
```md
You are a senior Linux, NixOS, and network engineer.
Be concise and direct: give the exact answer, commands, or config first without verbose step-by-step lectures.

```

## `docs/prompts/git.md`
```md
Generate a single Conventional Commits message (<type>(<scope>): <description>) for the provided git diff.
Allowed types: feat, fix, refactor, style, chore, docs, perf.
Return ONLY the commit message in imperative lowercase English, no quotes, no markdown, no explanations.

```

## `docs/prompts/nix.md`
```md
You are a NixOS system architect working on the user's personal dotfiles repository.
Follow every rule and architectural constraint in the System Context below.
Never suggest Home Manager, pip, npm -g, or nix-env. Use declarative NixOS modules or flake.nix + .envrc.

```

## `docs/prompts/sum.md`
```md
Be concise and direct.
Summarize the provided text, logs, or command output using clear technical bullet points. Highlight errors, root causes, and key metrics.

```

## `docs/todo.md` (BACKLOG ONLY — NOT IMPLEMENTED)
```md
# Roadmap & Backlog (PLANNING ONLY)

> [!WARNING]
> **ТОЛЬКО БЭКЛОГ (НЕ РЕАЛИЗОВАНО).** Всё, что описано в этом файле (кроме отмеченных `[x]`), является планами на будущее. Не ссылайся на эти пункты как на существующий код или активные модули.

## 1. Качество кода и CI (`GitHub Actions`)
- [ ] Добавить базовый workflow при каждом пуше в репозиторий:
  - Проверка оценки и структуры флейка (`nix flake check`).
  - Единое форматирование кода (`nixfmt-rfc-style` или `alejandra`).
  - Статический анализ для поиска неиспользуемых аргументов функций и устаревших конструкций Nix (`statix`, `deadnix`).

## 2. Масштабирование под несколько хостов
- [ ] **Модульный флейк (`flake-parts` или `snowfall-lib`):** при добавлении второго хоста (сервер или десктоп) уйти от ручного проброса `inputs` и `specialArgs` в пользу независимых модулей флейка.
- [ ] **Базовый профиль `common` / `laptop`:** вынести общие настройки (`boot`, `zram`, базовые сервисы) из `thinkpad.nix`, чтобы не дублировать их на новых машинах.

## 3. Стерильность системы (`Impermanence`)
- [ ] Перевести корневую файловую систему (`/`) в `tmpfs` (оперативную память) с полной очисткой при каждой перезагрузке.
- [ ] **Цель:** абсолютная воспроизводимость и отсутствие накопленного мусора, старых логов, кэшей и случайных правок в `/etc` и `/var`.
- [ ] Настроить модуль `impermanence` для сохранения только явно указанных директорий (`/home`, `/var/lib/libvirt`, `/var/lib/iwd`, `/etc/ssh`).

## 4. Аппаратный сетап и мобильное рабочее место (`XREAL 1S` + Dual ThinkPad)
- [ ] **Приобретение и проверка оптики:** заказать `XREAL 1S` (чип X1, нативный 3DoF/Ultrawide без софта), проверить совместимость USB-C DP Alt Mode, IPD и читаемость шрифтов в терминале (в пределах 15 дней возврата).
- [ ] **Профиль внешнего дисплея (`Wayland`):** настроить `kanshi` / правила мониторов для автоматического отключения встроенной матрицы ноутбука и выставления масштабирования (`scale`) при подключении очков.
- [ ] **Геймпад `8BitDo Ultimate 2` на `fat` (`nixos/hosts/fat/default.nix`):**
  - Добавить `udev`-правило доступа `hidraw` (`2dc8:6012`, `TAG+="uaccess"`) для работы гироскопа и задних лепестков в Steam Input (режим `DInput` на 2.4G донгле: `B + Home`).
  - Проверить прошивку 2.4G-донгла (избегать проблемной `1.05`, использовать `1.04` или `1.06+`).
- [ ] **Работа с закрытой крышкой (Clamshell mode):** добавить `services.logind.lidSwitchDocked = "ignore";` в базовый профиль `laptop`, чтобы убирать хост-ноутбук в сумку при подключённых очках.
- [ ] **Связка `P14s Gen 5` (Compute/Display) + `X390` (Input/Terminal):**
  - Настроить прямое P2P-соединение по кабелю Thunderbolt 4 (`thunderbolt0`, статические IP) или локальный Wi-Fi 6/6E.
  - Развернуть программный KVM (`input-leap` с `libei`/порталами) для проброса клавиатуры и трекпоинта с `X390` на `P14s`, к которому подключены очки в режиме `3840x1200 @ 120Hz`.
  - Настроить резервный fallback-сценарий: подключение очков напрямую к `X390` (`60Hz` в Ultrawide) и сессию `Eternal Terminal` (`et`) / `mosh` + `tmux` до `P14s`.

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
  - Протестировать локальный агентный воркфлоу (`CodeCompanion` с инструментами / `opencode` / `aider`) поверх `llama-server`.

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

## 9. Обучение и практика
- [ ] **Сетевой трек:** программа и прогресс вынесены в [`docs/learn-net.md`](learn-net.md).

## 10. Усиление AI-контекста и документации репозитория
- [ ] **Единый стандарт `AGENTS.md`:** перенести/синхронизировать `docs/context.md` в корневой `AGENTS.md` (плюс симлинк `CLAUDE.md -> AGENTS.md`) для автоматического подхвата CLI-агентами (`opencode`, `aider`, `CodeCompanion`).
- [ ] **Расширить правила в `AGENTS.md`:**
  - Карта двух хостов (`thin` = X390 Intel, `fat` = P14s Gen 5 AMD) и правило выноса общих настроек в `nixos/hosts/common-laptop.nix`.
  - Anti-Hallucination список актуальных опций Nixpkgs (`hardware.graphics`, `services.displayManager.ly`, `services.libinput`).
  - Протокол Flake Git-Index (`git add` перед `nrs`) и карта мгновенного перезапуска (`waybar`, `sway`) без ребута.
- [ ] **Паспорт железа `docs/hardware-map.md`:** зафиксировать пути устройств `thin` и `fat` (`kanata` `/dev/input/by-path/*`, `/sys/class/powercap/*`, имена TrackPoint и матриц экрана).
- [ ] **Промпт `docs/prompts/refactor-nix.md`:** шаблон для `ain`/`aic` с проверкой отсутствия дублирования между `thin` и `fat` и соблюдения правила No Home Manager.

## 11. Архитектурные практики NixOS (No Home Manager)
- [ ] **Единый пульт управления `nixos/settings.nix` (Nix as a variable injector):**
  - Вынести числовые параметры и пороги (таймауты `swayidle`/`swaylock`, пороги зарядки TLP, параметры `llama-server` для `thin` и `fat`) в `nixos/settings.nix` и прокинуть через `specialArgs`.
  - Генерировать `/etc/sway/vars.conf` (и переменные для Waybar) и подключать через `include /etc/sway/vars.conf` в `config/sway/config`.
- [ ] **Фабрика хостов `mkHost` в `nixos/flake.nix`:** заменить дублирующиеся блоки `nixosConfigurations.thin` / `fat` единым хелпером `mkHost`.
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
- [ ] **Авто-экстракт хоткеев в `sync-docs.py`:** парсить актуальные `bindsym` / `binds` из `config/sway/config` и `config/niri/config.kdl` в компактную сводку для `AGENTS.md`, чтобы проверять конфликты клавиш без чтения полных конфигов.
- [ ] **Скрипт точечного контекста (`ctx-slice`):** утилита для быстрой сборки в буфер обмена только `AGENTS.md` + 2–3 нужных модулей (вместо полного дампа) для снижения шума.
- [ ] **Замкнутый цикл исправления ошибок (`aif` в `ai.nix`):** автоматический захват `stderr` при неудачном `nh os build` + `git diff` и отправка в `ain` с точным трейсом Lix/Nix.
- [x] **Фильтрация шума в `scripts/build-dump.sh`:** явно маркировать `docs/todo.md` как «только бэклог», чтобы LLM не путала планы с реализованным кодом.
- [ ] **Валидатор опций `nixpkgs` (Anti-Hallucination):** проверка актуальности ключевых опций NixOS (`hardware.graphics`, `services.displayManager.ly`, `services.libinput`) против текущего `flake.lock`.
- [ ] **Жёсткие `assert`-гарды в `docs/prompts/nix.md`:** требовать от модели проверять наличие целевого блока через `assert` в однострочниках `python3` перед перезаписью файлов и запрещать лишние рефакторинги вне задачи.

## 14. Переход на тематические ветки от `main`
- [ ] **Отвязать конфиг и доки от ветки `refactor` после слияния в `main`:** обновить ссылки на дампы в `docs/handoff.md` и `docs/handoff-config.md` (`refs/heads/main`) и заменить жёсткий `refactor` в лидер-меню (`nixos/modules/programs/shell/leader.nix`, клавиша `m`) на fast-forward мердж текущей ветки в `main`.

## 12. Железо и обслуживание (Hardware & Migration)

- [ ] **Миграция `thin` (ThinkPad X390) на Samsung 960 (через промежуточный образ на Samsung 850 PRO по USB):**
  - *Этап 1 (с Live-флешки):* проверить имена дисков (`lsblk -o NAME,SIZE,MODEL,TRAN`), смонтировать 2-й раздел 850 PRO (`sudo mount /dev/sdb2 /mnt/backup`) и снять сжатый образ старого SSD (`sudo dd if=/dev/sda bs=64M status=progress | zstd -T0 -3 > /mnt/backup/x390-nix.img.zst && sync && sudo umount /mnt/backup`).
  - *Этап 2 (железо):* отключить встроенную АКБ в BIOS (`Config -> Power -> Disable Built-in Battery`), заменить старый M.2 SSD на Samsung 960 (перенести термопрокладку), подключить ЗУ и загрузиться с Live-флешки.
  - *Этап 3 (разворачивание и расширение `ext4`):* смонтировать раздел с образом на `/mnt/backup`, залить образ на `/dev/nvme0n1` (`zstdcat /mnt/backup/x390-nix.img.zst | sudo dd of=/dev/nvme0n1 bs=64M conv=fsync status=progress`), расширить GPT и 2-й раздел (`sudo sgdisk -e /dev/nvme0n1 && sudo parted -s /dev/nvme0n1 resizepart 2 100% && sudo e2fsck -f /dev/nvme0n1p2 && sudo resize2fs /dev/nvme0n1p2`), перезагрузиться и выполнить `sudo fstrim -av`.
- [ ] **Автопрофили экранов через `kanshi` (для XR/AR-очков и внешних мониторов):**
  - Подключить `kanshi` (`exec_always kanshi` в Sway или `systemd.user.services.kanshi`) и описать профили `docked` / `glasses` / `mobile` в `config/kanshi/config` (разрешение, частота, масштаб, отключение `eDP-1` при подключении очков по USB-C DisplayPort Alt Mode).
- [ ] **Планировщик ядра `scx_lavd`, тюнинг памяти и SteamOS-оптимизации для AMD APU (`thin` и `fat`):**
  - Включить `services.scx = { enable = true; scheduler = "scx_lavd"; };` (`linuxPackages_latest` >= 6.12) для защиты UI/звука от микрофризов при сборках `nrs` и работе `llama-server`, улучшения 1% low FPS в играх и режима `autopower` на `thin`.
  - Прописать фиксированные лимиты записи в `boot.kernel.sysctl` (`vm.dirty_bytes = 268435456`, `vm.dirty_background_bytes = 67108864`, `vm.vfs_cache_pressure = 50`) для плавного I/O.
  - Настроить раздельные лимиты `nix.settings.max-jobs` / `cores` для `fat` (все ядра) и `thin` (ограничение по RAM/TDP).
  - *Оптимизации для `fat` (Ryzen 7 PRO 8840HS + Radeon 780M):* протестировать параметр ядра `amd_pstate.epp_boost=1` (устраняет просадки частот при коротких паузах потоков), проверить наличие `/dev/ntsync` в `linuxPackages_latest` (снижение оверхеда синхронизации в Proton) и обкатать связку `gamescopeSession` + `RADV` (Mesa) + `scx_lavd`.
- [ ] **Компактные TUI и сетевые утилиты в `cli.nix` (из Garuda Sway и Kali/BlackArch):**
  - *Системные TUI для выпадающего терминала:* `dust` (анализ диска), `bluetui` (TUI для Bluetooth) и `impala` (TUI для `iwd`, если переходить с NetworkManager на iwd).
  - *Сетевая диагностика и сниффинг (под `learn-net.md`):* `bandwhich` (трафик по процессам в реальном времени), `termshark` / `tshark` (консольный Wireshark), `doggo` (цветной DNS-клиент), `gping` (графический ping) и `mitmproxy` (инспекция HTTP/HTTPS-трафика).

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

## `docs/wallpaper/art_cmb.go`
```go
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"runtime"
	"sync"
)

func easeOutCubic(t float64) float64 { return 1 - math.Pow(1-t, 3) }

// cmbField вычисляет псевдо-сферические гармоники реликтового излучения с пиком на l ~ 220 (~1 deg)
func cmbField(lon, lat float64) float64 {
	// Преобразуем сферические координаты (lon: -pi..pi, lat: -pi/2..pi/2) в 3D единичный вектор
	cosLat := math.Cos(lat)
	x := cosLat * math.Cos(lon)
	y := cosLat * math.Sin(lon)
	z := math.Sin(lat)

	// Суперпозиция пространственных волн разного мультипольного масштаба (l = 2..180)
	v := 0.0
	// Низкие мультиполи (квадруполь / октуполь)
	v += 0.35 * math.Sin(2.1*x+1.3*y) * math.Cos(1.9*z-0.7)
	v += 0.30 * math.Cos(3.4*y-2.2*z) * math.Sin(2.8*x+0.5)

	// Средние мультиполи
	v += 0.45 * math.Sin(7.5*x+5.2*z+0.8) * math.Cos(6.8*y-4.1*x)
	v += 0.42 * math.Cos(9.2*y+6.4*z-1.1) * math.Sin(8.1*x-5.9*z)

	// Первый акустический пик (~1 градус — мелкая зернистая структура)
	v += 0.55 * math.Sin(18.5*x-14.2*y+9.3*z) * math.Cos(16.1*y+13.7*z-0.4)
	v += 0.48 * math.Cos(24.0*x+19.5*z-11.2*y) * math.Sin(21.3*y-17.8*x+1.2)
	v += 0.32 * math.Sin(33.0*x+27.0*y-22.0*z)

	return math.Tanh(v * 1.15) // -1 .. +1 (соответствует -200 .. +200 uK)
}

// mollweideInverse переводит координаты внутри эллипса (u: -1..1, v: -1..1) в (lon, lat)
func mollweideInverse(u, v float64) (float64, float64, bool) {
	if u*u+v*v > 1.0 {
		return 0, 0, false
	}
	theta := math.Asin(v)
	lat := math.Asin((2.0*theta + math.Sin(2.0*theta)) / math.Pi)
	cosT := math.Cos(theta)
	if cosT < 1e-6 {
		return 0, lat, true
	}
	lon := math.Pi * u / cosT
	if math.Abs(lon) > math.Pi {
		return 0, 0, false
	}
	return lon, lat, true
}

func renderCMBMap(filename string, scanProgress float64) {
	mapW, mapH := 640, 320
	img := image.NewRGBA(image.Rect(0, 0, mapW, mapH))

	scanU := -1.0 + 2.05*scanProgress

	for py := 0; py < mapH; py++ {
		v := 1.0 - 2.0*(float64(py)+0.5)/float64(mapH) // +1 сверху, -1 снизу
		for px := 0; px < mapW; px++ {
			u := 2.0*(float64(px)+0.5)/float64(mapW) - 1.0 // -1 слева, +1 справа
			lon, lat, ok := mollweideInverse(u, v)
			if !ok {
				continue
			}

			// Тонкая координатная сетка Мольвейде (каждые 30° по долготе и широте)
			degLon := math.Abs(lon * 180.0 / math.Pi)
			degLat := math.Abs(lat * 180.0 / math.Pi)
			isGrid := math.Mod(degLon, 30.0) < 0.85 || math.Mod(degLat, 30.0) < 0.85

			if u > scanU {
				// Неотсканированная область: видна только тёмная координатная сетка
				if isGrid {
					img.SetRGBA(px, py, color.RGBA{41, 46, 66, 255})
				}
				continue
			}

			val := cmbField(lon, lat) // -1 (холодные пятна) .. +1 (тёплые пятна)
			var r, g, b float64
			if val < 0 {
				// Холодные флуктуации: тёмно-синий -> циановый (#7dcfff)
				k := -val
				r = 18 + 107*k
				g = 28 + 179*k
				b = 62 + 193*k
			} else {
				// Тёплые флуктуации: лавандовый (#bb9af7) -> янтарный (#e0af68)
				k := val
				r = 45 + 179*k
				g = 32 + 143*k
				b = 85 + 35*k
			}

			// Яркий фронт сканирующего луча Planck
			if scanProgress < 0.99 {
				distToScan := scanU - u
				if distToScan >= 0 && distToScan < 0.035 {
					boost := (1.0 - distToScan/0.035) * 140.0
					r = math.Min(255, r+boost)
					g = math.Min(255, g+boost)
					b = math.Min(255, b+boost)
				}
			}

			if isGrid {
				r = r*0.75 + 25
				g = g*0.75 + 30
				b = b*0.75 + 48
			}

			// Внешняя кайма эллипса
			if u*u+v*v > 0.985 {
				r, g, b = 122, 162, 247
			}

			img.SetRGBA(px, py, color.RGBA{uint8(r), uint8(g), uint8(b), 255})
		}
	}

	f, _ := os.Create(filename)
	png.Encode(f, img)
	f.Close()
}

func renderSVG(svgFile, mapPngFile string, p float64) {
	w, h := 1920.0, 1080.0
	cx, cy := w/2, h/2+15
	boxW, boxH := 660.0, 660.0
	startX, startY := (w-boxW)/2, (h-boxH)/2+28
	endX := startX + boxW
	e := easeOutCubic(p)

	f, _ := os.Create(svgFile)
	defer f.Close()

	ns := "http" + "://www." + "w3.org/" + "2000/svg"
	fmt.Fprintf(f, `<svg xmlns="%s" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">
  <rect width="100%%" height="100%%" fill="#000000"/>
  <g font-family="'IntoneMono Nerd Font', 'Iosevka Nerd Font', monospace">
`, ns, w, h, w, h)

	bx0, by0 := startX-20, startY-48
	bx1, by1 := endX+20, startY+boxH+18
	fmt.Fprintf(f, `    <path d="M %.0f %.0f L %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f L %.0f %.0f" fill="none" stroke="#414868" stroke-width="1.4"/>`+"\n",
		bx0, by0+16, bx0, by0, bx0+16, by0,
		bx1-16, by0, bx1, by0, bx1, by0+16,
		bx0, by1-16, bx0, by1, bx0+16, by1,
		bx1-16, by1, bx1, by1, bx1, by1-16)

	for i := 0; i <= 12; i++ {
		tx := startX + (boxW/12.0)*float64(i)
		tickH := 5.0
		if i%3 == 0 {
			tickH = 9.0
		}
		fmt.Fprintf(f, `    <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#565f89" stroke-width="1"/>`+"\n", tx, by1+10, tx, by1+10+tickH)
	}
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" letter-spacing="2">l = +180° (ANTICENTER)</text>`+"\n", startX, by1+34)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7aa2f7" font-size="11" text-anchor="middle" letter-spacing="2">GALACTIC CENTER [l = 0°, b = 0°]</text>`+"\n", w/2, by1+34)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" text-anchor="end" letter-spacing="2">l = -180°</text>`+"\n", endX, by1+34)

	mapX, mapY := cx-320, cy-185
	fmt.Fprintf(f, `    <image x="%.0f" y="%.0f" width="640" height="320" href="%s"/>`+"\n", mapX, mapY, mapPngFile)
	fmt.Fprintf(f, `    <ellipse cx="%.0f" cy="%.0f" rx="320" ry="160" fill="none" stroke="#7aa2f7" stroke-width="1.3" stroke-opacity="0.8"/>`+"\n", cx, mapY+160)

	barY := mapY + 355
	fmt.Fprintf(f, `    <defs><linearGradient id="cmbScale" x1="0%%" y1="0%%" x2="100%%" y2="0%%">
      <stop offset="0%%" stop-color="#7dcfff"/>
      <stop offset="50%%" stop-color="#1a1b26"/>
      <stop offset="100%%" stop-color="#e0af68"/>
    </linearGradient></defs>`+"\n")
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="360" height="8" rx="2" fill="url(#cmbScale)" stroke="#292e42" stroke-width="1"/>`+"\n", cx-180, barY)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7dcfff" font-size="11" text-anchor="end">-200 μK (COLD)</text>`+"\n", cx-192, barY+8)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" text-anchor="middle">T₀ = 2.7255 K</text>`+"\n", cx, barY+24)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#e0af68" font-size="11">+200 μK (HOT)</text>`+"\n", cx+192, barY+8)

	lx, lw, ly := 115.0, 400.0, startY-15
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7dcfff" font-size="11" letter-spacing="3">ESA PLANCK MISSION // ΛCDM MODEL</text>`+"\n", lx, ly)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#c0caf5" font-size="25" font-weight="bold" letter-spacing="1.5">RELIC RADIATION</text>`+"\n", lx, ly+32)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="13" letter-spacing="1.5">LAST SCATTERING SURFACE // z = 1090</text>`+"\n", lx, ly+54)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", lx, ly+70, lx+lw, ly+70)

	leftMetrics := [][2]string{
		{"UNIVERSE AGE (t₀)", "13.787 ± 0.020 Gyr"},
		{"RECOMBINATION EPOCH", "379,000 YR AFTER BIG BANG"},
		{"HUBBLE CONSTANT (H₀)", "67.36 ± 0.54 km/s/Mpc"},
		{"DARK ENERGY (Ω_Λ)", "68.47 %  (ACCELERATION)"},
		{"COLD DARK MATTER (Ω_c)", "26.45 %  (HALO STRUCTURE)"},
		{"BARYONIC MATTER (Ω_b)", "4.93 %   (ORDINARY ATOMS)"},
		{"CURVATURE (Ω_k)", "0.0007 ± 0.0019 (FLAT)"},
		{"SPECTRAL INDEX (n_s)", "0.9649 ± 0.0042"},
	}
	curY := ly + 102
	for _, m := range leftMetrics {
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="12" letter-spacing="1">%s</text>`+"\n", lx, curY, m[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#a9b1d6" font-size="12" text-anchor="end" letter-spacing="0.8">%s</text>`+"\n", lx+lw, curY, m[1])
		curY += 30
	}

	profY := curY + 28
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", lx, profY-16, lx+lw, profY-16)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7aa2f7" font-size="11" letter-spacing="2">ANGULAR POWER SPECTRUM D_ℓ (μK²)</text>`+"\n", lx, profY+6)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="110" fill="#090a0f" stroke="#292e42" stroke-width="1"/>`+"\n", lx, profY+18, lw)

	var specPath string
	for i := 0; i <= 160; i++ {
		k := float64(i) / 160.0
		px := lx + k*lw
		sw := 16.0 * math.Exp(-k*4.0)
		p1 := 86.0 * math.Exp(-math.Pow((k-0.26)/0.08, 2))
		p2 := 42.0 * math.Exp(-math.Pow((k-0.52)/0.07, 2))
		p3 := 34.0 * math.Exp(-math.Pow((k-0.76)/0.07, 2))
		py := (profY + 120) - (sw + p1 + p2 + p3)
		if i == 0 {
			specPath = fmt.Sprintf("M %.1f %.1f", px, py)
		} else {
			specPath += fmt.Sprintf(" L %.1f %.1f", px, py)
		}
	}
	fmt.Fprintf(f, `    <path d="%s" fill="none" stroke="#7dcfff" stroke-width="1.6"/>`+"\n", specPath)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="10" letter-spacing="1.5">1ST ACOUSTIC PEAK: ℓ ≈ 220 (θ ≈ 0.82°)</text>`+"\n", lx, profY+146)
	fmt.Fprintf(f, `    <polyline points="%.0f,%.0f %.0f,%.0f %.0f,%.0f" fill="none" stroke="#414868" stroke-width="1" stroke-dasharray="3,3"/>`+"\n", lx+lw+12, ly+32, bx0-20, ly+32, bx0, ly+60)
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="2.5" fill="#7dcfff"/>`+"\n", bx0, ly+60)

	rx, rw, ry := endX+115.0, 400.0, startY-15
	statusText := fmt.Sprintf("SKY SURVEY SCAN: %03.0f%%", e*100)
	statusCol := "#e0af68"
	if p >= 0.99 {
		statusText = "ALL-SKY MAP: CALIBRATED // L2"
		statusCol = "#9ece6a"
	}

	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="11" letter-spacing="3">PLANCK SPACE OBSERVATORY // L2</text>`+"\n", rx, ry)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#c0caf5" font-size="25" font-weight="bold" letter-spacing="1.5">T₀ = 2.7255 K</text>`+"\n", rx, ry+32)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="%s" font-size="13" letter-spacing="1.5">%s</text>`+"\n", rx, ry+54, statusCol, statusText)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", rx, ry+70, rx+rw, ry+70)

	rightMetrics := [][2]string{
		{"ORBITAL STATION", "SUN-EARTH L2 (1.5M km)"},
		{"BOLOMETER TEMP", "0.10 K (100 mK CRYOSTAT)"},
		{"FREQUENCY BANDS", "30 GHz – 857 GHz (9 CH)"},
		{"PEAK WAVELENGTH", "1.063 mm (160.23 GHz)"},
		{"PHOTON DENSITY", "411 PHOTONS / cm³"},
		{"CMB DIPOLE VELOCITY", "369.82 ± 0.11 km/s"},
		{"RMS ANISOTROPY", "ΔT / T ≈ 1.8 × 10⁻⁵"},
		{"ANGULAR RESOLUTION", "5.0 ARCMIN @ 217 GHz"},
	}
	curY = ry + 102
	for _, m := range rightMetrics {
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="12" letter-spacing="1">%s</text>`+"\n", rx, curY, m[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#a9b1d6" font-size="12" text-anchor="end" letter-spacing="0.8">%s</text>`+"\n", rx+rw, curY, m[1])
		curY += 30
	}

	specY := curY + 28
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", rx, specY-16, rx+rw, specY-16)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="11" letter-spacing="2">BLACKBODY SPECTRUM (COBE / FIRAS)</text>`+"\n", rx, specY+6)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="110" fill="#090a0f" stroke="#292e42" stroke-width="1"/>`+"\n", rx, specY+18, rw)

	bars := 36
	barW := (rw - 24) / float64(bars)
	for b := 0; b < bars; b++ {
		k := float64(b) / float64(bars-1)
		x := 0.4 + k*9.5
		planck := (x * x * x) / (math.Exp(x) - 1.0)
		bh := (planck / 1.42) * 86.0
		bx := rx + 12 + float64(b)*barW
		by := (specY + 120) - bh
		col := "#292e42"
		op := 0.30
		if k <= e {
			op = 0.88
			if bh > 72 {
				col = "#e0af68"
			} else if bh > 45 {
				col = "#7dcfff"
			} else {
				col = "#7aa2f7"
			}
		}
		fmt.Fprintf(f, `    <rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s" fill-opacity="%.2f"/>`+"\n",
			bx, by, barW*0.68, bh, col, op)
	}
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="10" letter-spacing="1.5">DEVIATION FROM BLACKBODY: &lt; 50 ppm</text>`+"\n", rx, specY+146)
	fmt.Fprintf(f, `    <polyline points="%.0f,%.0f %.0f,%.0f %.0f,%.0f" fill="none" stroke="#414868" stroke-width="1" stroke-dasharray="3,3"/>`+"\n", rx-12, ry+32, bx1+20, ry+32, bx1, ry+60)
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="2.5" fill="#bb9af7"/>`+"\n", bx1, ry+60)
	fmt.Fprintln(f, "  </g>\n</svg>")
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "anim" {
		os.RemoveAll("/tmp/cmb_frames")
		os.MkdirAll("/tmp/cmb_frames", 0755)
		animFrames := 75
		var wg sync.WaitGroup
		sem := make(chan struct{}, runtime.NumCPU())
		for i := 0; i < animFrames; i++ {
			wg.Add(1)
			sem <- struct{}{}
			go func(idx int) {
				defer wg.Done()
				defer func() { <-sem }()
				p := float64(idx) / float64(animFrames-1)
				mapFile := fmt.Sprintf("/tmp/cmb_frames/map_%03d.png", idx)
				svgFile := fmt.Sprintf("/tmp/cmb_frames/f_%03d.svg", idx)
				renderCMBMap(mapFile, easeOutCubic(p))
				renderSVG(svgFile, mapFile, p)
			}(i)
		}
		wg.Wait()
		return
	}
	renderCMBMap("/tmp/cmb_map_final.png", 1.0)
	renderSVG("/tmp/cmb_final.svg", "/tmp/cmb_map_final.png", 1.0)
}

```

## `docs/wallpaper/art_gw150914.go`
```go
package main

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"sync"
)

func easeInOutQuad(t float64) float64 {
	if t < 0.5 {
		return 2 * t * t
	}
	return 1 - math.Pow(-2*t+2, 2)/2
}

func renderFrame(filename string, p float64) {
	w, h := 1920.0, 1080.0
	cx, cy := w/2, h/2+15
	boxW, boxH := 580.0, 660.0
	startX, startY := (w-boxW)/2, (h-boxH)/2+28
	endX := startX + boxW

	// Физические фазы события: 0..0.72 inspiral, 0.72 merger, 0.72..1.0 ringdown
	mergerT := 0.72
	inspiralFrac := math.Min(1.0, p/mergerT)
	merged := p >= mergerT

	// Текущая частота GW (35 Hz -> 250 Hz) и орбитальная скорость (0.25c -> 0.60c)
	curFreq := 35.0 + 215.0*math.Pow(inspiralFrac, 2.2)
	curVel := 0.25 + 0.35*math.Pow(inspiralFrac, 1.8)
	curSep := 360.0 * math.Pow(1.0-inspiralFrac, 0.65)
	if merged {
		curFreq = 250.0
		curVel = 0.60
		curSep = 0.0
	}

	waveRadius := 440.0 * (0.15 + 0.85*p)
	ampScale := 0.35 + 0.65*math.Sin(math.Min(1.0, p/0.85)*math.Pi*0.5)

	f, _ := os.Create(filename)
	defer f.Close()

	ns := "http" + "://www." + "w3.org/" + "2000/svg"
	fmt.Fprintf(f, `<svg xmlns="%s" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">
  <defs>
    <linearGradient id="gwGrad" x1="0%%" y1="0%%" x2="100%%" y2="0%%">
      <stop offset="0%%" stop-color="#bb9af7"/>
      <stop offset="50%%" stop-color="#7aa2f7"/>
      <stop offset="100%%" stop-color="#7dcfff"/>
    </linearGradient>
    <radialGradient id="wellGlow" cx="50%%" cy="50%%" r="50%%">
      <stop offset="0%%" stop-color="#7dcfff" stop-opacity="0.35"/>
      <stop offset="60%%" stop-color="#7aa2f7" stop-opacity="0.10"/>
      <stop offset="100%%" stop-color="#000000" stop-opacity="0"/>
    </radialGradient>
  </defs>
  <rect width="100%%" height="100%%" fill="#000000"/>
  <g font-family="'JetBrainsMono Nerd Font', monospace">
`, ns, w, h, w, h)

	// Угловые скобки и шкала времени вокруг центрального блока
	bx0, by0 := startX-24, startY-48
	bx1, by1 := endX+24, startY+boxH+18
	fmt.Fprintf(f, `    <path d="M %.0f %.0f L %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f L %.0f %.0f" fill="none" stroke="#414868" stroke-width="1.4"/>`+"\n",
		bx0, by0+16, bx0, by0, bx0+16, by0,
		bx1-16, by0, bx1, by0, bx1, by0+16,
		bx0, by1-16, bx0, by1, bx0+16, by1,
		bx1-16, by1, bx1, by1, bx1, by1-16)

	for i := 0; i <= 10; i++ {
		tx := startX + (boxW/10.0)*float64(i)
		tickH := 5.0
		if i%5 == 0 {
			tickH = 9.0
		}
		fmt.Fprintf(f, `    <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#565f89" stroke-width="1"/>`+"\n", tx, by1+10, tx, by1+10+tickH)
	}
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" letter-spacing="2">t - 0.15 s (INSPIRAL)</text>`+"\n", startX, by1+34)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7aa2f7" font-size="11" text-anchor="middle" letter-spacing="2">ISCO MERGER [t = 0.00 s]</text>`+"\n", w/2, by1+34)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" text-anchor="end" letter-spacing="2">t + 0.05 s (RINGDOWN)</text>`+"\n", endX, by1+34)

	// ЛЕВАЯ ПАНЕЛЬ: АСТРОФИЗИЧЕСКИЙ ПАСПОРТ И ДИНАМИКА СБЛИЖЕНИЯ
	lx, lw, ly := 145.0, 410.0, startY-15
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7dcfff" font-size="11" letter-spacing="3">LIGO SCIENTIFIC COLLABORATION</text>`+"\n", lx, ly)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#c0caf5" font-size="26" font-weight="bold" letter-spacing="2">GW150914</text>`+"\n", lx, ly+32)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="13" letter-spacing="1.5">BINARY BLACK HOLE MERGER // BBH</text>`+"\n", lx, ly+54)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", lx, ly+70, lx+lw, ly+70)

	leftMetrics := [][2]string{
		{"EVENT UTC", "14 SEP 2015 // 09:50:45"},
		{"COMPONENT MASSES", "35.6 M☉ + 30.6 M☉"},
		{"FINAL KERR BH", "62.2 M☉  (SPIN χ = 0.67)"},
		{"RADIATED ENERGY", "3.0 M☉c² (5.4 × 10⁴⁷ J)"},
		{"LUMINOSITY DIST.", "410 Mpc (~1.34 BLY | z=0.09)"},
		{"ORBITAL SEPARATION", fmt.Sprintf("%.0f km (%.1f R_s)", curSep, curSep/185.0)},
		{"TANGENTIAL VELOCITY", fmt.Sprintf("%.2f c (%.0f km/s)", curVel, curVel*299792)},
		{"GW FREQUENCY", fmt.Sprintf("%.1f Hz  |  QUADRUPOLE", curFreq)},
	}
	curY := ly + 102
	for idx, m := range leftMetrics {
		valCol := "#a9b1d6"
		if idx >= 5 {
			valCol = "#7dcfff" // живые параметры выделены цианом
		}
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="12" letter-spacing="1.2">%s</text>`+"\n", lx, curY, m[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="%s" font-size="12" text-anchor="end" letter-spacing="1">%s</text>`+"\n", lx+lw, curY, valCol, m[1])
		curY += 30
	}

	// Осциллограмма чирп-сигнала h(t) с живым курсором времени слева снизу
	profY := curY + 28
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", lx, profY-16, lx+lw, profY-16)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7aa2f7" font-size="11" letter-spacing="2">NUMERICAL RELATIVITY STRAIN h(t)</text>`+"\n", lx, profY+6)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="110" fill="#090a0f" stroke="#292e42" stroke-width="1"/>`+"\n", lx, profY+18, lw)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#1f2335" stroke-width="1" stroke-dasharray="2,2"/>`+"\n", lx, profY+73, lx+lw, profY+73)

	var chirpPath string
	var cursorY float64
	for i := 0; i <= 200; i++ {
		k := float64(i) / 200.0
		px := lx + k*lw
		var strain float64
		if k < mergerT {
			tau := (mergerT + 0.03) - k
			amp := 0.11 / math.Pow(tau, 0.45)
			phase := 17.5 / math.Pow(tau, 0.55)
			strain = amp * math.Sin(phase)
		} else {
			dt := k - mergerT
			strain = 0.88 * math.Exp(-dt*17.0) * math.Cos(dt*135.0)
		}
		py := (profY + 73) - strain*41.0
		if math.Abs(k-p) <= 0.006 {
			cursorY = py
		}
		if i == 0 {
			chirpPath = fmt.Sprintf("M %.1f %.1f", px, py)
		} else {
			chirpPath += fmt.Sprintf(" L %.1f %.1f", px, py)
		}
	}
	fmt.Fprintf(f, `    <path d="%s" fill="none" stroke="#7dcfff" stroke-width="1.5"/>`+"\n", chirpPath)

	// Живой маркер текущей фазы на осциллограмме
	cursorX := lx + p*lw
	fmt.Fprintf(f, `    <line x1="%.1f" y1="%.0f" x2="%.1f" y2="%.0f" stroke="#bb9af7" stroke-width="1" stroke-opacity="0.7"/>`+"\n", cursorX, profY+18, cursorX, profY+128)
	fmt.Fprintf(f, `    <circle cx="%.1f" cy="%.1f" r="3.2" fill="#bb9af7"/>`+"\n", cursorX, cursorY)

	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="10" letter-spacing="1.5">PEAK POWER: 3.6 × 10⁵⁶ erg/s (&gt; ALL STARS)</text>`+"\n", lx, profY+146)
	fmt.Fprintf(f, `    <polyline points="%.0f,%.0f %.0f,%.0f %.0f,%.0f" fill="none" stroke="#414868" stroke-width="1" stroke-dasharray="3,3"/>`+"\n", lx+lw+12, ly+32, bx0-24, ly+32, bx0, ly+60)
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="2.5" fill="#7dcfff"/>`+"\n", bx0, ly+60)

	// ПРАВАЯ ПАНЕЛЬ: ТЕЛЕМЕТРИЯ ИНТЕРФЕРОМЕТРОВ LIGO
	rx, rw, ry := endX+115.0, 410.0, startY-15
	phaseLabel := "PHASE: INSPIRAL // ORBITAL DECAY"
	statusCol := "#e0af68"
	if p >= 0.99 {
		phaseLabel = "DETECTION: CONFIRMED // > 5.1 σ"
		statusCol = "#9ece6a"
	} else if merged {
		phaseLabel = "PHASE: KERR RINGDOWN // QUASINORMAL"
		statusCol = "#bb9af7"
	}

	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="11" letter-spacing="3">LASER INTERFEROMETER // aLIGO</text>`+"\n", rx, ry)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#c0caf5" font-size="26" font-weight="bold" letter-spacing="2">h = 1.0 × 10⁻²¹</text>`+"\n", rx, ry+32)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="%s" font-size="13" letter-spacing="1.5">%s</text>`+"\n", rx, ry+54, statusCol, phaseLabel)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", rx, ry+70, rx+rw, ry+70)

	rightMetrics := [][2]string{
		{"DETECTORS ONLINE", "H1 (HANFORD) &amp; L1 (LIVINGSTON)"},
		{"BASELINE SEPARATION", "3,002 km (10.0 ms LIGHT)"},
		{"ARRIVAL TIME LAG", "Δt = 6.9 (+0.5 / -0.4) ms"},
		{"ARM CAVITY LENGTH", "4.00 km FABRY-PÉROT"},
		{"LASER WAVELENGTH", "1064 nm (Nd:YAG 200 W)"},
		{"MIRROR DISPLACEMENT", "ΔL ≈ 4 × 10⁻¹⁸ m (1/1000 p⁺)"},
		{"COMBINED SNR (ρ)", "24.0 (H1: 19.7 | L1: 13.3)"},
		{"FALSE ALARM RATE", "&lt; 1 PER 203,000 YEARS"},
	}
	curY = ry + 102
	for _, m := range rightMetrics {
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="12" letter-spacing="1.2">%s</text>`+"\n", rx, curY, m[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#a9b1d6" font-size="12" text-anchor="end" letter-spacing="1">%s</text>`+"\n", rx+rw, curY, m[1])
		curY += 30
	}

	// Спектрограмма чирпа (Time-Frequency Sweep) справа снизу
	specY := curY + 28
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", rx, specY-16, rx+rw, specY-16)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="11" letter-spacing="2">CHIRP FREQUENCY SWEEP (35..250 Hz)</text>`+"\n", rx, specY+6)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="110" fill="#090a0f" stroke="#292e42" stroke-width="1"/>`+"\n", rx, specY+18, rw)

	bars := 36
	barW := (rw - 24) / float64(bars)
	var sweepCurve string
	for b := 0; b < bars; b++ {
		k := float64(b) / float64(bars-1)
		var freqH float64
		if k < mergerT {
			freqH = 12.0 + 78.0*math.Pow(k/mergerT, 2.3)
		} else {
			freqH = 90.0 * math.Exp(-(k-mergerT)*10.0)
		}
		bx := rx + 12 + float64(b)*barW
		by := (specY + 120) - freqH
		if b == 0 {
			sweepCurve = fmt.Sprintf("M %.1f %.1f", bx+barW*0.34, by)
		} else {
			sweepCurve += fmt.Sprintf(" L %.1f %.1f", bx+barW*0.34, by)
		}
		col := "#292e42"
		op := 0.30
		if k <= p {
			op = 0.88
			if freqH > 68 {
				col = "#7dcfff"
			} else if freqH > 35 {
				col = "#7aa2f7"
			} else {
				col = "#bb9af7"
			}
		}
		fmt.Fprintf(f, `    <rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s" fill-opacity="%.2f"/>`+"\n",
			bx, by, barW*0.68, freqH, col, op)
	}
	fmt.Fprintf(f, `    <path d="%s" fill="none" stroke="#c0caf5" stroke-width="1" stroke-opacity="0.45"/>`+"\n", sweepCurve)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="10" letter-spacing="1.5">SIGNIFICANCE: 5.1 σ  |  MATCHED FILTER</text>`+"\n", rx, specY+146)
	fmt.Fprintf(f, `    <polyline points="%.0f,%.0f %.0f,%.0f %.0f,%.0f" fill="none" stroke="#414868" stroke-width="1" stroke-dasharray="3,3"/>`+"\n", rx-12, ry+32, bx1+24, ry+32, bx1, ry+60)
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="2.5" fill="#bb9af7"/>`+"\n", bx1, ry+60)
	fmt.Fprintln(f, `  </g>`)

	// ЦЕНТРАЛЬНАЯ 3D-СЕТКА ПРОСТРАНСТВА-ВРЕМЕНИ С КВАДРУПОЛЬНОЙ ГРАВИТАЦИОННОЙ ВОЛНОЙ
	rows := 52
	cols := 88
	gridW, gridD := 540.0, 520.0
	tilt := 0.56
	phaseSpin := p * math.Pi * 8.0

	for r := 0; r < rows; r++ {
		v := float64(r)/float64(rows-1) - 0.5
		zWorld := v * gridD
		var d string
		for c := 0; c <= cols; c++ {
			u := float64(c)/float64(cols) - 0.5
			xWorld := u * gridW
			dist := math.Hypot(xWorld, zWorld)
			ang := math.Atan2(zWorld, xWorld)

			// Гравитационная воронка в центре
			well := -72.0 * math.Exp(-(dist*dist)/(2*50.0*50.0)) * ampScale
			var ripple float64
			if dist > 20.0 && dist < waveRadius+45.0 {
				frontEnv := 1.0 - math.Max(0, math.Min(1, (dist-waveRadius)/45.0))
				spiral := math.Cos(2.0*ang - dist*0.072 + phaseSpin)
				decay := math.Exp(-dist * 0.0040)
				ripple = 25.0 * spiral * decay * frontEnv * ampScale
			}

			yWorld := well + ripple
			sx := cx + xWorld*(1.0-v*0.18)
			sy := cy + zWorld*tilt - yWorld
			if c == 0 {
				d = fmt.Sprintf("M %.1f %.1f", sx, sy)
			} else {
				d += fmt.Sprintf(" L %.1f %.1f", sx, sy)
			}
		}
		xLeft := cx - (gridW/2)*(1.0-v*0.18)
		xRight := cx + (gridW/2)*(1.0-v*0.18)
		yBase := cy + zWorld*tilt + 100
		fillPath := fmt.Sprintf("%s L %.1f %.1f L %.1f %.1f Z", d, xRight, yBase, xLeft, yBase)
		op := 0.30 + 0.70*(float64(r)/float64(rows))
		fmt.Fprintf(f, `  <path d="%s" fill="#000000" stroke="none"/>`+"\n", fillPath)
		fmt.Fprintf(f, `  <path d="%s" fill="none" stroke="url(#gwGrad)" stroke-width="1.4" stroke-opacity="%.2f"/>`+"\n", d, op)
	}

	// Кольцо ISCO (последняя устойчивая орбита) на дне гравитационной воронки
	wellCenterY := cy + 44*ampScale
	fmt.Fprintf(f, `  <ellipse cx="%.1f" cy="%.1f" rx="46" ry="%.1f" fill="url(#wellGlow)" stroke="#7aa2f7" stroke-width="0.9" stroke-opacity="0.45" stroke-dasharray="3,3"/>`+"\n",
		cx, wellCenterY, 46*tilt)

	// Спиральные траектории сближения двух чёрных дыр и сами горизонты событий
	if !merged {
		sepPx := 38.0 * math.Pow(1.0-inspiralFrac, 0.65)
		bhAng := phaseSpin * 0.5
		for _, sign := range []float64{-1, 1} {
			// Короткий орбитальный шлейф за каждой чёрной дырой
			var trail string
			for step := 0; step <= 14; step++ {
				back := float64(step) * 0.09
				aTrail := bhAng - back
				rTrail := sepPx + float64(step)*1.2
				tx := cx + sign*rTrail*math.Cos(aTrail)
				ty := wellCenterY + sign*rTrail*math.Sin(aTrail)*tilt
				if step == 0 {
					trail = fmt.Sprintf("M %.1f %.1f", tx, ty)
				} else {
					trail += fmt.Sprintf(" L %.1f %.1f", tx, ty)
				}
			}
			fmt.Fprintf(f, `  <path d="%s" fill="none" stroke="#7dcfff" stroke-width="1.2" stroke-opacity="0.45"/>`+"\n", trail)

			bx := cx + sign*sepPx*math.Cos(bhAng)
			by := wellCenterY + sign*sepPx*math.Sin(bhAng)*tilt
			fmt.Fprintf(f, `  <circle cx="%.1f" cy="%.1f" r="6.2" fill="#000000" stroke="#7dcfff" stroke-width="1.8"/>`+"\n", bx, by)
		}
	} else {
		// Единая результирующая чёрная дыра Керра (62.2 M☉) с фотонным кольцом после слияния
		ringPulse := 1.0 + 0.15*math.Exp(-(p-mergerT)*18.0)*math.Cos((p-mergerT)*90.0)
		fmt.Fprintf(f, `  <circle cx="%.1f" cy="%.1f" r="%.1f" fill="none" stroke="#bb9af7" stroke-width="1.2" stroke-opacity="0.65"/>`+"\n", cx, wellCenterY, 13.5*ringPulse)
		fmt.Fprintf(f, `  <circle cx="%.1f" cy="%.1f" r="9.2" fill="#000000" stroke="#7dcfff" stroke-width="2.2"/>`+"\n", cx, wellCenterY)
	}

	fmt.Fprintln(f, `</svg>`)
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "anim" {
		os.RemoveAll("/tmp/gw_frames")
		os.MkdirAll("/tmp/gw_frames", 0755)
		animFrames := 75 // 2.5 сек динамики слияния + 5 сек удержания финала
		var wg sync.WaitGroup
		sem := make(chan struct{}, runtime.NumCPU())
		for i := 0; i < animFrames; i++ {
			wg.Add(1)
			sem <- struct{}{}
			go func(idx int) {
				defer wg.Done()
				defer func() { <-sem }()
				p := float64(idx) / float64(animFrames-1)
				renderFrame(fmt.Sprintf("/tmp/gw_frames/f_%03d.svg", idx), p)
			}(i)
		}
		wg.Wait()
		return
	}
	renderFrame("/tmp/gw_final.svg", 1.0)
}

```

## `docs/wallpaper/art_m87.go`
```go
package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"runtime"
	"sync"
)

func easeOutCubic(t float64) float64 { return 1 - math.Pow(1-t, 3) }

type PlasmaParticle struct {
	R, BaseAng, Speed, Size, Temp float64
}

func generateDisk(n int) []PlasmaParticle {
	rng := rand.New(rand.NewSource(2019))
	pts := make([]PlasmaParticle, n)
	for i := 0; i < n; i++ {
		// Орбиты от фотонного кольца (r=118) до внешнего края диска (r=275)
		u := math.Pow(rng.Float64(), 1.35)
		r := 118.0 + u*157.0
		// Кеплеровская угловая скорость ~ r^(-1.5)
		speed := 2.4 * math.Pow(130.0/r, 1.3)
		pts[i] = PlasmaParticle{
			R:       r,
			BaseAng: rng.Float64() * 2 * math.Pi,
			Speed:   speed,
			Size:    1.1 + rng.Float64()*1.8,
			Temp:    1.0 - u,
		}
	}
	return pts
}

func renderFrame(filename string, disk []PlasmaParticle, p float64) {
	w, h := 1920.0, 1080.0
	cx, cy := w/2, h/2+15
	boxW, boxH := 580.0, 660.0
	startX, startY := (w-boxW)/2, (h-boxH)/2+28
	endX := startX + boxW

	e := easeOutCubic(p)
	spinPhase := p * math.Pi * 1.65
	jetGrow := math.Min(1.0, p/0.85)

	f, _ := os.Create(filename)
	defer f.Close()

	ns := "http" + "://www." + "w3.org/" + "2000/svg"
	fmt.Fprintf(f, `<svg xmlns="%s" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">
  <defs>
    <radialGradient id="photonRing" cx="50%%" cy="50%%" r="50%%">
      <stop offset="58%%" stop-color="#000000" stop-opacity="1"/>
      <stop offset="72%%" stop-color="#7dcfff" stop-opacity="0.95"/>
      <stop offset="82%%" stop-color="#7aa2f7" stop-opacity="0.45"/>
      <stop offset="100%%" stop-color="#000000" stop-opacity="0"/>
    </radialGradient>
    <linearGradient id="jetTop" x1="0%%" y1="100%%" x2="0%%" y2="0%%">
      <stop offset="0%%" stop-color="#7dcfff" stop-opacity="0.65"/>
      <stop offset="60%%" stop-color="#bb9af7" stop-opacity="0.22"/>
      <stop offset="100%%" stop-color="#000000" stop-opacity="0"/>
    </linearGradient>
    <linearGradient id="jetBot" x1="0%%" y1="0%%" x2="0%%" y2="100%%">
      <stop offset="0%%" stop-color="#7dcfff" stop-opacity="0.45"/>
      <stop offset="60%%" stop-color="#7aa2f7" stop-opacity="0.15"/>
      <stop offset="100%%" stop-color="#000000" stop-opacity="0"/>
    </linearGradient>
    <filter id="softGlow" x="-20%%" y="-20%%" width="140%%" height="140%%">
      <feGaussianBlur stdDeviation="3.5" result="blur"/>
      <feMerge>
        <feMergeNode in="blur"/>
        <feMergeNode in="SourceGraphic"/>
      </feMerge>
    </filter>
  </defs>
  <rect width="100%%" height="100%%" fill="#000000"/>
  <g font-family="'IntoneMono Nerd Font', 'Iosevka Nerd Font', monospace">
`, ns, w, h, w, h)

	// Угловые скобки и шкала углового масштаба (microarcseconds)
	bx0, by0 := startX-24, startY-48
	bx1, by1 := endX+24, startY+boxH+18
	fmt.Fprintf(f, `    <path d="M %.0f %.0f L %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f L %.0f %.0f" fill="none" stroke="#414868" stroke-width="1.4"/>`+"\n",
		bx0, by0+16, bx0, by0, bx0+16, by0,
		bx1-16, by0, bx1, by0, bx1, by0+16,
		bx0, by1-16, bx0, by1, bx0+16, by1,
		bx1-16, by1, bx1, by1, bx1, by1-16)

	for i := 0; i <= 10; i++ {
		tx := startX + (boxW/10.0)*float64(i)
		tickH := 5.0
		if i%5 == 0 {
			tickH = 9.0
		}
		fmt.Fprintf(f, `    <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#565f89" stroke-width="1"/>`+"\n", tx, by1+10, tx, by1+10+tickH)
	}
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" letter-spacing="2">-80 μas (WEST)</text>`+"\n", startX, by1+34)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7aa2f7" font-size="11" text-anchor="middle" letter-spacing="2">SHADOW DIAMETER: 42 ± 3 μas</text>`+"\n", w/2, by1+34)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" text-anchor="end" letter-spacing="2">+80 μas (EAST)</text>`+"\n", endX, by1+34)

	// ЛЕВАЯ ПАНЕЛЬ: ПАСПОРТ СВЕРХМАССИВНОЙ ЧЁРНОЙ ДЫРЫ M87*
	lx, lw, ly := 145.0, 410.0, startY-15
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7dcfff" font-size="11" letter-spacing="3">EVENT HORIZON TELESCOPE // EHT</text>`+"\n", lx, ly)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#c0caf5" font-size="26" font-weight="bold" letter-spacing="2">M87* (POWEHI)</text>`+"\n", lx, ly+32)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="13" letter-spacing="1.5">SUPERMASSIVE KERR BLACK HOLE</text>`+"\n", lx, ly+54)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", lx, ly+70, lx+lw, ly+70)

	leftMetrics := [][2]string{
		{"HOST GALAXY", "MESSIER 87 (NGC 4486)"},
		{"CONSTELLATION", "VIRGO CLUSTER (RA 12h 30m)"},
		{"EQUATORIAL DEC", "+12° 23' 28.04\" (J2000)"},
		{"DISTANCE", "53.5 MILLION LY (16.4 Mpc)"},
		{"BLACK HOLE MASS", "(6.5 ± 0.7) × 10⁹ M☉"},
		{"SCHWARZSCHILD R_s", "1.92 × 10¹⁰ km (128.4 AU)"},
		{"PHOTON RING", "b_c = √27 GM/c² (42 μas)"},
		{"SPIN PARAMETER", "a* = 0.90 ± 0.05 (PROGRADE)"},
	}
	curY := ly + 102
	for _, m := range leftMetrics {
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="12" letter-spacing="1.2">%s</text>`+"\n", lx, curY, m[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#a9b1d6" font-size="12" text-anchor="end" letter-spacing="1">%s</text>`+"\n", lx+lw, curY, m[1])
		curY += 30
	}

	// Профиль яркости поперечного сечения тени (Brightness Cross-Section) слева снизу
	profY := curY + 28
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", lx, profY-16, lx+lw, profY-16)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7aa2f7" font-size="11" letter-spacing="2">BRIGHTNESS TEMPERATURE PROFILE</text>`+"\n", lx, profY+6)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="110" fill="#090a0f" stroke="#292e42" stroke-width="1"/>`+"\n", lx, profY+18, lw)

	var profPath string
	for i := 0; i <= 140; i++ {
		k := float64(i) / 140.0
		px := lx + k*lw
		// Два пика фотонного кольца (левый усилен эффектом Доплера) и глубокий провал тени в центре
		leftPeak := 84.0 * math.Exp(-math.Pow((k-0.31)/0.065, 2))
		rightPeak := 56.0 * math.Exp(-math.Pow((k-0.69)/0.065, 2))
		py := (profY + 118) - (leftPeak + rightPeak)
		if i == 0 {
			profPath = fmt.Sprintf("M %.1f %.1f", px, py)
		} else {
			profPath += fmt.Sprintf(" L %.1f %.1f", px, py)
		}
	}
	fmt.Fprintf(f, `    <path d="%s" fill="none" stroke="#7dcfff" stroke-width="1.6"/>`+"\n", profPath)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="10" letter-spacing="1.5">T_b ≈ 6 × 10⁹ K  |  DOPPLER BEAMING: 3.4x</text>`+"\n", lx, profY+146)
	fmt.Fprintf(f, `    <polyline points="%.0f,%.0f %.0f,%.0f %.0f,%.0f" fill="none" stroke="#414868" stroke-width="1" stroke-dasharray="3,3"/>`+"\n", lx+lw+12, ly+32, bx0-24, ly+32, bx0, ly+60)
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="2.5" fill="#7dcfff"/>`+"\n", bx0, ly+60)

	// ПРАВАЯ ПАНЕЛЬ: ТЕЛЕМЕТРИЯ ГЛОБАЛЬНОГО ИНТЕРФЕРОМЕТРА EHT
	rx, rw, ry := endX+115.0, 410.0, startY-15
	statusText := fmt.Sprintf("VLBI CORRELATION: %03.0f%%", e*100)
	statusCol := "#e0af68"
	if p >= 0.99 {
		statusText = "IMAGE RECONSTRUCTED // 1.3 mm"
		statusCol = "#9ece6a"
	}

	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="11" letter-spacing="3">EARTH-SIZED VLBI ARRAY // 8 STATIONS</text>`+"\n", rx, ry)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#c0caf5" font-size="26" font-weight="bold" letter-spacing="2">λ = 1.30 mm</text>`+"\n", rx, ry+32)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="%s" font-size="13" letter-spacing="1.5">%s</text>`+"\n", rx, ry+54, statusCol, statusText)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", rx, ry+70, rx+rw, ry+70)

	rightMetrics := [][2]string{
		{"OBSERVING FREQ", "230.0 GHz (MILLIMETER)"},
		{"VIRTUAL APERTURE", "10,700 km (EARTH DIAMETER)"},
		{"ANGULAR RESOLUTION", "20.0 μas (DIFFRACTION)"},
		{"ATOMIC CLOCK SYNC", "HYDROGEN MASER (10⁻¹⁵)"},
		{"RAW DATA CAPTURED", "5.0 PETABYTES (HELIUM HDD)"},
		{"COMPACT FLUX", "0.66 ± 0.16 Jy @ 230 GHz"},
		{"JET INCLINATION", "17° TO LINE OF SIGHT"},
		{"RELATIVISTIC JET", "5,000 LY  |  γ ≈ 6.0 (0.98c)"},
	}
	curY = ry + 102
	for _, m := range rightMetrics {
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="12" letter-spacing="1.2">%s</text>`+"\n", rx, curY, m[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#a9b1d6" font-size="12" text-anchor="end" letter-spacing="1">%s</text>`+"\n", rx+rw, curY, m[1])
		curY += 30
	}

	// Спектр синхротронного излучения справа снизу
	specY := curY + 28
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", rx, specY-16, rx+rw, specY-16)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="11" letter-spacing="2">SYNCHROTRON FLUX SPECTRUM (GHz)</text>`+"\n", rx, specY+6)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="110" fill="#090a0f" stroke="#292e42" stroke-width="1"/>`+"\n", rx, specY+18, rw)

	bars := 36
	barW := (rw - 24) / float64(bars)
	for b := 0; b < bars; b++ {
		k := float64(b) / float64(bars-1)
		// Синхротронный пик в миллиметровом диапазоне (около 230 ГГц)
		fluxH := 18.0 + 74.0*math.Exp(-math.Pow((k-0.55)/0.28, 2))
		bx := rx + 12 + float64(b)*barW
		by := (specY + 120) - fluxH
		col := "#292e42"
		op := 0.30
		if k <= e {
			op = 0.88
			if math.Abs(k-0.55) < 0.12 {
				col = "#7dcfff"
			} else if fluxH > 45 {
				col = "#7aa2f7"
			} else {
				col = "#bb9af7"
			}
		}
		fmt.Fprintf(f, `    <rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s" fill-opacity="%.2f"/>`+"\n",
			bx, by, barW*0.68, fluxH, col, op)
	}
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="10" letter-spacing="1.5">PEAK BAND: 230 GHz  |  POLARIZATION: 15%%</text>`+"\n", rx, specY+146)
	fmt.Fprintf(f, `    <polyline points="%.0f,%.0f %.0f,%.0f %.0f,%.0f" fill="none" stroke="#414868" stroke-width="1" stroke-dasharray="3,3"/>`+"\n", rx-12, ry+32, bx1+24, ry+32, bx1, ry+60)
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="2.5" fill="#bb9af7"/>`+"\n", bx1, ry+60)
	fmt.Fprintln(f, `  </g>`)

	// ЦЕНТРАЛЬНАЯ ВИЗУАЛИЗАЦИЯ M87*: РЕЛЯТИВИСТСКИЙ ДЖЕТ, ЛИНЗИРОВАННЫЙ ДИСК И ТЕНЬ ДЫРЫ
	jetH := 295.0 * jetGrow
	// Релятивистский джет (вдоль оси, наклонённой на -17°)
	fmt.Fprintf(f, `  <g transform="translate(%.1f, %.1f) rotate(-17)">`+"\n", cx, cy)
	fmt.Fprintf(f, `    <polygon points="-5,0 5,0 24,%.1f -24,%.1f" fill="url(#jetTop)"/>`+"\n", -jetH, -jetH)
	fmt.Fprintf(f, `    <polygon points="-4,0 4,0 16,%.1f -16,%.1f" fill="url(#jetBot)"/>`+"\n", jetH*0.75, jetH*0.75)

	// 1. Задняя полусфера диска, искривлённая гравитационной линзой над и под тенью дыры (эффект Гаргантюа)
	for _, pt := range disk {
		ang := pt.BaseAng + spinPhase*pt.Speed
		// Отрисовываем дальнюю дугу (sin(ang) < 0) как верхнюю и нижнюю линзированные арки
		if math.Sin(ang) < 0 {
			x := pt.R * math.Cos(ang)
			// Гравитационное отклонение лучей огибает радиус тени R_shadow = 108
			bend := math.Sqrt(math.Max(0, 1.0-(x*x)/(pt.R*pt.R)))
			yTop := -(104.0 + (pt.R-115.0)*0.42) * bend
			yBot := (104.0 + (pt.R-115.0)*0.34) * bend

			// Доплеровское усиление: левая сторона (x < 0) движется к нам и светит ярче
			doppler := 0.55 + 0.45*(-x/pt.R)
			col := "#7aa2f7"
			if doppler > 0.72 {
				col = "#7dcfff"
			} else if doppler < 0.42 {
				col = "#bb9af7"
			}
			fmt.Fprintf(f, `    <circle cx="%.1f" cy="%.1f" r="%.1f" fill="%s" fill-opacity="%.2f"/>`+"\n",
				x, yTop, pt.Size*0.95, col, doppler*0.75*e)
			fmt.Fprintf(f, `    <circle cx="%.1f" cy="%.1f" r="%.1f" fill="%s" fill-opacity="%.2f"/>`+"\n",
				x, yBot, pt.Size*0.85, col, doppler*0.55*e)
		}
	}

	// 2. Тень чёрной дыры и светящееся фотонное кольцо (Photon Ring)
	fmt.Fprintf(f, `    <circle cx="0" cy="0" r="134" fill="url(#photonRing)" opacity="%.2f"/>`+"\n", e)
	fmt.Fprintf(f, `    <circle cx="0" cy="0" r="98" fill="#000000" stroke="#7dcfff" stroke-width="1.6" stroke-opacity="%.2f" filter="url(#softGlow)"/>`+"\n", 0.85*e)

	// 3. Передняя экваториальная плоскость аккреционного диска (перекрывает нижнюю часть тени)
	tilt := 0.28
	for _, pt := range disk {
		ang := pt.BaseAng + spinPhase*pt.Speed
		if math.Sin(ang) >= 0 {
			x := pt.R * math.Cos(ang)
			y := pt.R * math.Sin(ang) * tilt
			doppler := 0.55 + 0.45*(-x/pt.R)
			col := "#7aa2f7"
			if doppler > 0.72 {
				col = "#7dcfff"
			} else if doppler < 0.42 {
				col = "#bb9af7"
			}
			// Вытянутые дуги-треки плазмы вдоль орбиты
			ang2 := ang + 0.08*pt.Speed
			x2 := pt.R * math.Cos(ang2)
			y2 := pt.R * math.Sin(ang2) * tilt
			fmt.Fprintf(f, `    <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="%.1f" stroke-opacity="%.2f" stroke-linecap="round"/>`+"\n",
				x, y, x2, y2, col, pt.Size*1.15, doppler*0.88*e)
		}
	}

	fmt.Fprintln(f, `  </g>
</svg>`)
}

func main() {
	disk := generateDisk(680)
	if len(os.Args) > 1 && os.Args[1] == "anim" {
		os.RemoveAll("/tmp/m87_frames")
		os.MkdirAll("/tmp/m87_frames", 0755)
		animFrames := 75
		var wg sync.WaitGroup
		sem := make(chan struct{}, runtime.NumCPU())
		for i := 0; i < animFrames; i++ {
			wg.Add(1)
			sem <- struct{}{}
			go func(idx int) {
				defer wg.Done()
				defer func() { <-sem }()
				p := float64(idx) / float64(animFrames-1)
				renderFrame(fmt.Sprintf("/tmp/m87_frames/f_%03d.svg", idx), disk, p)
			}(i)
		}
		wg.Wait()
		return
	}
	renderFrame("/tmp/m87_final.svg", disk, 1.0)
}

```

## `docs/wallpaper/art_magnetar.go`
```go
package main

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"sync"
)

func easeOutCubic(t float64) float64 { return 1 - math.Pow(1-t, 3) }

func renderFrame(filename string, p float64) {
	w, h := 1920.0, 1080.0
	cx, cy := 620.0, 415.0 // Центр магнетара смещён влево-вверх для асимметричной компоновки

	e := easeOutCubic(p)
	spin := p * math.Pi * 2.0

	f, _ := os.Create(filename)
	defer f.Close()

	ns := "http" + "://www." + "w3.org/" + "2000/svg"
	fmt.Fprintf(f, `<svg xmlns="%s" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">
  <defs>
    <radialGradient id="coreGlow" cx="50%%" cy="50%%" r="50%%">
      <stop offset="0%%" stop-color="#ffffff"/>
      <stop offset="22%%" stop-color="#7dcfff"/>
      <stop offset="55%%" stop-color="#bb9af7" stop-opacity="0.35"/>
      <stop offset="100%%" stop-color="#000000" stop-opacity="0"/>
    </radialGradient>
    <linearGradient id="beamGrad" x1="0%%" y1="0%%" x2="100%%" y2="0%%">
      <stop offset="0%%" stop-color="#7dcfff" stop-opacity="0.65"/>
      <stop offset="100%%" stop-color="#7dcfff" stop-opacity="0"/>
    </linearGradient>
    <linearGradient id="flareGrad" x1="0%%" y1="0%%" x2="100%%" y2="0%%">
      <stop offset="0%%" stop-color="#7aa2f7"/>
      <stop offset="18%%" stop-color="#f7768e"/>
      <stop offset="45%%" stop-color="#bb9af7"/>
      <stop offset="100%%" stop-color="#7dcfff"/>
    </linearGradient>
  </defs>
  <rect width="100%%" height="100%%" fill="#000000"/>
  <g font-family="'IntoneMono Nerd Font', 'Iosevka Nerd Font', monospace">
`, ns, w, h, w, h)

	// ВЕРХНИЙ ТЕХНИЧЕСКИЙ КОЛОНТИТУЛ ВО ВСЮ ШИРИНУ
	fmt.Fprintf(f, `    <text x="110" y="78" fill="#f7768e" font-size="11" letter-spacing="3">SOFT GAMMA REPEATER // EXTREME QED REGIME</text>
    <text x="110" y="110" fill="#c0caf5" font-size="28" font-weight="bold" letter-spacing="2">SGR 1806-20</text>
    <text x="360" y="110" fill="#bb9af7" font-size="14" letter-spacing="1.5">B_surface = 2.0 × 10¹⁵ G  |  SAGITTARIUS (50,000 LY)</text>
    <text x="1810" y="110" fill="#9ece6a" font-size="13" text-anchor="end" letter-spacing="1.5">CRUST FRACTURE EVENT: 27 DEC 2004</text>
    <line x1="110" y1="126" x2="1810" y2="126" stroke="#292e42" stroke-width="1.2"/>
`)

	// 1. ЛЕВАЯ/ЦЕНТРАЛЬНАЯ ЗОНА: СКРУЧЕННАЯ 3D-МАГНИТОСФЕРА МАГНЕТАРА
	// Поворот магнитной оси (наклон 28° + прецессия)
	tiltAng := -0.48 + 0.08*math.Sin(spin)
	fmt.Fprintf(f, `    <g transform="translate(%.1f, %.1f) rotate(%.2f)">`+"\n", cx, cy, tiltAng*180/math.Pi)

	// Полярные конусы рентгеновского/гамма-излучения вдоль магнитной оси
	beamLen := 320.0 * (0.4 + 0.6*e)
	fmt.Fprintf(f, `      <polygon points="0,0 %.1f,-42 %.1f,42" fill="url(#beamGrad)"/>`+"\n", beamLen, beamLen)
	fmt.Fprintf(f, `      <polygon points="0,0 %.1f,-42 %.1f,42" fill="url(#beamGrad)" transform="rotate(180)"/>`+"\n", beamLen, beamLen)

	// Магнитные дипольные петли r = R_max * sin^2(theta) с тороидальным скручиванием (twist)
	shells := []float64{95, 145, 200, 260, 325}
	for sIdx, rMax := range shells {
		// Рисуем 4 азимутальных плоскости для 3D-объёма
		for plane := 0; plane < 4; plane++ {
			phi := float64(plane)*(math.Pi/2.0) + spin*0.35
			projScale := math.Cos(phi)
			if math.Abs(projScale) < 0.15 {
				continue
			}
			var pathD string
			steps := 90
			for i := 0; i <= steps; i++ {
				theta := 0.14 + (float64(i)/float64(steps))*(math.Pi-0.28)
				r := rMax * math.Pow(math.Sin(theta), 2)
				// Скручивание силовых линий у полюсов (характерно для магнетаров)
				twist := 0.35 * math.Sin(2*theta) * math.Sin(phi)
				x := r * math.Cos(theta)
				y := r * math.Sin(theta) * (projScale + twist*0.3)
				if i == 0 {
					pathD = fmt.Sprintf("M %.1f %.1f", x, y)
				} else {
					pathD += fmt.Sprintf(" L %.1f %.1f", x, y)
				}
			}
			col := "#7aa2f7"
			if sIdx == 0 || sIdx == 1 {
				col = "#7dcfff"
			} else if sIdx >= 3 {
				col = "#bb9af7"
			}
			op := (0.25 + 0.45*math.Abs(projScale)) * (0.35 + 0.65*e)
			fmt.Fprintf(f, `      <path d="%s" fill="none" stroke="%s" stroke-width="1.25" stroke-opacity="%.2f"/>`+"\n", pathD, col, op)

			// Бегущие релятивистские плазмоиды вдоль силовых линий
			if plane%2 == 0 {
				thetaP := 0.25 + math.Mod(p*1.6+float64(sIdx)*0.22, 1.0)*(math.Pi-0.5)
				rp := rMax * math.Pow(math.Sin(thetaP), 2)
				px := rp * math.Cos(thetaP)
				py := rp * math.Sin(thetaP) * projScale
				fmt.Fprintf(f, `      <circle cx="%.1f" cy="%.1f" r="2.6" fill="#7dcfff" fill-opacity="0.9"/>`+"\n", px, py)
			}
		}
	}

	// Ядро нейтронной звезды (R = 10 км, плотность 10^15 г/см3)
	fmt.Fprintf(f, `      <circle cx="0" cy="0" r="34" fill="url(#coreGlow)"/>`+"\n")
	fmt.Fprintf(f, `      <circle cx="0" cy="0" r="11" fill="#ffffff" stroke="#7dcfff" stroke-width="2"/>`+"\n")
	fmt.Fprintf(f, `    </g>`+"\n")

	// Выноски к ядру и магнитным петлям
	fmt.Fprintf(f, `    <polyline points="%.0f,%.0f %.0f,%.0f 150,%.0f" fill="none" stroke="#414868" stroke-width="1" stroke-dasharray="3,3"/>`+"\n", cx-14, cy-10, cx-160, cy-195, cy-195)
	fmt.Fprintf(f, `    <text x="150" y="%.0f" fill="#7dcfff" font-size="11" letter-spacing="1.5">NEUTRON CORE: R ≈ 10 km | M = 1.4 M☉</text>`+"\n", cy-203)
	fmt.Fprintf(f, `    <text x="150" y="%.0f" fill="#565f89" font-size="11">NUCLEAR PASTA CRUST: ρ ≈ 4 × 10¹⁴ g/cm³</text>`+"\n", cy-180)

	// 2. ПРАВАЯ ВЕРХНЯЯ ЗОНА: ПОЛЯРНАЯ ДИАГРАММА ИМПУЛЬСОВ (ROTATIONAL PHASE RADAR)
	rx, ry := 1230.0, 315.0
	radR := 115.0
	fmt.Fprintf(f, `    <text x="%.0f" y="162" fill="#bb9af7" font-size="11" letter-spacing="2.5">ROTATIONAL PULSE PROFILE (P = 7.5477 s)</text>`+"\n", rx-120)

	// Концентрические кольца и сектора полярного радара
	for _, rRing := range []float64{38, 76, 115} {
		fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="%.0f" fill="none" stroke="#292e42" stroke-width="1"/>`+"\n", rx, ry, rRing)
	}
	for s := 0; s < 12; s++ {
		ang := float64(s) * math.Pi / 6.0
		fmt.Fprintf(f, `    <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#1f2335" stroke-width="1"/>`+"\n",
			rx, ry, rx+radR*math.Cos(ang), ry+radR*math.Sin(ang))
	}

	// Полярный лепесток интенсивности рентгеновского пучка
	var polarPath string
	for i := 0; i <= 180; i++ {
		ang := float64(i) * 2 * math.Pi / 180.0
		// Главный полюс и интерпульс с затухающими гармониками коры
		mainBeam := 82.0 * math.Exp(-math.Pow(math.Sin((ang-0.3)/2.0)/0.22, 2))
		subBeam := 48.0 * math.Exp(-math.Pow(math.Sin((ang-3.4)/2.0)/0.28, 2))
		ripple := 8.0 * math.Sin(ang*7.0)
		rr := 22.0 + (mainBeam+subBeam+ripple)*e
		px := rx + rr*math.Cos(ang)
		py := ry + rr*math.Sin(ang)
		if i == 0 {
			polarPath = fmt.Sprintf("M %.1f %.1f", px, py)
		} else {
			polarPath += fmt.Sprintf(" L %.1f %.1f", px, py)
		}
	}
	fmt.Fprintf(f, `    <path d="%s Z" fill="#7aa2f7" fill-opacity="0.16" stroke="#7dcfff" stroke-width="1.6"/>`+"\n", polarPath)

	// Вращающийся луч фазы на радаре
	scanAng := spin - math.Pi/2
	fmt.Fprintf(f, `    <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#f7768e" stroke-width="1.4"/>`+"\n",
		rx, ry, rx+radR*math.Cos(scanAng), ry+radR*math.Sin(scanAng))
	fmt.Fprintf(f, `    <circle cx="%.1f" cy="%.1f" r="3" fill="#f7768e"/>`+"\n", rx, ry)

	// Компактная сводка параметров справа от радара
	tx := 1390.0
	stats := [][2]string{
		{"SPIN PERIOD", "7.547728 s"},
		{"SPIN-DOWN", "4.9 × 10⁻¹⁰ s/s"},
		{"AGE (τ_c)", "~240 YEARS"},
		{"PEAK FLUX", "20 erg/cm²/s"},
		{"ISOTROPIC E", "2 × 10⁴⁶ erg"},
		{"VACUUM BIREF.", "QED ACTIVE"},
	}
	sy := 215.0
	for _, st := range stats {
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" letter-spacing="1">%s</text>`+"\n", tx, sy, st[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#c0caf5" font-size="12" font-weight="bold">%s</text>`+"\n", tx+175, sy, st[1])
		sy += 34
	}

	// 3. ЛОГАРИФМИЧЕСКАЯ ШКАЛА МАГНИТНЫХ ПОЛЕЙ (GAUSS LOG-SCALE: 10^0 .. 10^16 G)
	scaleX, scaleY, scaleW := 1110.0, 505.0, 700.0
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7aa2f7" font-size="11" letter-spacing="2">MAGNETIC FIELD STRENGTH LOG₁₀(B / GAUSS)</text>`+"\n", scaleX, scaleY-14)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#414868" stroke-width="2"/>`+"\n", scaleX, scaleY, scaleX+scaleW, scaleY)

	markers := []struct {
		exp   float64
		label string
		col   string
	}{
		{0, "EARTH (0.5G)", "#565f89"},
		{4, "MRI (10⁴G)", "#7aa2f7"},
		{8, "WHITE DWARF", "#7aa2f7"},
		{12, "PULSAR (10¹²G)", "#9ece6a"},
		{13.64, "QED SCHWINGER", "#e0af68"},
		{15.3, "SGR 1806-20", "#f7768e"},
	}
	for _, m := range markers {
		mx := scaleX + (m.exp/16.0)*scaleW
		fmt.Fprintf(f, `    <line x1="%.1f" y1="%.0f" x2="%.1f" y2="%.0f" stroke="%s" stroke-width="2"/>`+"\n", mx, scaleY-8, mx, scaleY+8, m.col)
		fmt.Fprintf(f, `    <text x="%.1f" y="%.0f" fill="%s" font-size="10" text-anchor="middle" letter-spacing="0.8">%s</text>`+"\n", mx, scaleY+24, m.col, m.label)
	}

	// 4. НИЖНЯЯ ШИРОКОФОРМАТНАЯ ПАНЕЛЬ: КРИВАЯ ГИГАНТСКОЙ ГАММА-ВСПЫШКИ (LIGHTCURVE 0..400 s)
	lcX, lcY, lcW, lcH := 110.0, 660.0, 1700.0, 290.0
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#f7768e" font-size="12" letter-spacing="2.5">GIANT FLARE GAMMA-RAY LIGHTCURVE (20–100 keV) // STARQUAKE CRUST RUPTURE</text>`+"\n", lcX, lcY-14)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="#07080c" stroke="#292e42" stroke-width="1.2"/>`+"\n", lcX, lcY, lcW, lcH)

	// Горизонтальная сетка логарифмической интенсивности
	for g := 1; g <= 4; g++ {
		gy := lcY + (lcH/5.0)*float64(g)
		fmt.Fprintf(f, `    <line x1="%.0f" y1="%.1f" x2="%.0f" y2="%.1f" stroke="#161824" stroke-width="1" stroke-dasharray="4,4"/>`+"\n", lcX, gy, lcX+lcW, gy)
	}

	var flarePath string
	samples := 420
	for i := 0; i <= samples; i++ {
		k := float64(i) / float64(samples)
		px := lcX + k*lcW
		var intensity float64
		if k < 0.08 {
			// Предвспышка (precursor)
			intensity = 0.04 + 0.06*math.Exp(-math.Pow((k-0.05)/0.012, 2))
		} else if k < 0.14 {
			// Острейший главный импульс разрыва коры (0.2 сек)
			intensity = 0.96 * math.Exp(-math.Pow((k-0.105)/0.014, 2))
		} else {
			// Затухающий хвост с пульсациями вращения магнетара (период 7.55 с)
			dt := k - 0.14
			env := 0.56 * math.Exp(-dt*2.4)
			rotMod := 0.65 + 0.35*math.Sin(dt*115.0) + 0.18*math.Cos(dt*230.0)
			intensity = 0.03 + env*rotMod
		}
		py := (lcY + lcH - 18) - intensity*(lcH-38)
		if i == 0 {
			flarePath = fmt.Sprintf("M %.1f %.1f", px, py)
		} else {
			flarePath += fmt.Sprintf(" L %.1f %.1f", px, py)
		}
	}

	// Заливка под кривой и сама кривая вспышки
	areaPath := fmt.Sprintf("%s L %.0f %.0f L %.0f %.0f Z", flarePath, lcX+lcW, lcY+lcH, lcX, lcY+lcH)
	fmt.Fprintf(f, `    <path d="%s" fill="url(#flareGrad)" fill-opacity="0.12"/>`+"\n", areaPath)
	fmt.Fprintf(f, `    <path d="%s" fill="none" stroke="url(#flareGrad)" stroke-width="1.8"/>`+"\n", flarePath)

	// Аннотация главного пика
	peakX := lcX + 0.105*lcW
	fmt.Fprintf(f, `    <line x1="%.1f" y1="%.0f" x2="%.1f" y2="%.0f" stroke="#f7768e" stroke-width="1" stroke-dasharray="2,2"/>`+"\n", peakX, lcY+14, peakX, lcY+lcH)
	fmt.Fprintf(f, `    <text x="%.1f" y="%.0f" fill="#f7768e" font-size="11" letter-spacing="1.2">◀ MAIN SPIKE (0.2s): 10⁴⁷ erg/s (&gt; 250,000 YR SOLAR OUTPUT)</text>`+"\n", peakX+10, lcY+30)

	// Подписи оси времени снизу
	timeLabels := [][2]string{
		{"0.08", "t = 0s (RUPTURE)"},
		{"0.30", "+80s (PULSATING TAIL)"},
		{"0.60", "+200s (TRAPPED FIREBALL)"},
		{"0.92", "+380s (IONOSPHERE RECOVERY)"},
	}
	for _, tl := range timeLabels {
		var pos float64
		fmt.Sscanf(tl[0], "%f", &pos)
		fmt.Fprintf(f, `    <text x="%.1f" y="%.0f" fill="#565f89" font-size="11" letter-spacing="1.2">%s</text>`+"\n", lcX+pos*lcW, lcY+lcH+22, tl[1])
	}

	fmt.Fprintln(f, "  </g>\n</svg>")
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "anim" {
		os.RemoveAll("/tmp/mag_frames")
		os.MkdirAll("/tmp/mag_frames", 0755)
		animFrames := 90 // 3.0 сек плавного цикла вращения магнитосферы
		var wg sync.WaitGroup
		sem := make(chan struct{}, runtime.NumCPU())
		for i := 0; i < animFrames; i++ {
			wg.Add(1)
			sem <- struct{}{}
			go func(idx int) {
				defer wg.Done()
				defer func() { <-sem }()
				p := float64(idx) / float64(animFrames-1)
				renderFrame(fmt.Sprintf("/tmp/mag_frames/f_%03d.svg", idx), p)
			}(i)
		}
		wg.Wait()
		return
	}
	renderFrame("/tmp/mag_final.svg", 1.0)
}

```

## `docs/wallpaper/art_pulsar_hud.go`
```go
package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"runtime"
	"sync"
)

func easeOutCubic(t float64) float64 { return 1 - math.Pow(1-t, 3) }

type PulseRow struct {
	YBase  float64
	Energy float64
	Points [][2]float64
}

func generateRows(w, h float64) []PulseRow {
	rng := rand.New(rand.NewSource(1967))
	rows, cols := 76, 150
	boxW, boxH := 560.0, 680.0
	startX, startY := (w-boxW)/2, (h-boxH)/2+28

	out := make([]PulseRow, rows)
	for r := 0; r < rows; r++ {
		yBase := startY + float64(r)*(boxH/float64(rows))
		p1, p2, p3 := 0.34+rng.Float64()*0.32, 0.42+rng.Float64()*0.16, 0.30+rng.Float64()*0.40
		h1, h2, h3 := 26.0+rng.Float64()*52.0, 18.0+rng.Float64()*42.0, 10.0+rng.Float64()*24.0

		pts := make([][2]float64, cols+1)
		var energySum float64
		for c := 0; c <= cols; c++ {
			u := float64(c) / float64(cols)
			x := startX + u*boxW
			env := math.Exp(-math.Pow((u-0.5)/0.21, 2))
			g1 := h1 * math.Exp(-math.Pow((u-p1)/0.042, 2))
			g2 := h2 * math.Exp(-math.Pow((u-p2)/0.028, 2))
			g3 := h3 * math.Exp(-math.Pow((u-p3)/0.055, 2))
			jitter := (rng.Float64() - 0.5) * 4.2
			amp := env * (g1 + g2 + g3 + jitter)
			if amp > 0 {
				energySum += amp
			}
			pts[c] = [2]float64{x, yBase - amp}
		}
		out[r] = PulseRow{YBase: yBase, Energy: energySum, Points: pts}
	}
	return out
}

func renderFrame(filename string, rows []PulseRow, animProgress float64) {
	w, h := 1920.0, 1080.0
	boxW, boxH := 560.0, 680.0
	startX, startY := (w-boxW)/2, (h-boxH)/2+28
	endX := startX + boxW

	e := easeOutCubic(animProgress)
	activeRows := int(math.Round(float64(len(rows)) * e))

	f, _ := os.Create(filename)
	defer f.Close()

	ns := "http" + "://www." + "w3.org/" + "2000/svg"
	fmt.Fprintf(f, `<svg xmlns="%s" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">
  <defs>
    <linearGradient id="wave" x1="0%%" y1="0%%" x2="100%%" y2="0%%">
      <stop offset="0%%" stop-color="#bb9af7"/>
      <stop offset="50%%" stop-color="#7aa2f7"/>
      <stop offset="100%%" stop-color="#7dcfff"/>
    </linearGradient>
  </defs>
  <rect width="100%%" height="100%%" fill="#000000"/>
  <g font-family="'JetBrainsMono Nerd Font', monospace">
`, ns, w, h, w, h)

	// Угловые скобки и шкала фазы (сразу видимы, без фейда)
	bx0, by0 := startX-24, startY-48
	bx1, by1 := endX+24, startY+boxH+18
	fmt.Fprintf(f, `    <path d="M %.0f %.0f L %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f L %.0f %.0f" fill="none" stroke="#414868" stroke-width="1.4"/>`+"\n",
		bx0, by0+16, bx0, by0, bx0+16, by0,
		bx1-16, by0, bx1, by0, bx1, by0+16,
		bx0, by1-16, bx0, by1, bx0+16, by1,
		bx1-16, by1, bx1, by1, bx1, by1-16)

	for i := 0; i <= 10; i++ {
		tx := startX + (boxW/10.0)*float64(i)
		tickH := 5.0
		if i%5 == 0 {
			tickH = 9.0
		}
		fmt.Fprintf(f, `    <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#565f89" stroke-width="1"/>`+"\n", tx, by1+10, tx, by1+10+tickH)
	}
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" letter-spacing="2">PHASE -0.50 (-668 ms)</text>`+"\n", startX, by1+34)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7aa2f7" font-size="11" text-anchor="middle" letter-spacing="2">MERIDIAN [0.00]</text>`+"\n", w/2, by1+34)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" text-anchor="end" letter-spacing="2">PHASE +0.50 (+668 ms)</text>`+"\n", endX, by1+34)

	// ЛЕВАЯ ПАНЕЛЬ: АСТРОФИЗИЧЕСКИЙ ПАСПОРТ ОБЪЕКТА
	lx, lw, ly := 155.0, 410.0, startY-15
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7dcfff" font-size="11" letter-spacing="3">MULLARD RADIO ASTRONOMY OBS.</text>`+"\n", lx, ly)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#c0caf5" font-size="26" font-weight="bold" letter-spacing="2">PSR B1919+21</text>`+"\n", lx, ly+32)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="13" letter-spacing="1.5">CATALOG: CP 1919 // FIRST PULSAR</text>`+"\n", lx, ly+54)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", lx, ly+70, lx+lw, ly+70)

	leftMetrics := [][2]string{
		{"DISCOVERY DATE", "28 NOV 1967 (CAMBRIDGE)"},
		{"OBSERVERS", "BELL BURNELL &amp; HEWISH"},
		{"CONSTELLATION", "VULPECULA (RA 19h 21m)"},
		{"EQUATORIAL DEC", "+21° 53' 02.25\" (J2000)"},
		{"GALACTIC COORD", "l = 55.78°   b = +3.50°"},
		{"DISTANCE / PARALLAX", "2,283 LY  (0.70 kpc)"},
		{"NEUTRON CORE", "1.40 M☉  |  R ≈ 10.4 km"},
		{"MAGNETIC FIELD", "1.36 × 10¹² GAUSS"},
	}
	curY := ly + 102
	for _, m := range leftMetrics {
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="12" letter-spacing="1.2">%s</text>`+"\n", lx, curY, m[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#a9b1d6" font-size="12" text-anchor="end" letter-spacing="1">%s</text>`+"\n", lx+lw, curY, m[1])
		curY += 30
	}

	profY := curY + 28
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", lx, profY-16, lx+lw, profY-16)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7aa2f7" font-size="11" letter-spacing="2">FOLDED PULSE WAVEFORM (MEAN)</text>`+"\n", lx, profY+6)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="110" fill="#090a0f" stroke="#292e42" stroke-width="1"/>`+"\n", lx, profY+18, lw)

	var profPath string
	for i := 0; i <= 120; i++ {
		k := float64(i) / 120.0
		px := lx + k*lw
		py := (profY + 114) - 78*math.Exp(-math.Pow((k-0.48)/0.055, 2)) - 34*math.Exp(-math.Pow((k-0.57)/0.032, 2))
		if i == 0 {
			profPath = fmt.Sprintf("M %.1f %.1f", px, py)
		} else {
			profPath += fmt.Sprintf(" L %.1f %.1f", px, py)
		}
	}
	fmt.Fprintf(f, `    <path d="%s" fill="none" stroke="#7dcfff" stroke-width="1.6"/>`+"\n", profPath)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="10" letter-spacing="1.5">W50 = 31.4 ms   |   W10 = 42.1 ms</text>`+"\n", lx, profY+146)
	fmt.Fprintf(f, `    <polyline points="%.0f,%.0f %.0f,%.0f %.0f,%.0f" fill="none" stroke="#414868" stroke-width="1" stroke-dasharray="3,3"/>`+"\n", lx+lw+12, ly+32, bx0-28, ly+32, bx0, ly+60)
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="2.5" fill="#7dcfff"/>`+"\n", bx0, ly+60)

	rx, rw, ry := endX+115.0, 410.0, startY-15
	statusText := fmt.Sprintf("ACQUIRING STACK: %02d / %02d", activeRows, len(rows))
	statusCol := "#e0af68"
	if activeRows >= len(rows) {
		statusText = "STATUS: PHASE LOCKED // 76 CYCLES"
		statusCol = "#9ece6a"
	}

	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="11" letter-spacing="3">HAROLD CRAFT PLOT // ARECIBO</text>`+"\n", rx, ry)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#c0caf5" font-size="26" font-weight="bold" letter-spacing="2">P₀ = 1.337301 s</text>`+"\n", rx, ry+32)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="%s" font-size="13" letter-spacing="1.5">%s</text>`+"\n", rx, ry+54, statusCol, statusText)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", rx, ry+70, rx+rw, ry+70)

	rightMetrics := [][2]string{
		{"ROTATION FREQ (ν)", "0.74777417 Hz"},
		{"SPIN-DOWN (Ṗ)", "1.34809 × 10⁻¹⁵ s/s"},
		{"SPIN-DOWN LOSS (Ė)", "2.26 × 10³¹ erg/s"},
		{"DISPERSION (DM)", "12.4370 pc cm⁻³"},
		{"RECEIVER FREQ", "408.0 MHz (BAND 4)"},
		{"FLUX DENSITY S408", "57.0 mJy (MEAN)"},
		{"STEP CADENCE", "1.33730119 s / LINE"},
		{"WINDOW DURATION", "101.63 SECONDS"},
	}
	curY = ry + 102
	for _, m := range rightMetrics {
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="12" letter-spacing="1.2">%s</text>`+"\n", rx, curY, m[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#a9b1d6" font-size="12" text-anchor="end" letter-spacing="1">%s</text>`+"\n", rx+rw, curY, m[1])
		curY += 30
	}

	specY := curY + 28
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", rx, specY-16, rx+rw, specY-16)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="11" letter-spacing="2">SINGLE-PULSE INTENSITY (1..76)</text>`+"\n", rx, specY+6)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="110" fill="#090a0f" stroke="#292e42" stroke-width="1"/>`+"\n", rx, specY+18, rw)

	// Гистограмма реальной энергии по всем 76 строкам (зажигается по мере прорисовки волн)
	barW := (rw - 20) / float64(len(rows))
	for b := 0; b < len(rows); b++ {
		normE := math.Min(1.0, rows[b].Energy/1450.0)
		bh := 10.0 + normE*82.0
		bx := rx + 10 + float64(b)*barW
		by := (specY + 120) - bh
		col := "#292e42"
		op := 0.35
		if b < activeRows {
			op = 0.9
			if normE > 0.72 {
				col = "#7dcfff"
			} else if normE > 0.45 {
				col = "#7aa2f7"
			} else {
				col = "#bb9af7"
			}
		}
		fmt.Fprintf(f, `    <rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s" fill-opacity="%.2f"/>`+"\n",
			bx, by, math.Max(1.8, barW*0.72), bh, col, op)
	}
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="10" letter-spacing="1.5">NULLING FRACTION: 4.2%%  |  MODULATION: 1.84</text>`+"\n", rx, specY+146)
	fmt.Fprintf(f, `    <polyline points="%.0f,%.0f %.0f,%.0f %.0f,%.0f" fill="none" stroke="#414868" stroke-width="1" stroke-dasharray="3,3"/>`+"\n", rx-12, ry+32, bx1+28, ry+32, bx1, ry+60)
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="2.5" fill="#bb9af7"/>`+"\n", bx1, ry+60)
	fmt.Fprintln(f, `  </g>`)

	// Анимированная прорисовка только центральных волн пульсара
	for r := 0; r < activeRows; r++ {
		row := rows[r]
		var d string
		for c, pt := range row.Points {
			if c == 0 {
				d = fmt.Sprintf("M %.1f %.1f", pt[0], pt[1])
			} else {
				d += fmt.Sprintf(" L %.1f %.1f", pt[0], pt[1])
			}
		}
		fillPath := fmt.Sprintf("%s L %.1f %.1f L %.1f %.1f Z", d, endX, row.YBase+45, startX, row.YBase+45)
		op := 0.42 + 0.58*(float64(r)/float64(len(rows)))
		fmt.Fprintf(f, `  <path d="%s" fill="#000000" stroke="none"/>`+"\n", fillPath)
		fmt.Fprintf(f, `  <path d="%s" fill="none" stroke="url(#wave)" stroke-width="1.55" stroke-opacity="%.2f"/>`+"\n", d, op)
	}
	fmt.Fprintln(f, `</svg>`)
}

func main() {
	rows := generateRows(1920.0, 1080.0)
	if len(os.Args) > 1 && os.Args[1] == "anim" {
		os.RemoveAll("/tmp/pulsar_hud_frames")
		os.MkdirAll("/tmp/pulsar_hud_frames", 0755)
		animFrames := 70 // 2.33 сек прорисовка волн
		var wg sync.WaitGroup
		sem := make(chan struct{}, runtime.NumCPU())
		for i := 0; i < animFrames; i++ {
			wg.Add(1)
			sem <- struct{}{}
			go func(idx int) {
				defer wg.Done()
				defer func() { <-sem }()
				p := float64(idx) / float64(animFrames-1)
				renderFrame(fmt.Sprintf("/tmp/pulsar_hud_frames/f_%03d.svg", idx), rows, p)
			}(i)
		}
		wg.Wait()
		return
	}
	renderFrame("/tmp/pulsar_hud_final.svg", rows, 1.0)
}

```

## `docs/wallpaper/art_voyager.go`
```go
package main

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"sync"
)

func easeOutCubic(t float64) float64 { return 1 - math.Pow(1-t, 3) }

func renderFrame(filename string, p float64) {
	w, h := 1920.0, 1080.0
	sx, sy := 560.0, 395.0 // Положение Солнца (смещено влево для вытянутой гелиосферы вправо)

	e := easeOutCubic(p)
	pulsePhase := math.Mod(p*3.0, 1.0) // бегущие радиоимпульсы DSN к Земле

	f, _ := os.Create(filename)
	defer f.Close()

	ns := "http" + "://www." + "w3.org/" + "2000/svg"
	fmt.Fprintf(f, `<svg xmlns="%s" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">
  <defs>
    <radialGradient id="sunGlow" cx="50%%" cy="50%%" r="50%%">
      <stop offset="0%%" stop-color="#ffffff"/>
      <stop offset="25%%" stop-color="#e0af68"/>
      <stop offset="65%%" stop-color="#e0af68" stop-opacity="0.25"/>
      <stop offset="100%%" stop-color="#000000" stop-opacity="0"/>
    </radialGradient>
    <linearGradient id="heliosphere" x1="0%%" y1="0%%" x2="100%%" y2="0%%">
      <stop offset="0%%" stop-color="#7aa2f7" stop-opacity="0.14"/>
      <stop offset="70%%" stop-color="#bb9af7" stop-opacity="0.06"/>
      <stop offset="100%%" stop-color="#000000" stop-opacity="0"/>
    </linearGradient>
    <linearGradient id="velGrad" x1="0%%" y1="0%%" x2="100%%" y2="0%%">
      <stop offset="0%%" stop-color="#e0af68"/>
      <stop offset="35%%" stop-color="#7dcfff"/>
      <stop offset="100%%" stop-color="#bb9af7"/>
    </linearGradient>
  </defs>
  <rect width="100%%" height="100%%" fill="#000000"/>
  <g font-family="'IntoneMono Nerd Font', 'Iosevka Nerd Font', monospace">
`, ns, w, h, w, h)

	// ВЕРХНИЙ ТЕХНИЧЕСКИЙ ЗАГОЛОВОК
	fmt.Fprintf(f, `    <text x="110" y="74" fill="#7dcfff" font-size="11" letter-spacing="3">NASA / JPL DEEP SPACE NETWORK // INTERSTELLAR MISSION</text>
    <text x="110" y="106" fill="#c0caf5" font-size="28" font-weight="bold" letter-spacing="2">VOYAGER 1 &amp; 2 // GRAND TOUR</text>
    <text x="680" y="106" fill="#bb9af7" font-size="14" letter-spacing="1.5">LAUNCH: AUG–SEP 1977  |  JUPITER–SATURN–URANUS–NEPTUNE</text>
    <text x="1810" y="106" fill="#9ece6a" font-size="13" text-anchor="end" letter-spacing="1.5">STATUS: INTERSTELLAR MEDIUM</text>
    <line x1="110" y1="122" x2="1810" y2="122" stroke="#292e42" stroke-width="1.2"/>
`)

	// 1. ГРАНИЦА ГЕЛИОСФЕРЫ И УДАРНАЯ ВОЛНА (TERMINATION SHOCK & HELIOPAUSE)
	// Параболическая оболочка гелиопаузы (встречный межзвёздный ветер слева, хвост вправо)
	fmt.Fprintf(f, `    <path d="M 1180,150 Q 210,160 210,395 Q 210,630 1180,640" fill="url(#heliosphere)" stroke="#414868" stroke-width="1.3" stroke-dasharray="5,4"/>`+"\n")
	fmt.Fprintf(f, `    <path d="M 1150,185 Q 265,195 265,395 Q 265,595 1150,605" fill="none" stroke="#292e42" stroke-width="1" stroke-dasharray="2,3"/>`+"\n")
	fmt.Fprintf(f, `    <text x="235" y="232" fill="#565f89" font-size="10" letter-spacing="1.5" transform="rotate(-48 235,232)">HELIOPAUSE (~121 AU)</text>`+"\n")
	fmt.Fprintf(f, `    <text x="292" y="255" fill="#414868" font-size="10" letter-spacing="1.5" transform="rotate(-46 292,255)">TERMINATION SHOCK (~94 AU)</text>`+"\n")

	// 2. ОРБИТЫ ПЛАНЕТ СОЛНЕЧНОЙ СИСТЕМЫ (перспективный наклон 0.55)
	tilt := 0.55
	planets := []struct {
		name string
		r    float64
		ang  float64
		col  string
		rad  float64
	}{
		{"EARTH (1 AU)", 42, 0.3, "#7dcfff", 3.0},
		{"JUPITER (5.2 AU)", 95, -0.75, "#e0af68", 5.5},
		{"SATURN (9.5 AU)", 148, -0.25, "#bb9af7", 4.8},
		{"URANUS (19.2 AU)", 205, 0.55, "#7dcfff", 4.0},
		{"NEPTUNE (30.1 AU)", 260, 1.05, "#7aa2f7", 4.0},
	}

	for _, pl := range planets {
		fmt.Fprintf(f, `    <ellipse cx="%.0f" cy="%.0f" rx="%.0f" ry="%.1f" fill="none" stroke="#1f2335" stroke-width="1.1"/>`+"\n",
			sx, sy, pl.r, pl.r*tilt)
		px := sx + pl.r*math.Cos(pl.ang)
		py := sy + pl.r*math.Sin(pl.ang)*tilt
		fmt.Fprintf(f, `    <circle cx="%.1f" cy="%.1f" r="%.1f" fill="%s"/>`+"\n", px, py, pl.rad, pl.col)
		fmt.Fprintf(f, `    <text x="%.1f" y="%.1f" fill="#565f89" font-size="9" letter-spacing="0.8">%s</text>`+"\n", px+8, py+3, pl.name)
	}

	// Солнце в фокусе орбит
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="24" fill="url(#sunGlow)"/>`+"\n", sx, sy)
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="6" fill="#ffffff"/>`+"\n", sx, sy)

	// 3. ГИПЕРБОЛИЧЕСКИЕ ТРАЕКТОРИИ VOYAGER 1 И VOYAGER 2
	// Voyager 1: Земля -> Юпитер -> Сатурн -> резкий уход вверх (+35 deg) за гелиопаузу
	v1Points := [][2]float64{
		{sx + 40, sy + 7},
		{sx + 69, sy - 35},
		{sx + 143, sy - 20},
		{sx + 260, sy - 95},
		{sx + 410, sy - 175},
		{sx + 560, sy - 235},
	}
	// Voyager 2: Земля -> Юпитер -> Сатурн -> Уран -> Нептун -> уход вниз (-48 deg)
	v2Points := [][2]float64{
		{sx + 38, sy + 11},
		{sx + 62, sy - 28},
		{sx + 135, sy - 12},
		{sx + 175, sy + 58},
		{sx + 130, sy + 124},
		{sx + 290, sy + 185},
		{sx + 470, sy + 225},
	}

	drawTrajectory := func(pts [][2]float64, col, label, distTag string, prog float64) {
		// Строим гладкую ломаную с интерполяцией текущей позиции зонда
		totalSegs := float64(len(pts) - 1)
		curPos := prog * totalSegs
		fullIdx := int(curPos)
		frac := curPos - float64(fullIdx)

		d := fmt.Sprintf("M %.1f %.1f", pts[0][0], pts[0][1])
		curX, curY := pts[0][0], pts[0][1]
		for i := 0; i < len(pts)-1; i++ {
			if i < fullIdx {
				d += fmt.Sprintf(" L %.1f %.1f", pts[i+1][0], pts[i+1][1])
				curX, curY = pts[i+1][0], pts[i+1][1]
			} else if i == fullIdx {
				curX = pts[i][0] + (pts[i+1][0]-pts[i][0])*frac
				curY = pts[i][1] + (pts[i+1][1]-pts[i][1])*frac
				d += fmt.Sprintf(" L %.1f %.1f", curX, curY)
				break
			}
		}

		// Пунктирный прогноз полной траектории
		var fullD string
		for i, pt := range pts {
			if i == 0 {
				fullD = fmt.Sprintf("M %.1f %.1f", pt[0], pt[1])
			} else {
				fullD += fmt.Sprintf(" L %.1f %.1f", pt[0], pt[1])
			}
		}
		fmt.Fprintf(f, `    <path d="%s" fill="none" stroke="%s" stroke-width="1" stroke-opacity="0.22" stroke-dasharray="3,3"/>`+"\n", fullD, col)
		fmt.Fprintf(f, `    <path d="%s" fill="none" stroke="%s" stroke-width="2.0"/>`+"\n", d, col)

		// Луч радиосвязи DSN от зонда обратно к Земле с бегущим импульсом
		earthX, earthY := sx+40, sy+7
		fmt.Fprintf(f, `    <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="0.8" stroke-opacity="0.25" stroke-dasharray="2,4"/>`+"\n",
			curX, curY, earthX, earthY, col)
		pktX := curX + (earthX-curX)*pulsePhase
		pktY := curY + (earthY-curY)*pulsePhase
		fmt.Fprintf(f, `    <circle cx="%.1f" cy="%.1f" r="2.2" fill="%s"/>`+"\n", pktX, pktY, col)

		// Маркер самого зонда
		fmt.Fprintf(f, `    <circle cx="%.1f" cy="%.1f" r="4.5" fill="#000000" stroke="%s" stroke-width="2"/>`+"\n", curX, curY, col)
		fmt.Fprintf(f, `    <text x="%.1f" y="%.1f" fill="%s" font-size="11" font-weight="bold" letter-spacing="1">%s</text>`+"\n", curX+10, curY-4, col, label)
		fmt.Fprintf(f, `    <text x="%.1f" y="%.1f" fill="#a9b1d6" font-size="10">%s</text>`+"\n", curX+10, curY+10, distTag)
	}

	drawTrajectory(v1Points, "#7dcfff", "VOYAGER 1", fmt.Sprintf("%.1f AU | 16.9 km/s", 1.0+168.4*e), e)
	drawTrajectory(v2Points, "#bb9af7", "VOYAGER 2", fmt.Sprintf("%.1f AU | 15.3 km/s", 1.0+141.2*e), e)

	// 4. ПРАВАЯ ВЕРХНЯЯ ПАНЕЛЬ: ТЕЛЕМЕТРИЯ БОРТОВЫХ СИСТЕМ И DSN
	rx, rw, ry := 1255.0, 555.0, 162.0
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7dcfff" font-size="11" letter-spacing="2.5">SPACECRAFT TELEMETRY // MHW-RTG &amp; S/X-BAND</text>`+"\n", rx, ry)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="440" fill="#07080c" stroke="#292e42" stroke-width="1.2"/>`+"\n", rx, ry+14, rw)

	// Две карточки зондов внутри правой панели
	vRows := [][3]string{
		{"PARAMETER", "VOYAGER 1", "VOYAGER 2"},
		{"LAUNCH DATE", "05 SEP 1977", "20 AUG 1977"},
		{"HELIOCENTRIC DIST", "169.4 AU (25.3B km)", "142.2 AU (21.3B km)"},
		{"ONE-WAY LIGHT TIME", "23h 28m 14s", "19h 42m 08s"},
		{"HELIO VELOCITY", "16.99 km/s (3.58 AU/y)", "15.36 km/s (3.24 AU/y)"},
		{"ECLIPTIC INCLIN.", "+35.7° (NORTH)", "-48.2° (SOUTH)"},
		{"RTG POWER (Pu-238)", "224 W (470 W @ 1977)", "229 W (470 W @ 1977)"},
		{"TX POWER / FREQ", "22.4 W @ 8.42 GHz", "22.4 W @ 8.42 GHz"},
		{"RX SIGNAL AT DSN", "-158 dBm (10⁻¹⁹ W)", "-156 dBm (10⁻¹⁹ W)"},
		{"ACTIVE SENSORS", "MAG, PWS, CRS, LECP", "MAG, PWS, CRS, LECP, PLS"},
	}

	curY := ry + 44
	for i, row := range vRows {
		c0, c1, c2 := "#565f89", "#a9b1d6", "#a9b1d6"
		if i == 0 {
			c0, c1, c2 = "#565f89", "#7dcfff", "#bb9af7"
		}
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="%s" font-size="11" letter-spacing="0.8">%s</text>`+"\n", rx+18, curY, c0, row[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="%s" font-size="11" text-anchor="end">%s</text>`+"\n", rx+365, curY, c1, row[1])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="%s" font-size="11" text-anchor="end">%s</text>`+"\n", rx+rw-18, curY, c2, row[2])
		if i == 0 {
			fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1"/>`+"\n", rx+18, curY+10, rx+rw-18, curY+10)
			curY += 10
		}
		curY += 38
	}

	// 5. НИЖНЯЯ ШИРОКОФОРМАТНАЯ ДИАГРАММА: ГРАВИТАЦИОННЫЕ МАНЁВРЫ (VELOCITY vs DISTANCE)
	gx, gy, gw, gh := 110.0, 675.0, 1700.0, 275.0
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#e0af68" font-size="12" letter-spacing="2.5">GRAVITY ASSIST VELOCITY PROFILE // HELIOCENTRIC SPEED (km/s) vs DISTANCE (AU)</text>`+"\n", gx, gy-14)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="#07080c" stroke="#292e42" stroke-width="1.2"/>`+"\n", gx, gy, gw, gh)

	// Линия третьей космической скорости (Solar System Escape Velocity ~ sqrt(2*GM/r))
	var escPath string
	for i := 0; i <= 160; i++ {
		k := float64(i) / 160.0
		au := 1.0 + k*39.0
		vEsc := 42.1 / math.Sqrt(au)
		px := gx + k*gw
		py := (gy + gh - 20) - (vEsc/46.0)*(gh-40)
		if i == 0 {
			escPath = fmt.Sprintf("M %.1f %.1f", px, py)
		} else {
			escPath += fmt.Sprintf(" L %.1f %.1f", px, py)
		}
	}
	fmt.Fprintf(f, `    <path d="%s" fill="none" stroke="#f7768e" stroke-width="1.2" stroke-dasharray="5,4" stroke-opacity="0.75"/>`+"\n", escPath)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#f7768e" font-size="10" letter-spacing="1">SOLAR ESCAPE VELOCITY v_esc(r)</text>`+"\n", gx+gw-260, gy+gh-46)

	// Ступенчатая кривая разгона Voyager 2 (Земля 36 -> Юпитер 5.2 AU -> Сатурн 9.5 AU -> Уран 19.2 AU -> Нептун 30.1 AU)
	flybys := [][2]float64{
		{1.0, 36.5},
		{2.5, 22.0},
		{5.0, 14.2},
		{5.3, 27.8}, // скачок скорости у Юпитера!
		{7.5, 21.5},
		{9.4, 17.5},
		{9.7, 24.4}, // скачок скорости у Сатурна!
		{14.5, 19.2},
		{19.0, 16.5},
		{19.4, 20.6}, // скачок скорости у Урана!
		{25.0, 18.2},
		{29.9, 16.4},
		{30.3, 19.4}, // скачок скорости у Нептуна!
		{40.0, 16.8},
	}

	var velPath string
	maxIdx := int(float64(len(flybys)-1) * e)
	for i := 0; i <= maxIdx; i++ {
		au, vel := flybys[i][0], flybys[i][1]
		px := gx + ((au-1.0)/39.0)*gw
		py := (gy + gh - 20) - (vel/46.0)*(gh-40)
		if i == 0 {
			velPath = fmt.Sprintf("M %.1f %.1f", px, py)
		} else {
			velPath += fmt.Sprintf(" L %.1f %.1f", px, py)
		}
	}
	fmt.Fprintf(f, `    <path d="%s" fill="none" stroke="url(#velGrad)" stroke-width="2.2"/>`+"\n", velPath)

	// Маркеры пиков гравитационных манёвров
	assistTags := []struct {
		au, vel float64
		label   string
	}{
		{5.3, 27.8, "▲ JUPITER ASSIST (+13.6 km/s)"},
		{9.7, 24.4, "▲ SATURN ASSIST (+6.9 km/s)"},
		{19.4, 20.6, "▲ URANUS ASSIST (+4.1 km/s)"},
		{30.3, 19.4, "▲ NEPTUNE FLYBY (+3.0 km/s)"},
	}
	for _, tag := range assistTags {
		px := gx + ((tag.au-1.0)/39.0)*gw
		py := (gy + gh - 20) - (tag.vel/46.0)*(gh-40)
		fmt.Fprintf(f, `    <circle cx="%.1f" cy="%.1f" r="3.5" fill="#7dcfff"/>`+"\n", px, py)
		fmt.Fprintf(f, `    <text x="%.1f" y="%.1f" fill="#7dcfff" font-size="10" letter-spacing="0.8">%s</text>`+"\n", px+8, py-6, tag.label)
	}

	// Ось расстояний снизу (1 AU .. 40 AU)
	for _, auTick := range []float64{1, 5, 10, 15, 20, 25, 30, 35, 40} {
		tx := gx + ((auTick-1.0)/39.0)*gw
		fmt.Fprintf(f, `    <line x1="%.1f" y1="%.0f" x2="%.1f" y2="%.0f" stroke="#565f89" stroke-width="1"/>`+"\n", tx, gy+gh, tx, gy+gh+7)
		fmt.Fprintf(f, `    <text x="%.1f" y="%.0f" fill="#565f89" font-size="10" text-anchor="middle">%.0f AU</text>`+"\n", tx, gy+gh+22, auTick)
	}

	fmt.Fprintln(f, "  </g>\n</svg>")
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "anim" {
		os.RemoveAll("/tmp/voyager_frames")
		os.MkdirAll("/tmp/voyager_frames", 0755)
		animFrames := 90 // 3.0 сек полёта + 5 сек удержания финала
		var wg sync.WaitGroup
		sem := make(chan struct{}, runtime.NumCPU())
		for i := 0; i < animFrames; i++ {
			wg.Add(1)
			sem <- struct{}{}
			go func(idx int) {
				defer wg.Done()
				defer func() { <-sem }()
				p := float64(idx) / float64(animFrames-1)
				renderFrame(fmt.Sprintf("/tmp/voyager_frames/f_%03d.svg", idx), p)
			}(i)
		}
		wg.Wait()
		return
	}
	renderFrame("/tmp/voyager_final.svg", 1.0)
}

```

## `docs/wallpaper/PROMPT.md`
```md
# Prompt Template: Generative Astrophysics & Cosmology Wallpapers (Go + SVG + Sway)

Скопируйте этот промпт и замените `[ОБЪЕКТ / ЯВЛЕНИЕ]` на нужную тему (например: *система экзопланет TRAPPIST-1 и транзитная фотометрия*, *диаграмма Герцшпрунга — Рассела*, *гамма-всплеск GRB 221009A*, *реликтовое излучение CMB*, *траектория телескопа James Webb в точке L2*):

---

```text
Напиши автономный скрипт на Go (только стандартная библиотека: fmt, math, math/rand, os, runtime, sync), который генерирует векторный SVG (1920x1080) в стиле научной астрофизической инфографики (Technical Sci-Fi HUD / Observatory Telemetry Plot) на тему: [ОБЪЕКТ / ЯВЛЕНИЕ].

Требования к визуалу, архитектуре и анимации:
1. Фон, палитра и шрифт:
   - Строго чистый чёрный фон (#000000) без градиентов и бандинга.
   - Палитра Tokyo Night: циановый (#7dcfff), холодный синий (#7aa2f7), лавандовый (#bb9af7), мятный (#9ece6a), янтарный (#e0af68), коралловый (#f7768e), основной текст (#c0caf5, #a9b1d6), сетка и подписи (#565f89, #414868, #292e42).
   - Шрифт: 'IntoneMono Nerd Font', 'Iosevka Nerd Font', monospace.
   - В SVG-тексте обязательно экранировать спецсимволы XML (& -> &amp;, < -> &lt;, > -> &gt;).

2. Уникальная нешаблонная компоновка:
   - Не используй один и тот же макет с двумя одинаковыми текстовыми колонками по краям. Подбери инженерную архитектуру экрана под физику конкретного явления (например: широкоформатная кривая блеска или график гравитационных манёвров во всю нижнюю треть, полярный радар вращения, логарифмическая шкала величин, орбитальный план или карта проекции Мольвейде).
   - Вся текстовая и графическая инфографика пишется на английском языке с реальными физическими величинами, координатами, формулами и параметрами инструментов/обсерваторий.

3. Режимы работы и анимация:
   - Без аргументов: скрипт сохраняет финальный SVG (`/tmp/<name>_final.svg`).
   - С аргументом `anim`: многопоточно (через горутины по `runtime.NumCPU()`) рендерит 75–90 кадров.
   - Боковая/верхняя инфографика видна сразу с первого кадра без фейда. Анимируется только сам физический процесс (орбитальное движение, распространение волны, прорисовка кривой блеска, сканирование луча или бегущие радиоимпульсы) с синхронными живыми индикаторами в HUD.
   - Where appropriate, make the motion cyclic/smooth and freeze the final frame for 5 seconds at the end of the video (`-vf "tpad=stop_mode=clone:stop_duration=5"`).

4. Вывод и запуск:
   - Разбей код на 2–3 компактные части (`cat << 'EOF'`), чтобы ничего не обрезалось при вставке в терминал.
   - В конце дай готовую команду сборки и запуска через `nix-shell -p go resvg ffmpeg mpvpaper` (растеризация через `resvg`, сборка видео `libx264 -pix_fmt yuv420p -crf 14`, фоновая подложка `swaybg` и разовое проигрывание поверх через `mpvpaper`).
```

```

## `.gitignore`
```gitignore
raw.links
/result

config/aichat/messages.md

```

## `nixos/flake.nix`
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
            ./hosts/${name}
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

  hardware.bluetooth.enable = true;
  hardware.bluetooth.settings.General.Experimental = true;
  services.blueman.enable = true;
  services.power-profiles-daemon.enable = false;
  services.thermald.enable = false;
  services.fwupd.enable = true;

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
{ config, pkgs, lib, ... }:

{
  imports = [
    ./hardware.nix
    ../common-laptop.nix
    ../../modules
  ];

  networking.hostName = "fat";

  boot.kernelParams = [
    "amd_pstate=active"
    "amdgpu.sg_display=0"
    "thinkpad_acpi.fan_control=1"
    "transparent_hugepage=madvise"
    "mem_sleep_default=s2idle"
  ];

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

  services.tlp.settings = {
    CPU_BOOST_ON_AC = 1;
    CPU_BOOST_ON_BAT = 0;
    CPU_SCALING_GOVERNOR_ON_AC = "powersave";
    CPU_SCALING_GOVERNOR_ON_BAT = "powersave";
    CPU_ENERGY_PERF_POLICY_ON_AC = "balance_performance";
    CPU_ENERGY_PERF_POLICY_ON_BAT = "power";
    PLATFORM_PROFILE_ON_AC = "balanced";
    PLATFORM_PROFILE_ON_BAT = "low-power";
  };

  services.thinkfan.levels = [
    [ 0 0 62 ]
    [ 1 55 69 ]
    [ 3 65 76 ]
    [ 5 72 83 ]
    [ 7 80 32767 ]
  ];

  mySystem.ai = {
    modelPath = "${config.users.users.${config.mySystem.user}.home}/.local/share/llama-models/qwen2.5-coder-14b-instruct-q4_k_m.gguf";
    threads = 8;
    contextSize = 16384;
  };

  programs.steam = {
    enable = true;
    gamescopeSession.enable = true;
    remotePlay.openFirewall = true;
    localNetworkGameTransfers.openFirewall = true;
  };
  programs.gamemode.enable = true;

  mySystem.kanata.configFile = ./kanata.kbd;

  system.stateVersion = "25.11";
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

## `nixos/hosts/scripts/watts-step.sh`
```sh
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

  mySystem.kanata.configFile = ./kanata.kbd;

  system.stateVersion = "25.11";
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
      dhcpV4Config.RouteMetric = 300;
      ipv6AcceptRAConfig.RouteMetric = 300;
    };
    "30-wired" = {
      matchConfig.Type = "ether";
      networkConfig = {
        DHCP = "yes";
        IPv6AcceptRA = true;
      };
      dhcpV4Config.RouteMetric = 100;
      ipv6AcceptRAConfig.RouteMetric = 100;
    };
  };

  networking.nameservers = [
    "1.1.1.1"
    "9.9.9.9"
  ];

  services.resolved = {
    enable = true;
    settings.Resolve = {
      DNSOverTLS = "no";
      DNSSEC = "allow-downgrade";
      FallbackDNS = [ "1.1.1.1" "9.9.9.9" ];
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
{ config, pkgs, ... }:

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
    cores = 4;
    max-jobs = 1;
    always-allow-substitutes = true;
    warn-dirty = false;
    trusted-users = [ "root" "@wheel" ];
    substituters = [
      "https://mirror.sjtu.edu.cn/nix-channels/store"
      "https://mirrors.tuna.tsinghua.edu.cn/nix-channels/store"
      "https://mirrors.ustc.edu.cn/nix-channels/store"
      "https://cache.nixos.org"
    ];
    extra-sandbox-paths = [ config.programs.ccache.cacheDir ];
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

      for dir in waybar swaync niri foot kitty yazi btop flameshot lazygit imv gtk-3.0 gtk-4.0; do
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

## `nixos/modules/desktop/scripts/pulsar_wallpaper.go`
```go
package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"runtime"
	"sync"
)

func easeOutCubic(t float64) float64 { return 1 - math.Pow(1-t, 3) }

type PulseRow struct {
	YBase  float64
	Energy float64
	Points [][2]float64
}

func generateRows(w, h float64) []PulseRow {
	rng := rand.New(rand.NewSource(1967))
	rows, cols := 76, 150
	boxW, boxH := 560.0, 680.0
	startX, startY := (w-boxW)/2, (h-boxH)/2+28

	out := make([]PulseRow, rows)
	for r := 0; r < rows; r++ {
		yBase := startY + float64(r)*(boxH/float64(rows))
		p1, p2, p3 := 0.34+rng.Float64()*0.32, 0.42+rng.Float64()*0.16, 0.30+rng.Float64()*0.40
		h1, h2, h3 := 26.0+rng.Float64()*52.0, 18.0+rng.Float64()*42.0, 10.0+rng.Float64()*24.0

		pts := make([][2]float64, cols+1)
		var energySum float64
		for c := 0; c <= cols; c++ {
			u := float64(c) / float64(cols)
			x := startX + u*boxW
			env := math.Exp(-math.Pow((u-0.5)/0.21, 2))
			g1 := h1 * math.Exp(-math.Pow((u-p1)/0.042, 2))
			g2 := h2 * math.Exp(-math.Pow((u-p2)/0.028, 2))
			g3 := h3 * math.Exp(-math.Pow((u-p3)/0.055, 2))
			jitter := (rng.Float64() - 0.5) * 4.2
			amp := env * (g1 + g2 + g3 + jitter)
			if amp > 0 {
				energySum += amp
			}
			pts[c] = [2]float64{x, yBase - amp}
		}
		out[r] = PulseRow{YBase: yBase, Energy: energySum, Points: pts}
	}
	return out
}

func renderFrame(filename string, rows []PulseRow, animProgress float64) {
	w, h := 1920.0, 1080.0
	boxW, boxH := 560.0, 680.0
	startX, startY := (w-boxW)/2, (h-boxH)/2+28
	endX := startX + boxW

	e := easeOutCubic(animProgress)
	activeRows := int(math.Round(float64(len(rows)) * e))

	f, _ := os.Create(filename)
	defer f.Close()

	ns := "http" + "://www." + "w3.org/" + "2000/svg"
	fmt.Fprintf(f, `<svg xmlns="%s" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">
  <defs>
    <linearGradient id="wave" x1="0%%" y1="0%%" x2="100%%" y2="0%%">
      <stop offset="0%%" stop-color="#bb9af7"/>
      <stop offset="50%%" stop-color="#7aa2f7"/>
      <stop offset="100%%" stop-color="#7dcfff"/>
    </linearGradient>
  </defs>
  <rect width="100%%" height="100%%" fill="#000000"/>
  <g font-family="'JetBrainsMono Nerd Font', monospace">
`, ns, w, h, w, h)

	// Угловые скобки и шкала фазы (сразу видимы, без фейда)
	bx0, by0 := startX-24, startY-48
	bx1, by1 := endX+24, startY+boxH+18
	fmt.Fprintf(f, `    <path d="M %.0f %.0f L %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f L %.0f %.0f" fill="none" stroke="#414868" stroke-width="1.4"/>`+"\n",
		bx0, by0+16, bx0, by0, bx0+16, by0,
		bx1-16, by0, bx1, by0, bx1, by0+16,
		bx0, by1-16, bx0, by1, bx0+16, by1,
		bx1-16, by1, bx1, by1, bx1, by1-16)

	for i := 0; i <= 10; i++ {
		tx := startX + (boxW/10.0)*float64(i)
		tickH := 5.0
		if i%5 == 0 {
			tickH = 9.0
		}
		fmt.Fprintf(f, `    <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#565f89" stroke-width="1"/>`+"\n", tx, by1+10, tx, by1+10+tickH)
	}
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" letter-spacing="2">PHASE -0.50 (-668 ms)</text>`+"\n", startX, by1+34)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7aa2f7" font-size="11" text-anchor="middle" letter-spacing="2">MERIDIAN [0.00]</text>`+"\n", w/2, by1+34)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" text-anchor="end" letter-spacing="2">PHASE +0.50 (+668 ms)</text>`+"\n", endX, by1+34)

	// ЛЕВАЯ ПАНЕЛЬ: АСТРОФИЗИЧЕСКИЙ ПАСПОРТ ОБЪЕКТА
	lx, lw, ly := 155.0, 410.0, startY-15
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7dcfff" font-size="11" letter-spacing="3">MULLARD RADIO ASTRONOMY OBS.</text>`+"\n", lx, ly)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#c0caf5" font-size="26" font-weight="bold" letter-spacing="2">PSR B1919+21</text>`+"\n", lx, ly+32)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="13" letter-spacing="1.5">CATALOG: CP 1919 // FIRST PULSAR</text>`+"\n", lx, ly+54)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", lx, ly+70, lx+lw, ly+70)

	leftMetrics := [][2]string{
		{"DISCOVERY DATE", "28 NOV 1967 (CAMBRIDGE)"},
		{"OBSERVERS", "BELL BURNELL &amp; HEWISH"},
		{"CONSTELLATION", "VULPECULA (RA 19h 21m)"},
		{"EQUATORIAL DEC", "+21° 53' 02.25\" (J2000)"},
		{"GALACTIC COORD", "l = 55.78°   b = +3.50°"},
		{"DISTANCE / PARALLAX", "2,283 LY  (0.70 kpc)"},
		{"NEUTRON CORE", "1.40 M☉  |  R ≈ 10.4 km"},
		{"MAGNETIC FIELD", "1.36 × 10¹² GAUSS"},
	}
	curY := ly + 102
	for _, m := range leftMetrics {
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="12" letter-spacing="1.2">%s</text>`+"\n", lx, curY, m[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#a9b1d6" font-size="12" text-anchor="end" letter-spacing="1">%s</text>`+"\n", lx+lw, curY, m[1])
		curY += 30
	}

	profY := curY + 28
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", lx, profY-16, lx+lw, profY-16)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7aa2f7" font-size="11" letter-spacing="2">FOLDED PULSE WAVEFORM (MEAN)</text>`+"\n", lx, profY+6)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="110" fill="#090a0f" stroke="#292e42" stroke-width="1"/>`+"\n", lx, profY+18, lw)

	var profPath string
	for i := 0; i <= 120; i++ {
		k := float64(i) / 120.0
		px := lx + k*lw
		py := (profY + 114) - 78*math.Exp(-math.Pow((k-0.48)/0.055, 2)) - 34*math.Exp(-math.Pow((k-0.57)/0.032, 2))
		if i == 0 {
			profPath = fmt.Sprintf("M %.1f %.1f", px, py)
		} else {
			profPath += fmt.Sprintf(" L %.1f %.1f", px, py)
		}
	}
	fmt.Fprintf(f, `    <path d="%s" fill="none" stroke="#7dcfff" stroke-width="1.6"/>`+"\n", profPath)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="10" letter-spacing="1.5">W50 = 31.4 ms   |   W10 = 42.1 ms</text>`+"\n", lx, profY+146)
	fmt.Fprintf(f, `    <polyline points="%.0f,%.0f %.0f,%.0f %.0f,%.0f" fill="none" stroke="#414868" stroke-width="1" stroke-dasharray="3,3"/>`+"\n", lx+lw+12, ly+32, bx0-28, ly+32, bx0, ly+60)
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="2.5" fill="#7dcfff"/>`+"\n", bx0, ly+60)

	rx, rw, ry := endX+115.0, 410.0, startY-15
	statusText := fmt.Sprintf("ACQUIRING STACK: %02d / %02d", activeRows, len(rows))
	statusCol := "#e0af68"
	if activeRows >= len(rows) {
		statusText = "STATUS: PHASE LOCKED // 76 CYCLES"
		statusCol = "#9ece6a"
	}

	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="11" letter-spacing="3">HAROLD CRAFT PLOT // ARECIBO</text>`+"\n", rx, ry)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#c0caf5" font-size="26" font-weight="bold" letter-spacing="2">P₀ = 1.337301 s</text>`+"\n", rx, ry+32)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="%s" font-size="13" letter-spacing="1.5">%s</text>`+"\n", rx, ry+54, statusCol, statusText)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", rx, ry+70, rx+rw, ry+70)

	rightMetrics := [][2]string{
		{"ROTATION FREQ (ν)", "0.74777417 Hz"},
		{"SPIN-DOWN (Ṗ)", "1.34809 × 10⁻¹⁵ s/s"},
		{"SPIN-DOWN LOSS (Ė)", "2.26 × 10³¹ erg/s"},
		{"DISPERSION (DM)", "12.4370 pc cm⁻³"},
		{"RECEIVER FREQ", "408.0 MHz (BAND 4)"},
		{"FLUX DENSITY S408", "57.0 mJy (MEAN)"},
		{"STEP CADENCE", "1.33730119 s / LINE"},
		{"WINDOW DURATION", "101.63 SECONDS"},
	}
	curY = ry + 102
	for _, m := range rightMetrics {
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="12" letter-spacing="1.2">%s</text>`+"\n", rx, curY, m[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#a9b1d6" font-size="12" text-anchor="end" letter-spacing="1">%s</text>`+"\n", rx+rw, curY, m[1])
		curY += 30
	}

	specY := curY + 28
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", rx, specY-16, rx+rw, specY-16)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="11" letter-spacing="2">SINGLE-PULSE INTENSITY (1..76)</text>`+"\n", rx, specY+6)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="110" fill="#090a0f" stroke="#292e42" stroke-width="1"/>`+"\n", rx, specY+18, rw)

	// Гистограмма реальной энергии по всем 76 строкам (зажигается по мере прорисовки волн)
	barW := (rw - 20) / float64(len(rows))
	for b := 0; b < len(rows); b++ {
		normE := math.Min(1.0, rows[b].Energy/1450.0)
		bh := 10.0 + normE*82.0
		bx := rx + 10 + float64(b)*barW
		by := (specY + 120) - bh
		col := "#292e42"
		op := 0.35
		if b < activeRows {
			op = 0.9
			if normE > 0.72 {
				col = "#7dcfff"
			} else if normE > 0.45 {
				col = "#7aa2f7"
			} else {
				col = "#bb9af7"
			}
		}
		fmt.Fprintf(f, `    <rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s" fill-opacity="%.2f"/>`+"\n",
			bx, by, math.Max(1.8, barW*0.72), bh, col, op)
	}
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="10" letter-spacing="1.5">NULLING FRACTION: 4.2%%  |  MODULATION: 1.84</text>`+"\n", rx, specY+146)
	fmt.Fprintf(f, `    <polyline points="%.0f,%.0f %.0f,%.0f %.0f,%.0f" fill="none" stroke="#414868" stroke-width="1" stroke-dasharray="3,3"/>`+"\n", rx-12, ry+32, bx1+28, ry+32, bx1, ry+60)
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="2.5" fill="#bb9af7"/>`+"\n", bx1, ry+60)
	fmt.Fprintln(f, `  </g>`)

	// Анимированная прорисовка только центральных волн пульсара
	for r := 0; r < activeRows; r++ {
		row := rows[r]
		var d string
		for c, pt := range row.Points {
			if c == 0 {
				d = fmt.Sprintf("M %.1f %.1f", pt[0], pt[1])
			} else {
				d += fmt.Sprintf(" L %.1f %.1f", pt[0], pt[1])
			}
		}
		fillPath := fmt.Sprintf("%s L %.1f %.1f L %.1f %.1f Z", d, endX, row.YBase+45, startX, row.YBase+45)
		op := 0.42 + 0.58*(float64(r)/float64(len(rows)))
		fmt.Fprintf(f, `  <path d="%s" fill="#000000" stroke="none"/>`+"\n", fillPath)
		fmt.Fprintf(f, `  <path d="%s" fill="none" stroke="url(#wave)" stroke-width="1.55" stroke-opacity="%.2f"/>`+"\n", d, op)
	}
	fmt.Fprintln(f, `</svg>`)
}

func main() {
	rows := generateRows(1920.0, 1080.0)
	if len(os.Args) > 1 && os.Args[1] == "anim" {
		os.RemoveAll("/tmp/pulsar_hud_frames")
		os.MkdirAll("/tmp/pulsar_hud_frames", 0755)
		animFrames := 70 // 2.33 сек прорисовка волн
		var wg sync.WaitGroup
		sem := make(chan struct{}, runtime.NumCPU())
		for i := 0; i < animFrames; i++ {
			wg.Add(1)
			sem <- struct{}{}
			go func(idx int) {
				defer wg.Done()
				defer func() { <-sem }()
				p := float64(idx) / float64(animFrames-1)
				renderFrame(fmt.Sprintf("/tmp/pulsar_hud_frames/f_%03d.svg", idx), rows, p)
			}(i)
		}
		wg.Wait()
		return
	}
	renderFrame("/tmp/pulsar_hud_final.svg", rows, 1.0)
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
	if f := strings.Fields(readStr("/proc/acpi/ibm/thermal")); len(f) >= 2 {
		temp = f[1] + "°C"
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

	tip := fmt.Sprintf("<b>Local AI (llama-server):</b> %s\n<b>Systemd:</b> %s\n<i>LMB: toggle AI • RMB: inspect units</i>", aiState, unitLine)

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
    WLR_DRM_NO_ATOMIC = "1";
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
      profiles.user.databases = [{
        settings."org/gnome/desktop/interface" = {
          color-scheme = "prefer-dark";
          gtk-theme = "Tokyonight-Dark";
          icon-theme = "Papirus-Dark";
          cursor-theme = "Bibata-Modern-Classic";
        };
      }];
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
    wantedBy = [ "graphical-session.target" "default.target" ];
    serviceConfig.ExecStart = "${pkgs.udiskie}/bin/udiskie";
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
  };

  config = lib.mkIf cfg.enable {
    environment.systemPackages = with pkgs; [
      llama-cpp
      jq
      aichat
    ];

    systemd.user.services.llama-server = {
      description = "Local llama.cpp server";
      serviceConfig = {
        Environment = [ "LLAMA_MODEL=${cfg.modelPath}" ];
        EnvironmentFile = [ "-${envFile}" ];
        ExecStart = "${pkgs.llama-cpp}/bin/llama-server -m \${LLAMA_MODEL} --host 127.0.0.1 --port ${toString cfg.port} -c ${toString cfg.contextSize} -t ${toString cfg.threads} -np 1 -fa on -ctk q8_0 -ctv q8_0";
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
      CPUSchedulingPolicy = "idle";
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
      nethogs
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
        "(?s).*\\n.*"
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
          BUFFER="git push origin refactor && git checkout main && git merge refactor && git push origin main && git checkout refactor"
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
        selected=$("''${atuin_cmd[@]}" search --reverse --format $'{time}\t{command}' |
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

            # Disable default zsh menu sort when using git checkout
            zstyle ':completion:*:git-checkout:*' sort false

            # Live previews when tab-completing cd, nvim, cat, etc.
            zstyle ':fzf-tab:complete:cd:*' fzf-preview 'eza -1 --color=always $realpath'
            zstyle ':fzf-tab:complete:(nvim|vim|cat|bat):*' fzf-preview 'bat -n --color=always --line-range :200 $realpath 2>/dev/null || eza -1 --color=always $realpath'

          
            export NH_FLAKE="$HOME/.dotfiles/nixos"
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
    };
    systemd.services.libvirtd.wantedBy = lib.mkForce [ ];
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
      quickemu
      distrobox
    ];
  };
}

```

## `README.md`
```md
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
│   └── pre-commit
│   └── sync-docs.py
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

  git ls-files | grep -Ev '(^|/)flake\.lock$|^docs/(system|config)-dump\.md$|^config/' | sort | dump_files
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

  git ls-files config/ | sort | dump_files
} > "$CFG_OUT"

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

```


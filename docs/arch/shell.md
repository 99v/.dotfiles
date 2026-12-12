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

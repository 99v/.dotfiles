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

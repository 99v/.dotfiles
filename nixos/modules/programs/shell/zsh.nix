{ pkgs, ... }:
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
      nrs = "nh os switch -H thinkpad";
      nrb = "nh os build -H thinkpad";
      ssh = "TERM=xterm-256color ssh";
    };

    interactiveShellInit = ''
      zmodload zsh/datetime
      unset STARSHIP_ERR_CODE STARSHIP_TIME STARSHIP_FAST_ERR
    _timer_preexec() { _CMD_START=$EPOCHSECONDS; }
      _timer_precmd() {
        local rc=$?
        unset STARSHIP_ERR_CODE STARSHIP_TIME STARSHIP_FAST_ERR
        if [ -n "$_CMD_START" ]; then
          local diff=$(( EPOCHSECONDS - _CMD_START ))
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

          if [ "$diff" -ge 2 ]; then
            [ "$rc" -ne 0 ] && export STARSHIP_ERR_CODE="✘ [$err_label]"
            export STARSHIP_TIME="''${diff}s"
          elif [ "$rc" -ne 0 ]; then
            export STARSHIP_FAST_ERR="✘ [$err_label]"
          fi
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

                                  selected=$(atuin search --reverse --format $'{time}\t{command}' |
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
            # Локальный AI помощник (llama-server :8080)
      _ai_query() {
        local sys_prompt="$1"
        local user_content="$2"
        local temp="${"3:-0.2"}"
        [ -w /proc/acpi/ibm/led ] && echo "0 blink" > /proc/acpi/ibm/led
        trap 'pkill -USR1 -f thinkpad-led-daemon 2>/dev/null' RETURN INT TERM
        jq -n --arg sys "$sys_prompt" --arg usr "$user_content" '{messages: [{role: "system", content: $sys}, {role: "user", content: $usr}], temperature: 0.2}' |
        curl -s http://127.0.0.1:8080/v1/chat/completions -H "Content-Type: application/json" -d @- |
        jq -r '.choices[0].message.content // .error.message // "Error: llama-server unavailable"'
      }

      ais() {
        local pipe_data=""
        [ ! -t 0 ] && pipe_data=$(cat)
        local prompt="$*"
        [ -z "$pipe_data" ] && [ -z "$prompt" ] && return 1
        local full="$prompt"
        [ -n "$pipe_data" ] && full="$(printf "%s

%s" "$prompt" "$pipe_data")"
        _ai_query "Be concise and direct. Summarize the provided text, logs, or command output using clear technical English." "$full" 0.2
      }

      ai() {
        local pipe_data=""
        [ ! -t 0 ] && pipe_data=$(cat)
        local prompt="$*"
        [ -z "$pipe_data" ] && [ -z "$prompt" ] && return 1
        local full="$prompt"
        [ -n "$pipe_data" ] && full="$(printf "%s

%s" "$prompt" "$pipe_data")"
        _ai_query "You are an experienced Linux, NixOS, and network engineer. Provide clear, structured, and accurate technical answers in English." "$full" 0.4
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
        [ -w /proc/acpi/ibm/led ] && echo "0 blink" > /proc/acpi/ibm/led
        local url="http://localhost:8080/v1/chat/completions"
        local cmd=$(jq -n --arg content "$prompt" '{messages: [{role: "system", content: "Return ONLY a single valid Linux Zsh command. No markdown code blocks, no backticks, no explanations."}, {role: "user", content: $content}], temperature: 0.1}' |
          curl -s "$url" -H "Content-Type: application/json" -d @- |
          jq -r '.choices[0].message.content // empty | gsub("`"; "")' |
          sed -E 's/^[[:space:]]+//; s/[[:space:]]+$//' |
          head -n 1)
        pkill -USR1 -f thinkpad-led-daemon 2>/dev/null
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
  
    # --- Лидер-префикс Ctrl+Space (как в tmux) ---
    _zleader() {
      local key
      zle -R "Ctrl+Space > [z] fg  [j] jobs  [k] kill | [s] status  [d] diff  [l] log | [n] nrs  [c] ~/.dotfiles  [?] help"
      read -k 1 key || return
      zle -R ""
      case "$key" in
        z|$'\C-z'|' '|$'\0')
          if [[ -n $(jobs) ]]; then
            BUFFER="fg"
            zle accept-line
          else
            zle -M "Нет фоновых задач"
          fi
          ;;
        j)
          local job_line
          job_line=$(jobs -l | fzf --height=30% --reverse --prompt="Jobs (Enter = fg) > ")
          if [[ -n "$job_line" ]]; then
            local job_id=$(echo "$job_line" | sed -E 's/^\[([0-9]+)\].*/%\1/')
            BUFFER="fg $job_id"
            zle accept-line
          fi
          zle reset-prompt
          ;;
        k)
          local job_line
          job_line=$(jobs -l | fzf --height=30% --reverse --prompt="Kill job > ")
          if [[ -n "$job_line" ]]; then
            local job_id=$(echo "$job_line" | sed -E 's/^\[([0-9]+)\].*/%\1/')
            BUFFER="kill $job_id"
            zle accept-line
          fi
          zle reset-prompt
          ;;
        s) BUFFER="git status -sb"; zle accept-line ;;
        d) BUFFER="git diff"; zle accept-line ;;
        l) BUFFER="git log --oneline --graph -n 10"; zle accept-line ;;
        n) BUFFER="nrs"; zle accept-line ;;
        c) BUFFER="cd ~/.dotfiles"; zle accept-line ;;
        '?') zle -M "Ctrl+Space: [z] fg  [j] jobs  [k] kill | [s] status  [d] diff  [l] log | [n] nrs  [c] ~/.dotfiles" ;;
        *) zle -M "Отменено" ;;
      esac
    }
    zle -N _zleader
    bindkey -M emacs '^@' _zleader
    bindkey -M viins '^@' _zleader

    command -v nix-your-shell >/dev/null && nix-your-shell zsh | source /dev/stdin
  '';
  };

}

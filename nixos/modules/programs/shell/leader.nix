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

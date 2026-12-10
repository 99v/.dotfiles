{ config, pkgs, ... }:
{
  imports = [ ./zsh.nix ];
  programs.bash = {
    enable = true;
    vteIntegration = false;

    interactiveShellInit = ''
              export ATUIN_NOBIND="true"
              export STARSHIP_ASYNC="1"

              alias ssh="TERM=xterm-256color ssh"

      #      if grep -qv fish /proc/$PPID/comm && [[ $SHLVL == 1 ]]; then
      #        SHELL=${pkgs.fish}/bin/fish
      #        exec ${pkgs.fish}/bin/fish
      #      fi

            if grep -qv zsh /proc/$PPID/comm && [[ $SHLVL == 1 ]]; then
              SHELL=${pkgs.zsh}/bin/zsh
              exec ${pkgs.zsh}/bin/zsh
            fi

    '';
  };

  programs.bash.completion.enable = true;
  #  programs.bash.promptInit = ''
  #    PS1='\n \[\e[1;34m\]\w/\[\e[0m\]\n\[\e[$(if [ $UID -eq 0 ]; then echo "1;31"; else echo "1;32"; fi)m\] \$ \[\e[0m\]'
  #  '';

  programs.bash.loginShellInit = ''
    if [[ -z "$DISPLAY" && -z "$WAYLAND_DISPLAY" && "$(tty)" == "/dev/tty1" ]]; then
      exec dbus-run-session sway
    fi
  '';

  programs.fish.enable = true;
  programs.starship = {
    enable = true;
    interactiveOnly = true;
    settings = {
      format = " $username$hostname$directory$git_branch$git_status$nix_shell$cmd_duration$line_break$character";
      add_newline = true;
      scan_timeout = 10;

      directory = {
        style = "bold cyan";
        truncate_to_repo = true;
      };

      git_branch = {
        format = "on [$branch]($style) ";
        style = "bold magenta";
      };

      git_status = {
        disabled = false;
        style = "bold red";
        format = "([$all_status$ahead_behind]($style) )";
        conflicted = "!";
        ahead = "⇡";
        behind = "⇣";
        diverged = "⇕";
        modified = "*";
        staged = "+";
        renamed = "»";
        deleted = "✘";
        untracked = "?";
        stashed = "";
      };

      nix_shell = {
        symbol = "❄️ ";
        format = "[$symbol]($style)";
        style = "bold blue";
      };

      cmd_duration = {
        min_time = 2000;
        format = "took [$duration]($style) ";
        style = "bold yellow";
      };

      username = {
        style_user = "white bold";
        style_root = "red bold";
        format = "[$user ]($style)";
        disabled = false;
        show_always = false;
      };

      hostname = {
        ssh_only = true;
        format = "@[$hostname]($style) ";
        style = "green bold";
        disabled = false;
      };

      character = {
        success_symbol = "[ ⬤](bold green)";
        error_symbol = "[ ⬤](bold red)";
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

}

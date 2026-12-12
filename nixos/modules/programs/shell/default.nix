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
      exec dbus-run-session sway
    fi
  '';

  programs.starship = {
    enable = true;
    interactiveOnly = true;
    settings = {
      format = " \${env_var.STARSHIP_ERR_CODE}\${env_var.STARSHIP_WARN_CODE}\${env_var.STARSHIP_INT_CODE}\${env_var.STARSHIP_TIME}\${env_var.STARSHIP_FAST_ERR}\${env_var.STARSHIP_FAST_WARN}\${env_var.STARSHIP_FAST_INT}$line_break $username$hostname$directory$git_branch$git_status$nix_shell$direnv$container$python$golang$rust$terraform$kubernetes$jobs$line_break\${env_var.SHLVL_PREFIX}$character";
      add_newline = false;
      scan_timeout = 10;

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
      stashed = "$";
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

    cmd_duration = {
        min_time = 2000;
        format = "∑[$duration]($style)\n";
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
        format = "[$env_value](bold yellow)";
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
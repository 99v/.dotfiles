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

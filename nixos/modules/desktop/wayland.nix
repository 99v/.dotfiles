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

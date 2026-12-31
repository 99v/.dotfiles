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

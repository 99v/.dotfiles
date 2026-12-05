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
    nerd-fonts.jetbrains-mono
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

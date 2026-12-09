{ pkgs, ... }:

{
  environment.systemPackages = with pkgs; [
    zed-editor
    nixd
    rustc
    cargo
    go
    gcc
    gnumake
    pkg-config
    linuxHeaders
    lazygit
    python312Packages.pillow
  ];
}

{ pkgs, ... }:

{
  environment.systemPackages = with pkgs; [
    zed-editor
    nixd
    nixfmt
    shfmt
    yamlfmt
    rustc
    cargo
    go
    gcc
    gnumake
    pkg-config
    linuxHeaders
    lazygit
    (python312.withPackages (ps: [ ps.pillow ]))
  ];
}

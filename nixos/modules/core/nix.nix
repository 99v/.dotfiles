{ config, pkgs, ... }:

{
  nixpkgs.config.allowUnfree = true;
  nix.package = pkgs.lixPackageSets.stable.lix;

  nixpkgs.overlays = [
    (final: prev: {
      inherit (prev.lixPackageSets.stable)
        nixpkgs-review
        nix-eval-jobs
        nix-fast-build
        colmena
        ;
    })
  ];

  documentation.doc.enable = false;

  nix.settings = {
    experimental-features = [
      "nix-command"
      "flakes"
    ];
    auto-optimise-store = true;
    cores = 4;
    max-jobs = 1;
    always-allow-substitutes = true;
    warn-dirty = false;
    trusted-users = [ "root" "@wheel" ];
    substituters = [
      "https://mirror.sjtu.edu.cn/nix-channels/store"
      "https://mirrors.tuna.tsinghua.edu.cn/nix-channels/store"
      "https://mirrors.ustc.edu.cn/nix-channels/store"
      "https://cache.nixos.org"
    ];
    extra-sandbox-paths = [ config.programs.ccache.cacheDir ];
  };

  programs.ccache.enable = false;
  programs.nix-ld.enable = true;

  programs.ssh.extraConfig = ''
    Host github.com
      Hostname ssh.github.com
      Port 443
      User git
      AddressFamily inet
      ServerAliveInterval 15
      ServerAliveCountMax 3
  '';
}

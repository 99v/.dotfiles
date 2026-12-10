{ ... }:

{
  imports = [
    ./core/nix.nix
    ./core/locale.nix
    ./core/networking.nix
    ./core/users.nix
    ./desktop/wayland.nix
    ./desktop/audio.nix
    ./desktop/fonts.nix
    ./programs/shell
    ./programs/nixvim
    ./programs/ai.nix
    ./programs/kanata
    ./programs/virtualization.nix
    ./programs/net-lab.nix
    ./packages/cli.nix
    ./packages/gui.nix
    ./packages/dev.nix
  ];
}

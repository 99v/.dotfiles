{ ... }:

{
  imports = [
    ./hardware.nix
    ./boot.nix
    ./thinkpad.nix
    ../../modules
  ];

  mySystem = {
    kanata = {
      enable = true;
      device = "/dev/input/by-path/platform-i8042-serio-0-event-kbd";
    };
    virtualization.enable = true;
    netLab.enable = true;
  };

  system.stateVersion = "25.11";
}


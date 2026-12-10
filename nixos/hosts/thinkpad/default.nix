{ ... }:

{
  imports = [
    ./hardware.nix
    ./boot.nix
    ./thinkpad.nix
    ../../modules
  ];

  mySystem = {
    virtualization.enable = true;
    netLab.enable = true;
  };

  system.stateVersion = "25.11";
  mySystem.ai.enable = true;
}

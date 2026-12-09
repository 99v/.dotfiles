{ config, lib, ... }:

{
  options.mySystem.kanata.device = lib.mkOption {
    type = lib.types.str;
    default = "/dev/input/by-path/platform-i8042-serio-0-event-kbd";
    description = "Path to the keyboard input device";
  };

  config = {
    services.kanata = {
      enable = true;
      keyboards.keys = {
        devices = [ config.mySystem.kanata.device ];
        configFile = ./kanata.kbd;
        extraArgs = [ "-q" ];
      };
    };

    systemd.services."kanata-keys".serviceConfig = {
      Type = lib.mkForce "simple";
      CPUSchedulingPolicy = "idle";
    };
  };
}

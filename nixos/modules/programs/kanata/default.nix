{ config, lib, inputs, ... }:

{
  options.mySystem.kanata = {
    device = lib.mkOption {
      type = lib.types.str;
      default = "/dev/input/by-path/platform-i8042-serio-0-event-kbd";
      description = "Path to the keyboard input device";
    };
    configFile = lib.mkOption {
      type = lib.types.path;
      default = "${inputs.kanata-homerow}/layouts/kanata.kbd";
      description = "Path to the host-specific kanata.kbd configuration";
    };
  };

  config = {
    services.kanata = {
      enable = true;
      keyboards.keys = {
        devices = [ config.mySystem.kanata.device ];
        configFile = config.mySystem.kanata.configFile;
        extraArgs = [ "-q" ];
      };
    };

    systemd.services."kanata-keys".serviceConfig = {
      Type = lib.mkForce "simple";
      CPUSchedulingPolicy = "idle";
    };
  };
}

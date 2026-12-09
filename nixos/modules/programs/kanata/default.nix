{ config, lib, ... }:

let
  cfg = config.mySystem.kanata;
in
{
  options.mySystem.kanata = {
    enable = lib.mkEnableOption "Kanata keyboard remapper";
    device = lib.mkOption {
      type = lib.types.str;
      default = "/dev/input/by-path/platform-i8042-serio-0-event-kbd";
      description = "Path to the keyboard input device";
    };
  };

  config = lib.mkIf cfg.enable {
    services.kanata = {
      enable = true;
      keyboards.myKeys = {
        devices = [ cfg.device ];
        configFile = ./kanata.kbd;
        extraArgs = [ "-q" ];
      };
    };

    systemd.services."kanata-myKeys".serviceConfig = {
      Type = lib.mkForce "simple";
      CPUSchedulingPolicy = "idle";
    };
  };
}

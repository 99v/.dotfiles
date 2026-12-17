{ config, pkgs, lib, ... }:

{
  services.pulseaudio.enable = false;
  security.rtkit.enable = true;

  services.pipewire = {
    enable = true;
    alsa = {
      enable = true;
      support32Bit = true;
    };
    pulse.enable = true;
        extraConfig.pipewire."92-low-latency" = {
      "context.properties" = {
        "default.clock.rate" = 48000;
        "default.clock.allowed-rates" = [
          44100
          48000
          88200
          96000
        ];
      };
    };
  };

  services.mpd = {
    enable = true;
    user = config.mySystem.user;
    settings = {
      music_directory = "${config.users.users.${config.mySystem.user}.home}/Audio";
      audio_output = [
        {
          type = "alsa";
          name = "Snowsky Nano Direct";
          device = "hw:CARD=NANO,DEV=0";
          mixer_type = "hardware";
          "auto_resample" = "no";
          "auto_format" = "no";
          "dop" = "yes";
        }
        {
          type = "fifo";
          name = "Visualizer Feed";
          path = "/tmp/mpd.fifo";
          format = "44100:16:2";
        }
      ];
    };
  };

  systemd.services.mpd.wantedBy = lib.mkForce [ ];
  systemd.sockets.mpd.wantedBy = [ "sockets.target" ];

  environment.systemPackages = with pkgs; [
    mpd
    ncmpcpp
    mpc
    pulsemixer
    wireplumber
    pulseaudio
    pipewire.jack
    easyeffects
    blanket
  ];
}

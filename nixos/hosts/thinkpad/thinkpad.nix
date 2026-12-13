{
  pkgs,
  ...
}:

{
  hardware.graphics = {
    enable = true;
    enable32Bit = true;
    extraPackages = with pkgs; [
      intel-media-driver
      intel-vaapi-driver
      intel-compute-runtime
      libvdpau-va-gl
      libva-utils
      vulkan-loader
      vulkan-validation-layers
    ];
  };

  hardware.cpu.x86.msr.enable = true;

  hardware.bluetooth.enable = true;
  hardware.bluetooth.settings.General.Experimental = true;
  services.blueman.enable = true;

  services.power-profiles-daemon.enable = false;


  systemd.services.disable-power-led = {
    description = "Disable ThinkPad power button LED";
    wantedBy = [ "multi-user.target" ];
    after = [ "systemd-modules-load.service" ];
    serviceConfig = {
      Type = "oneshot";
      ExecStart = "${pkgs.bash}/bin/bash -c 'echo \"0 off\" > /proc/acpi/ibm/led || true'";
    };
  };
  services.tlp = {
    enable = true;
    settings = {
      USB_AUTOSUSPEND = 1;
      CPU_BOOST_ON_AC = 1;
      CPU_BOOST_ON_BAT = 0;
      CPU_MIN_PERF_ON_AC = 0;
      CPU_MIN_PERF_ON_BAT = 0;
      CPU_MAX_PERF_ON_AC = 100;
      CPU_MAX_PERF_ON_BAT = 80;
      START_CHARGE_THRESH_BAT0 = 72;
      STOP_CHARGE_THRESH_BAT0 = 82;
      PCIE_ASPM_ON_AC = "performance";
      PCIE_ASPM_ON_BAT = "powersupersave";
      CPU_SCALING_GOVERNOR_ON_AC = "powersave";
      CPU_SCALING_GOVERNOR_ON_BAT = "powersave";
      CPU_ENERGY_PERF_POLICY_ON_AC = "balance_performance";
      CPU_ENERGY_PERF_POLICY_ON_BAT = "balance_power";
      SOUND_POWER_SAVE_ON_AC = 0;
      SOUND_POWER_SAVE_ON_BAT = 1;
      SOUND_POWER_SAVE_CONTROLLER = "Y";
      SATA_LINK_PWR_ON_AC = "med_power_with_dipm";
      SATA_LINK_PWR_ON_BAT = "min_power";
    };
  };

  services.undervolt = {
    enable = true;
    temp = 85;
    coreOffset = -70;
    gpuOffset = -35;
    uncoreOffset = -70;
    p1 = {
      limit = 20;
      window = 28;
    };
    p2 = {
      limit = 30;
      window = 2.0;
    };
  };

  services.thinkfan = {
    enable = true;
    sensors = [
      {
        type = "tpacpi";
        query = "/proc/acpi/ibm/thermal";
      }
    ];
    levels = [
      [
        0
        0
        58
      ]
      [
        1
        50
        66
      ]
      [
        3
        58
        74
      ]
      [
        5
        66
        82
      ]
      [
        7
        74
        32767
      ]
    ];
  };

  services.thermald.enable = false;
  services.fwupd.enable = true;

  services.libinput = {
    enable = true;
    mouse = {
      accelProfile = "flat";
      accelSpeed = "1";
    };
    touchpad.additionalOptions = ''
      Option "Ignore" "on"
    '';
  };

  services.udev.extraRules = ''
    SUBSYSTEM=="leds", KERNEL=="platform::*mute", RUN+="${pkgs.coreutils}/bin/chgrp users /sys/class/leds/%k/brightness", RUN+="${pkgs.coreutils}/bin/chmod 0664 /sys/class/leds/%k/brightness"
    ACTION=="add|change", KERNEL=="serio*", ATTR{sensitivity}="250"
    ACTION=="add|change", KERNEL=="serio*", ATTR{speed}="250"
  '';

  systemd.tmpfiles.rules = [
    "z /proc/acpi/ibm/led 0664 root users -"
    "z /sys/class/leds/platform::micmute/brightness 0664 root users -"
    "z /sys/class/leds/platform::mute/brightness 0664 root users -"
  ];

  systemd.services.thinkpad-led-resume = {
    description = "Restore ThinkPad LED permissions and resync layout after sleep";
    after = [ "sleep.target" ];
    wantedBy = [ "sleep.target" ];
    serviceConfig = {
      Type = "oneshot";
      ExecStart = "${pkgs.bash}/bin/bash -c 'chgrp users /proc/acpi/ibm/led; chmod 0664 /proc/acpi/ibm/led /sys/class/leds/platform::micmute/brightness /sys/class/leds/platform::mute/brightness 2>/dev/null || true; ${pkgs.procps}/bin/pkill -USR1 -f thinkpad-led-daemon.py || true'";
    };
  };

  systemd.user.services.thinkpad-led-daemon = {
    description = "Sync ThinkPad power LED with Russian layout and periodic low battery pulse";
    wantedBy = [ "default.target" ];
    serviceConfig = {
      Restart = "always";
      RestartSec = 2;
      ExecStart = "${pkgs.python3.withPackages (ps: [ ps.i3ipc ])}/bin/python3 ${./scripts/thinkpad-led-daemon.py}";
    };
  };

  environment.systemPackages = [
    (let
      step = pkgs.writeShellScript "watts-step" (builtins.readFile ./scripts/watts-step.sh);
    in pkgs.writeShellScriptBin "watts" ''
      rm -f "/tmp/psys_last_$USER"
      exec ${pkgs.viddy}/bin/viddy -n 1 ${step}
    '')
  ];


  systemd.sleep.settings.Sleep = {
    HibernateDelaySec = "30m";
  };

  services.logind.settings.Login = {
    HandleLidSwitch = "ignore";
    HandleLidSwitchDocked = "ignore";
  };

}

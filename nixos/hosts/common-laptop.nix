{ pkgs, lib, ... }:

{
  boot = {
    loader = {
      systemd-boot.enable = true;
      systemd-boot.consoleMode = "max";
      efi.canTouchEfiVariables = true;
      timeout = 0;
    };
    initrd = {
      checkJournalingFS = false;
      compressor = "zstd";
    };
    kernelModules = [
      "thinkpad_acpi"
      "snd-seq"
      "snd-seq-midi"
    ];
    supportedFilesystems = [ "ntfs" "exfat" ];
    kernelPackages = pkgs.linuxPackages_latest;
    kernel.sysctl = {
      "vm.swappiness" = 150;
      "vm.page-cluster" = 0;
      "vm.vfs_cache_pressure" = 50;
    };
  };

  zramSwap = {
    enable = true;
    algorithm = "zstd";
    memoryPercent = 50;
    priority = 100;
  };

  services.fstrim.enable = true;
  systemd.oomd.enable = false;
  services.earlyoom = {
    enable = true;
    enableNotifications = true;
    freeMemThreshold = 3;
    freeSwapThreshold = 20;
    extraArgs = [
      "-r" "1"
      "--prefer" "^(.*/)?(nix-daemon|cc1plus|clang|rustc|cargo|java|node)$"
      "--avoid" "^(.*/)?(sway|dbus|systemd|Xwayland|pipewire|wireplumber|foot|alacritty|kitty)$"
    ];
  };
  services.systembus-notify.enable = true;
  services.hardware.bolt.enable = true;
  boot.kernelModules = [ "thunderbolt-net" ];
  networking.firewall.trustedInterfaces = [ "thunderbolt0" ];

  hardware.bluetooth.enable = true;
  services.blueman.enable = true;
  services.power-profiles-daemon.enable = false;
  services.thermald.enable = false;
  services.fwupd.enable = true;
  systemd.timers.fwupd-refresh.enable = false;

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
      USB_AUTOSUSPEND = lib.mkDefault 1;
      START_CHARGE_THRESH_BAT0 = lib.mkDefault 72;
      STOP_CHARGE_THRESH_BAT0 = lib.mkDefault 82;
      PCIE_ASPM_ON_AC = lib.mkDefault "performance";
      PCIE_ASPM_ON_BAT = lib.mkDefault "powersupersave";
      SOUND_POWER_SAVE_ON_AC = lib.mkDefault 0;
      SOUND_POWER_SAVE_ON_BAT = lib.mkDefault 1;
      SOUND_POWER_SAVE_CONTROLLER = lib.mkDefault "Y";
      SATA_LINK_PWR_ON_AC = lib.mkDefault "med_power_with_dipm";
      SATA_LINK_PWR_ON_BAT = lib.mkDefault "min_power";

      CPU_BOOST_ON_AC = lib.mkDefault 1;
      CPU_BOOST_ON_BAT = lib.mkDefault 0;
      CPU_SCALING_GOVERNOR_ON_AC = lib.mkDefault "powersave";
      CPU_SCALING_GOVERNOR_ON_BAT = lib.mkDefault "powersave";
      CPU_ENERGY_PERF_POLICY_ON_AC = lib.mkDefault "balance_performance";
      CPU_ENERGY_PERF_POLICY_ON_BAT = lib.mkDefault "power";
    };
  };

  services.thinkfan = {
    enable = true;
    sensors = [{
      type = "tpacpi";
      query = "/proc/acpi/ibm/thermal";
    }];
  };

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
    after = [ "post-resume.target" "systemd-suspend.service" "systemd-hibernate.service" "systemd-suspend-then-hibernate.service" ];
    wantedBy = [ "post-resume.target" "systemd-suspend.service" "systemd-hibernate.service" "systemd-suspend-then-hibernate.service" ];
    serviceConfig = {
      Type = "oneshot";
      ExecStart = pkgs.writeShellScript "thinkpad-led-resume" ''
        for _ in 1 2 3 4 5; do
          chgrp users /proc/acpi/ibm/led /sys/class/leds/platform::micmute/brightness /sys/class/leds/platform::mute/brightness 2>/dev/null || true
          chmod 0664 /proc/acpi/ibm/led /sys/class/leds/platform::micmute/brightness /sys/class/leds/platform::mute/brightness 2>/dev/null || true
          ${pkgs.procps}/bin/pkill -USR1 -f thinkpad-daemon || true
          sleep 0.5
        done
      '';
    };
  };

  systemd.user.services.thinkpad-daemon = {
    description = "Sync ThinkPad power LED with Russian layout and periodic low battery pulse";
    wantedBy = [ "default.target" ];
    serviceConfig = {
      Restart = "always";
      RestartSec = 2;
      ExecStart = "${pkgs.runCommand "thinkpad-daemon" { nativeBuildInputs = [ pkgs.go ]; } ''
        mkdir -p $out/bin
        CGO_ENABLED=0 GOCACHE=/tmp go build -o $out/bin/thinkpad-daemon ${./scripts/thinkpad-daemon.go}
      ''}/bin/thinkpad-daemon";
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

  systemd.sleep.settings.Sleep.HibernateDelaySec = "30m";

  swapDevices = [
    {
      device = "/var/lib/swapfile";
      size = 16 * 1024;
    }
  ];

  mySystem = {
    virtualization.enable = true;
    netLab.enable = true;
    ai.enable = true;
  };

  services.logind.settings.Login = {
    HandleLidSwitch = "ignore";
    HandleLidSwitchDocked = "ignore";
  };
}

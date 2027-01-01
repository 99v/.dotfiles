{
  config,
  pkgs,
  lib,
  ...
}:

{
  imports = [
    ./hardware.nix
    ../common-laptop.nix
    ../../modules
  ];

  networking.hostName = "fat";

  boot.kernelParams = [
    "video=HDMI-A-1:1920x1080@60e"
    "amd_pstate=active"
    "amdgpu.sg_display=0"
    "thinkpad_acpi.fan_control=1"
    "transparent_hugepage=madvise"
    "mem_sleep_default=s2idle"
  ];

  boot.kernel.sysctl."vm.max_map_count" = 2147483642;

  nix.settings = {
    cores = 0;
    max-jobs = "auto";
  };

  services.scx-loader.enable = true;
  environment.etc."scx_loader.toml".text = lib.mkForce ''default_sched = "scx_lavd"'';

  hardware.graphics = {
    enable = true;
    enable32Bit = true;
    extraPackages = with pkgs; [
      rocmPackages.clr.icd
      libvdpau-va-gl
      libva-utils
      vulkan-loader
      vulkan-validation-layers
    ];
  };

  services.upower.enable = true;

  services.tlp.settings = {
    CPU_BOOST_ON_AC = 1;
    CPU_BOOST_ON_BAT = 0;
    CPU_SCALING_GOVERNOR_ON_AC = "powersave";
    CPU_SCALING_GOVERNOR_ON_BAT = "powersave";
    CPU_ENERGY_PERF_POLICY_ON_AC = "balance_performance";
    CPU_ENERGY_PERF_POLICY_ON_BAT = "performance";
  };

  services.thinkfan.levels = [
    [
      0
      0
      50
    ]
    [
      1
      45
      60
    ]
    [
      2
      56
      68
    ]
    [
      4
      64
      74
    ]
    [
      6
      70
      79
    ]
    [
      7
      76
      32767
    ]
  ];

  mySystem.ai = {
    modelPath = "${
      config.users.users.${config.mySystem.user}.home
    }/.local/share/llama-models/qwen2.5-coder-14b-instruct-q4_k_m.gguf";
    threads = 8;
    contextSize = 16384;
    gpuAccel = true;
  };

  programs.steam = {
    extraPackages = [
      pkgs.gamemode
      pkgs.ryzenadj
      pkgs.pkgsi686Linux.gamemode
      pkgs.rpcs3
      pkgs.ryubing
    ];
    enable = true;
    gamescopeSession.enable = true;
    remotePlay.openFirewall = true;
    localNetworkGameTransfers.openFirewall = true;
    fontPackages = with pkgs; [
      noto-fonts
      noto-fonts-cjk-sans
      liberation_ttf
    ];
  };
  services.udev.extraRules = ''
    # 8BitDo Ultimate 2 Wireless (2.4G / USB hidraw access for Steam Input, gyro, paddles)
    KERNEL=="hidraw*", ATTRS{idVendor}=="2dc8", ATTRS{idProduct}=="6013", MODE="0660", TAG+="uaccess"
    SUBSYSTEM=="usb", ATTRS{idVendor}=="2dc8", ATTRS{idProduct}=="6013", MODE="0660", TAG+="uaccess"
    SUBSYSTEM=="power_supply", RUN+="${pkgs.writeShellScript "udev-power-gaming" ''
      pgrep -x "dota2|rpcs3" >/dev/null && echo performance > /sys/firmware/acpi/platform_profile || true
    ''}" 
  '';

  systemd.user.services.gamemoded.serviceConfig.NoNewPrivileges = lib.mkForce false;

  security.polkit.extraConfig = ''
    polkit.addRule(function(action, subject) {
      if ((action.id.indexOf("com.feralinteractive.GameMode.") === 0 ||
           action.id === "org.freedesktop.policykit.exec") &&
          subject.isInGroup("users")) {
        return polkit.Result.YES;
      }
    });
  '';

  programs.gamemode = {
    enable = true;
    settings = {
      general = {
        renice = 10;
        ioprio = 0;
      };
      cpu = {
        park_cores = "no";
        pin_cores = "yes";
      };
      custom = {
        start = "${pkgs.writeShellScript "gamemode-start" ''
          /run/wrappers/bin/pkexec ${pkgs.writeShellScript "gamemode-start-root" ''
            echo performance > /sys/firmware/acpi/platform_profile
            for f in /sys/devices/system/cpu/cpu*/cpufreq/scaling_max_freq; do echo 4000000 > "$f"; done
          ''}
        ''}";
        end = "${pkgs.writeShellScript "gamemode-end" ''
          /run/wrappers/bin/pkexec ${pkgs.writeShellScript "gamemode-end-root" ''
            for f in /sys/devices/system/cpu/cpu*/cpufreq/scaling_max_freq; do cat /sys/devices/system/cpu/cpu0/cpufreq/cpuinfo_max_freq > "$f"; done
            echo balanced > /sys/firmware/acpi/platform_profile
          ''}
        ''}";
      };
    };
  };

  services.sunshine = {
    enable = true;
    autoStart = false;
    capSysAdmin = true;
    openFirewall = true;
    settings = {
      capture = "kms";
      encoder = "vaapi";
    };
    applications = {
      env = {
        PATH = "$(PATH):$(HOME)/.local/bin:/run/current-system/sw/bin";
      };
      apps = [
        {
          name = "Desktop";
          image-path = "desktop.png";
        }
        {
          name = "Steam";
          detached = [ "steam" ];
          image-path = "steam.png";
        }
      ];
    };
  };

  environment.systemPackages = with pkgs; [
    ryzenadj
    rpcs3
    ryubing
    gamescope
    mangohud
  ];

  mySystem.kanata.configFile = ./kanata.kbd;

  system.stateVersion = "25.11";

  systemd.network.networks."15-thunderbolt" = {
    matchConfig.Name = "thunderbolt0";
    address = [ "10.100.0.1/30" ];
    linkConfig.MTUBytes = "65520";
    networkConfig.DHCP = "no";
  };
}

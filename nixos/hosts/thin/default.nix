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

  networking.hostName = "thin";

  boot.kernelParams = [
    "i915.enable_fbc=1"
    "i915.enable_psr=1"
    "thinkpad_acpi.fan_control=1"
    "transparent_hugepage=madvise"
  ];

  hardware.cpu.x86.msr.enable = true;

  hardware.graphics = {
    enable = true;
    enable32Bit = true;
    extraPackages = with pkgs; [
      intel-media-driver
      intel-vaapi-driver
      libvdpau-va-gl
      intel-compute-runtime
    ];
  };

  services.undervolt = {
    enable = true;
    temp = 85;
    coreOffset = -70;
    gpuOffset = -35;
    uncoreOffset = -70;
    p1 = {
      limit = 18;
      window = 28;
    };
    p2 = {
      limit = 28;
      window = 10.0;
    };
  };

  services.tlp.settings = {
    CPU_BOOST_ON_AC = 1;
    CPU_BOOST_ON_BAT = 1;
    CPU_HWP_DYN_BOOST_ON_AC = 1;
    CPU_HWP_DYN_BOOST_ON_BAT = 1;
    CPU_MIN_PERF_ON_AC = 0;
    CPU_MIN_PERF_ON_BAT = 0;
    CPU_MAX_PERF_ON_AC = 85;
    CPU_MAX_PERF_ON_BAT = 40;
    CPU_SCALING_GOVERNOR_ON_AC = "powersave";
    CPU_SCALING_GOVERNOR_ON_BAT = "powersave";
    CPU_ENERGY_PERF_POLICY_ON_AC = "balance_power";
    CPU_ENERGY_PERF_POLICY_ON_BAT = "balance_power";
    PLATFORM_PROFILE_ON_AC = "balanced";
    PLATFORM_PROFILE_ON_BAT = "balanced";
  };

  services.thinkfan.levels = [
    [ 0 0 64 ]
    [ 1 52 72 ]
    [ 2 64 78 ]
    [ 4 72 84 ]
    [ 5 80 32767 ]
  ];

  mySystem.ai = {
    modelPath = "${
      config.users.users.${config.mySystem.user}.home
    }/.local/share/llama-models/qwen2.5-coder-7b-instruct-q4_k_m.gguf";
    threads = 4;
    contextSize = 8192;
  };

  systemd.services.trackpoint-smooth = {
    description = "Smooth Elan TrackPoint via uinput sub-pixel interpolation";
    wantedBy = [ "multi-user.target" ];
    after = [ "systemd-udev-settle.service" ];
    serviceConfig = {
      Restart = "always";
      RestartSec = 2;
      Nice = -15;
      Environment = [ "TP_ARGS=--base 3.15 --slope 0.45 --power 0.98 --knee 0.00 --max-gain 9.1 --scale 0.50 --alpha 0.30 --dyn-alpha 0.25 --release-brake 0.55 --phase-lead 0.25 --trend-lead 0.20 --dt-weight 0.40 --deadzone 0.00 --micro-step 0.73 --vec-smooth 0.73 --ortho-damp 0.49 --spline-up 0.60 --snapback-ms 35 --y-ratio 1.00 --up-boost 1.00 --right-boost 1.00 --scroll-speed 0.25 --mid-debounce-ms 35 --mid-max-ms 260 --base 3.48 --slope 0.93 --power 1.10 --knee 0.00 --max-gain 15.6 --scale 0.10 --alpha 0.30 --dyn-alpha 0.25 --release-brake 0.55 --phase-lead 0.25 --trend-lead 0.20 --dt-weight 0.40 --deadzone 0.00 --micro-step 0.73 --vec-smooth 0.73 --ortho-damp 0.49 --spline-up 0.60 --snapback-ms 35 --y-ratio 0.50 --up-boost 1.00 --right-boost 1.00 --scroll-speed 0.25 --mid-debounce-ms 40 --mid-max-ms 260 --base 2.70 --slope 0.35 --power 0.75 --knee 0.00 --max-gain 6.2 --scale 0.30 --alpha 0.35 --dyn-alpha 0.00 --release-brake 0.55 --phase-lead 0.00 --trend-lead 0.80 --dt-weight 0.40 --deadzone 0.00 --micro-step 0.98 --vec-smooth 0.73 --ortho-damp 0.49 --spline-up 1.00 --snapback-ms 35 --y-ratio 1.00 --up-boost 1.00 --right-boost 1.00 --scroll-speed 0.25 --mid-debounce-ms 40 --mid-max-ms 260 --base 4.20 --slope 0.55 --power 1.40 --knee 0.00 --max-gain 6.2 --scale 0.30 --alpha 0.35 --dyn-alpha 0.00 --release-brake 0.00 --phase-lead 0.00 --trend-lead 0.80 --dt-weight 0.40 --deadzone 0.00 --micro-step 0.98 --vec-smooth 0.73 --ortho-damp 0.50 --spline-up 1.00 --snapback-ms 65 --y-ratio 1.00 --up-boost 1.16 --right-boost 1.16 --scroll-speed 0.25 --mid-debounce-ms 65 --mid-max-ms 260 --base 4.20 --slope 0.55 --power 1.40 --knee 0.00 --max-gain 6.2 --scale 0.30 --alpha 0.35 --dyn-alpha 0.00 --release-brake 0.00 --phase-lead 0.00 --trend-lead 0.80 --dt-weight 0.40 --deadzone 0.00 --micro-step 0.98 --vec-smooth 0.73 --ortho-damp 0.50 --spline-up 1.00 --snapback-ms 65 --y-ratio 1.00 --up-boost 1.16 --right-boost 1.16 --scroll-speed 0.25 --mid-debounce-ms 65 --mid-max-ms 260 --base 4.20 --slope 0.55 --power 1.40 --knee 0.00 --max-gain 6.2 --scale 0.30 --alpha 0.35 --dyn-alpha 0.00 --release-brake 0.00 --phase-lead 0.00 --trend-lead 0.80 --dt-weight 0.40 --deadzone 0.00 --micro-step 0.98 --vec-smooth 0.73 --ortho-damp 0.50 --spline-up 1.00 --snapback-ms 65 --y-ratio 1.00 --up-boost 1.16 --right-boost 1.16 --scroll-speed 0.25 --mid-debounce-ms 65 --mid-max-ms 260 --base 4.20 --slope 0.55 --power 1.40 --knee 0.00 --max-gain 6.2 --scale 0.30 --alpha 0.35 --dyn-alpha 0.00 --release-brake 0.00 --phase-lead 0.00 --trend-lead 0.80 --dt-weight 0.40 --deadzone 0.00 --micro-step 0.98 --vec-smooth 0.73 --ortho-damp 0.50 --spline-up 1.00 --snapback-ms 65 --y-ratio 1.00 --up-boost 1.16 --right-boost 1.16 --scroll-speed 0.25 --mid-debounce-ms 65 --mid-max-ms 260 --base 4.20 --slope 0.55 --power 1.40 --knee 0.00 --max-gain 6.2 --scale 0.30 --alpha 0.35 --dyn-alpha 0.00 --release-brake 0.00 --phase-lead 0.00 --trend-lead 0.80 --dt-weight 0.40 --deadzone 0.00 --micro-step 0.98 --vec-smooth 0.73 --ortho-damp 0.50 --spline-up 1.00 --snapback-ms 65 --y-ratio 1.00 --up-boost 1.16 --right-boost 1.16 --scroll-speed 0.25 --mid-debounce-ms 65 --mid-max-ms 260 --hz 240" ];
      EnvironmentFile = "-/var/lib/trackpoint-smooth/profile.env";
      ExecStart = pkgs.writeShellScript "tp-smooth-run" ''
        STORE_BIN="${pkgs.runCommand "trackpoint-smooth" { nativeBuildInputs = [ pkgs.gcc ]; } "mkdir -p $out/bin && gcc -O2 ${../scripts/trackpoint-smooth.c} -lm -o $out/bin/trackpoint-smooth"}/bin/trackpoint-smooth"
        if [ -x /var/lib/trackpoint-smooth/trackpoint-smooth ] && [ /var/lib/trackpoint-smooth/trackpoint-smooth -nt "$STORE_BIN" ]; then
          exec /var/lib/trackpoint-smooth/trackpoint-smooth $TP_ARGS
        fi
        exec "$STORE_BIN" $TP_ARGS
      '';
    };
  };

  mySystem.kanata.configFile = ./kanata.kbd;

  system.stateVersion = "25.11";

  systemd.network.networks."40-thunderbolt" = {
    matchConfig.Name = "thunderbolt0";
    address = [ "10.100.0.2/30" ];
    linkConfig.MTUBytes = "65520";
    networkConfig.DHCP = "no";
  };
}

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
      Environment = [ "TP_ARGS=--hz 120 --alpha 0.28 --dyn-alpha 0.30 --base 2.82 --slope 0.40 --power 0.97 --max-gain 8.3 --knee 1.27 --deadzone 0.00 --micro-step 0.00 --y-ratio 1.00 --up-boost 1.00 --right-boost 1.00 --scale 0.38 --scroll-speed 0.25 --mid-debounce-ms 35 --mid-max-ms 260 --snapback-ms 35 --vec-smooth 1.00 --spline-up 1.00 --ortho-damp 1.00 --phase-lead 1.00 --release-brake 1.00 --dt-weight 1.00 --trend-lead 1.00" ];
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
}

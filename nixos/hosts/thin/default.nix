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
      limit = 23;
      window = 28;
    };
    p2 = {
      limit = 27;
      window = 8.0;
    };
  };

  services.tlp.settings = {
    CPU_BOOST_ON_AC = 1;
    CPU_BOOST_ON_BAT = 0;
    CPU_HWP_DYN_BOOST_ON_AC = 1;
    CPU_MIN_PERF_ON_AC = 0;
    CPU_MIN_PERF_ON_BAT = 0;
    CPU_MAX_PERF_ON_AC = 90;
    CPU_MAX_PERF_ON_BAT = 70;
    CPU_SCALING_GOVERNOR_ON_AC = "powersave";
    CPU_SCALING_GOVERNOR_ON_BAT = "powersave";
    CPU_ENERGY_PERF_POLICY_ON_AC = "balance_power";
    CPU_ENERGY_PERF_POLICY_ON_BAT = "power";
    PLATFORM_PROFILE_ON_AC = "balanced";
    PLATFORM_PROFILE_ON_BAT = "low-power";
  };

  services.thinkfan.levels = [
    [
      0
      0
      65
    ]
    [
      1
      58
      73
    ]
    [
      2
      69
      79
    ]
    [
      4
      75
      86
    ]
    [
      7
      83
      32767
    ]
  ];

  mySystem.ai = {
    modelPath = "${
      config.users.users.${config.mySystem.user}.home
    }/.local/share/llama-models/qwen2.5-coder-7b-instruct-q4_k_m.gguf";
    threads = 4;
    contextSize = 8192;
  };

  mySystem.kanata.configFile = ./kanata.kbd;

  system.stateVersion = "25.11";
}

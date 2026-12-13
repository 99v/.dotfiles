{ pkgs, lib, ... }:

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
    coreOffset = -80;
    gpuOffset = -50;
    uncoreOffset = -80;
    analogioOffset = -50;
  };

  services.tlp.settings = {
    CPU_SCALING_GOVERNOR_ON_AC = "performance";
    CPU_SCALING_GOVERNOR_ON_BAT = "powersave";
    CPU_ENERGY_PERF_POLICY_ON_AC = "performance";
    CPU_ENERGY_PERF_POLICY_ON_BAT = "power";
    CPU_BOOST_ON_AC = 1;
    CPU_BOOST_ON_BAT = 0;
    PLATFORM_PROFILE_ON_AC = "performance";
    PLATFORM_PROFILE_ON_BAT = "low-power";
    PCIE_ASPM_ON_AC = "default";
    PCIE_ASPM_ON_BAT = "powersupersave";
  };

  mySystem = {
    virtualization.enable = true;
    netLab.enable = true;
    ai = {
      enable = true;
      modelPath = "/home/user/.local/share/llama-models/qwen2.5-coder-7b-instruct-q4_k_m.gguf";
    };
  };

  system.stateVersion = "25.11";
}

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
      includeDefaultModules = false;
      availableKernelModules = [
        "xhci_pci"
        "ahci"
        "nvme"
        "usb_storage"
        "sd_mod"
        "sdhci_pci"
      ];
    };
    kernelModules = [
      "thinkpad_acpi"
      "snd-seq"
      "snd-seq-midi"
    ];
    supportedFilesystems = [
      "ntfs"
      "exfat"
    ];
    kernelParams = [
      "i915.enable_guc=2"
      "i915.enable_fbc=1"
      "i915.enable_psr=1"
      "thinkpad_acpi.fan_control=1"
      "transparent_hugepage=madvise"
      "mem_sleep_default=deep"
      "resume_offset=102400"
    ];
    resumeDevice = "/dev/disk/by-uuid/cf90774a-5548-4198-b227-f1eca96d1d76";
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
  swapDevices = lib.mkForce [
    {
      device = "/var/lib/swapfile";
      size = 16 * 1024;
    }
  ];
  services.fstrim.enable = true;

  systemd.oomd.enable = false;
  services.earlyoom = {
    enable = true;
    enableNotifications = true;
    freeMemThreshold = 3;
    freeSwapThreshold = 20;
    extraArgs = [
      "-r"
      "1"
      "--prefer"
      "^(.*/)?(nix-daemon|cc1plus|clang|rustc|cargo|java|node)$"
      "--avoid"
      "^(.*/)?(sway|dbus|systemd|Xwayland|pipewire|wireplumber|foot|alacritty|kitty)$"
    ];
  };
  services.systembus-notify.enable = true;
}

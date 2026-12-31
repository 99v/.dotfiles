{
  config,
  pkgs,
  lib,
  ...
}:

let
  cfg = config.mySystem.virtualization;
in
{
  options.mySystem.virtualization.enable = lib.mkEnableOption "Virtualization and containers (Libvirt, Podman)";

  config = lib.mkIf cfg.enable {
    virtualisation.libvirtd = {
      enable = true;
      onShutdown = "suspend";
      qemu = {
        swtpm.enable = true;
        vhostUserPackages = with pkgs; [ virtiofsd ];
      };
    };
    systemd.services.libvirtd.wantedBy = lib.mkForce [ ];
    systemd.sockets.libvirtd.wantedBy = [ "sockets.target" ];
    systemd.services.systemd-machined.wantedBy = lib.mkForce [ ];
    programs.virt-manager.enable = true;

    virtualisation.podman = {
      enable = true;
      dockerCompat = true;
      defaultNetwork.settings.dns_enabled = true;
    };
    systemd.user.settings.Manager.DefaultDelegate = "yes";
    environment.etc."containers/containers.conf".text = lib.mkForce ''
      [engine]
      cgroup_manager = "cgroupfs"
      events_logger = "file"
    '';

    users.users.${config.mySystem.user}.extraGroups = [
      "libvirtd"
      "kvm"
      "qemu-libvirtd"
      "podman"
    ];

    environment.systemPackages = with pkgs; [
      virt-viewer
      virtio-win
      quickemu
      distrobox
    ];
  };
}

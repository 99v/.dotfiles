{ ... }:

{
  networking = {
    hostName = "system";
    useNetworkd = true;
    networkmanager.enable = false;
    dhcpcd.enable = false;
    firewall.enable = true;
    nftables.enable = true;
    wireless.iwd = {
      enable = true;
      settings = {
        General = {
          EnableNetworkConfiguration = true;
          NameResolvingService = "systemd";
        };
        Settings.AutoConnect = true;
        Network.RoutePriorityOffset = 300;
      };
    };
  };

  services.resolved.enable = true;
  services.openssh = {
    enable = true;
    settings = {
      PermitRootLogin = "no";
      PasswordAuthentication = true;
    };
  };

  programs.ssh.startAgent = true;
  programs.mtr.enable = true;
}

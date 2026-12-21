{ lib, ... }:

{
  systemd.network.wait-online.enable = false;

  networking = {
    hostName = lib.mkDefault "thin";
    useNetworkd = true;
    dhcpcd.enable = false;
    firewall = {
      enable = true;
      trustedInterfaces = [
        "br+"
        "tap+"
        "veth+"
        "virbr+"
      ];
    };
    nftables.enable = true;
    wireless.iwd = {
      enable = true;
      settings = {
        General.EnableNetworkConfiguration = false;
        Settings.AutoConnect = true;
      };
    };
  };

  systemd.network.networks = {
    "10-unmanaged-labs" = {
      matchConfig.Name = "br* tap* veth* virbr*";
      linkConfig.Unmanaged = "yes";
    };
    "20-wireless" = {
      matchConfig.Type = "wlan";
      networkConfig = {
        DHCP = "yes";
        IPv6AcceptRA = true;
      };
      dhcpV4Config = {
        RouteMetric = 300;
        UseDNS = false;
      };
      ipv6AcceptRAConfig = {
        RouteMetric = 300;
        UseDNS = false;
      };
    };
    "30-wired" = {
      matchConfig.Type = "ether";
      networkConfig = {
        DHCP = "yes";
        IPv6AcceptRA = true;
      };
      dhcpV4Config = {
        RouteMetric = 100;
        UseDNS = false;
      };
      ipv6AcceptRAConfig = {
        RouteMetric = 100;
        UseDNS = false;
      };
    };
  };

  networking.nameservers = [
    "1.1.1.1"
    "9.9.9.9"
  ];

  services.resolved = {
    enable = true;
    settings.Resolve = {
      DNSOverTLS = "no";
      DNSSEC = "allow-downgrade";
      FallbackDNS = [ "1.1.1.1" "9.9.9.9" ];
    };
  };
  services.openssh = {
    enable = true;
    settings = {
      PermitRootLogin = "no";
      PasswordAuthentication = false;
    };
  };

  programs.ssh.startAgent = true;
  programs.mtr.enable = true;
}

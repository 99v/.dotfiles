{
  config,
  pkgs,
  lib,
  ...
}:

let
  cfg = config.mySystem.netLab;
in
{
  options.mySystem.netLab.enable = lib.mkEnableOption "Network lab tools (GNS3, Wireshark)";

  config = lib.mkIf cfg.enable {
    services.gns3-server = {
      enable = true;
      ubridge.enable = true;
      vpcs.enable = true;
    };

    systemd.services.gns3-server.path = with pkgs; [
      dynamips
      vpcs
      ubridge
    ];

    programs.wireshark = {
      enable = true;
      package = pkgs.wireshark;
    };

    users.users.user.extraGroups = [
      "gns3"
      "ubridge"
      "wireshark"
    ];

    environment.systemPackages = with pkgs; [
      gns3-gui
      vpcs
      dynamips
      tcpdump
      tshark
      termshark
      trippy
      sniffnet
      bandwhich
      nethogs
      iperf3
    ];
  };
}

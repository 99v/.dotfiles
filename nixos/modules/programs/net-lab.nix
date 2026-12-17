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

    systemd.services.gns3-server.wantedBy = lib.mkForce [ ];

    security.polkit.extraConfig = ''
      polkit.addRule(function(action, subject) {
        if (action.id == "org.freedesktop.systemd1.manage-units" &&
            action.lookup("unit") == "gns3-server.service" &&
            subject.isInGroup("gns3")) {
          return polkit.Result.YES;
        }
      });
    '';

    systemd.services.gns3-server.path = with pkgs; [
      dynamips
      vpcs
      ubridge
    ];

    programs.wireshark = {
      enable = true;
      package = pkgs.wireshark;
    };

    users.users.${config.mySystem.user}.extraGroups = [
      "gns3"
      "ubridge"
      "wireshark"
    ];

    environment.systemPackages = with pkgs; [
      (lib.hiPrio (pkgs.writeShellScriptBin "gns3" ''
        systemctl is-active -q gns3-server.service || systemctl start gns3-server.service
        exec ${pkgs.gns3-gui}/bin/gns3 "$@"
      ''))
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

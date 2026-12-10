{
  pkgs,
  ...
}:

{
  hardware.graphics = {
    enable = true;
    enable32Bit = true;
    extraPackages = with pkgs; [
      intel-media-driver
      intel-vaapi-driver
      intel-compute-runtime
      libvdpau-va-gl
      libva-utils
      vulkan-loader
      vulkan-validation-layers
    ];
  };

  hardware.cpu.x86.msr.enable = true;

  hardware.bluetooth.enable = true;
  hardware.bluetooth.settings.General.Experimental = true;
  services.blueman.enable = true;

  services.power-profiles-daemon.enable = false;


  systemd.services.disable-power-led = {
    description = "Disable ThinkPad power button LED";
    wantedBy = [ "multi-user.target" ];
    after = [ "systemd-modules-load.service" ];
    serviceConfig = {
      Type = "oneshot";
      ExecStart = "${pkgs.bash}/bin/bash -c 'echo \"0 off\" > /proc/acpi/ibm/led || true'";
    };
  };
  services.tlp = {
    enable = true;
    settings = {
      USB_AUTOSUSPEND = 1;
      CPU_BOOST_ON_AC = 1;
      CPU_BOOST_ON_BAT = 0;
      CPU_MIN_PERF_ON_AC = 0;
      CPU_MIN_PERF_ON_BAT = 0;
      CPU_MAX_PERF_ON_AC = 100;
      CPU_MAX_PERF_ON_BAT = 80;
      START_CHARGE_THRESH_BAT0 = 72;
      STOP_CHARGE_THRESH_BAT0 = 82;
      PCIE_ASPM_ON_AC = "performance";
      PCIE_ASPM_ON_BAT = "powersupersave";
      CPU_SCALING_GOVERNOR_ON_AC = "powersave";
      CPU_SCALING_GOVERNOR_ON_BAT = "powersave";
      CPU_ENERGY_PERF_POLICY_ON_AC = "balance_performance";
      CPU_ENERGY_PERF_POLICY_ON_BAT = "balance_power";
      SOUND_POWER_SAVE_ON_AC = 0;
      SOUND_POWER_SAVE_ON_BAT = 1;
      SOUND_POWER_SAVE_CONTROLLER = "Y";
      SATA_LINK_PWR_ON_AC = "med_power_with_dipm";
      SATA_LINK_PWR_ON_BAT = "min_power";
    };
  };

  services.undervolt = {
    enable = true;
    coreOffset = -70;
    gpuOffset = -35;
    uncoreOffset = -70;
    p1 = {
      limit = 20;
      window = 28;
    };
    p2 = {
      limit = 30;
      window = 2.0;
    };
  };

  services.thinkfan = {
    enable = true;
    sensors = [
      {
        type = "tpacpi";
        query = "/proc/acpi/ibm/thermal";
      }
    ];
    levels = [
      [
        0
        0
        58
      ]
      [
        1
        50
        66
      ]
      [
        3
        58
        74
      ]
      [
        5
        66
        82
      ]
      [
        7
        74
        32767
      ]
    ];
  };

  services.thermald.enable = false;
  services.fwupd.enable = true;

  services.libinput = {
    enable = true;
    mouse = {
      accelProfile = "flat";
      accelSpeed = "1";
    };
    touchpad.additionalOptions = ''
      Option "Ignore" "on"
    '';
  };

  services.udev.extraRules = ''
    ACTION=="add|change", KERNEL=="serio*", ATTR{sensitivity}="250"
    ACTION=="add|change", KERNEL=="serio*", ATTR{speed}="250"
  '';

  systemd.tmpfiles.rules = [
    "z /proc/acpi/ibm/led 0664 root users -"
  ];

  systemd.user.services.ru-led-indicator = {
    description = "Sync ThinkPad power LED with Russian layout and periodic low battery pulse";
    wantedBy = [ "default.target" ];
    path = [ pkgs.sway pkgs.jq pkgs.coreutils ];
    serviceConfig = {
      Restart = "always";
      RestartSec = 2;
      ExecStart = "${pkgs.dash}/bin/dash ${pkgs.writeText "ru-led-indicator.sh" ''
        LED="/proc/acpi/ibm/led"
        last_state=""

        while [ -z "$SWAYSOCK" ]; do
          for s in /run/user/$(id -u)/sway-ipc.*.sock; do
            [ -S "$s" ] && export SWAYSOCK="$s" && break
          done
          [ -z "$SWAYSOCK" ] && sleep 1
        done

        set_led() {
          [ "$1" = "$last_state" ] && return
          printf "%s\n" "$1" > "$LED" 2>/dev/null && last_state="$1"
        }

        update_layout_led() {
          if swaymsg -t get_inputs 2>/dev/null | jq -e '[.[] | select(.type=="keyboard" and (.name | test("HDA Intel"; "i") | not)) | .xkb_active_layout_name] | any(test("Russian"; "i"))' >/dev/null 2>&1; then
            set_led "0 on"
          else
            set_led "0 off"
          fi
        }

        battery_loop() {
          while sleep 15; do
            low_bat=0
            for bat in /sys/class/power_supply/BAT*; do
              [ -d "$bat" ] || continue
              cap=100
              stat="Full"
              [ -r "$bat/capacity" ] && read -r cap < "$bat/capacity"
              [ -r "$bat/status" ] && read -r stat < "$bat/status"
              if [ "$stat" = "Discharging" ] && [ "$cap" -lt 15 ]; then
                low_bat=1
              fi
            done

            if [ "$low_bat" -eq 1 ]; then
              printf "0 blink\n" > "$LED" 2>/dev/null
              last_state="0 blink"
              sleep 1.5
              update_layout_led
            fi
          done
        }

        update_layout_led
        battery_loop &

        stdbuf -oL swaymsg -m -t subscribe '["input"]' | while IFS= read -r line; do
          case "$line" in
            *"xkb_layout"*) update_layout_led ;;
          esac
        done
      ''}";
    };
  };

  environment.systemPackages = [
    (let
      step = pkgs.writeShellScript "watts-step" ''
        f="/sys/class/powercap/intel-rapl:1/energy_uj"
        t="/tmp/psys_last_$USER"
        cur=$(sudo /run/current-system/sw/bin/cat "$f" 2>/dev/null)
        now=$(date +%s%6N)
        if [ -f "$t" ] && [ -n "$cur" ]; then
          read prev ptime < "$t"
          echo "$cur $now" > "$t"
          awk -v c="$cur" -v p="$prev" -v n="$now" -v pt="$ptime" 'BEGIN {
            dt = (n - pt) / 1e6
            if (dt > 0 && c >= p) printf "Потребление: %.2f W\n", ((c - p) / 1e6) / dt
            else print "Калибровка..."
          }'
        else
          echo "$cur $now" > "$t"
          echo "Калибровка..."
        fi
      '';
    in pkgs.writeShellScriptBin "watts" ''
      rm -f "/tmp/psys_last_$USER"
      exec ${pkgs.viddy}/bin/viddy -n 1 ${step}
    '')
  ];

  services.logind.settings.Login = {
    HandleLidSwitch = "ignore";
    HandleLidSwitchDocked = "ignore";
  };
}

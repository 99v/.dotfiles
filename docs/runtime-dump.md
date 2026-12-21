# Runtime System Snapshot (`thin`)

> Generated on demand via `sys-snap` (log depth: 37 lines). Contains live hardware, compositor, network, and service telemetry.

## 1. Host, Kernel & NixOS Generation
```text
Host:       thin
Timestamp:  2026-12-21T21:17:34+03:00
Kernel:     7.3.8
Uptime:     19:54
Cmdline:    initrd=\EFI\nixos\w28jfbgs1s2gy2glmrkd1zbansihw087-initrd-linux-7.3.8-initrd.efi init=/nix/store/dfb16xbgnwai728fl1xq4v8p9fn129wq-nixos-system-thin-27.05.20261206.f13cc22/init i915.enable_fbc=1 i915.enable_psr=1 thinkpad_acpi.fan_control=1 transparent_hugepage=madvise root=fstab loglevel=4 lsm=landlock,yama,bpf
Current:    /nix/store/yll2xn4dq3pm4mlxf640lwjmxphgkn27-nixos-system-thin-27.05.20261206.f13cc22
Repo HEAD:  6c78aa1 (refactor)
Repo dirty: 2 uncommitted file(s)
--- Recent Generations ---
2026-12-20 22:06 /nix/var/nix/profiles/system-1163-link -> /nix/store/dvpdh0591v6sh10sjcmhfy0hk6c0wn2z-nixos-system-thin-27.05.20261206.f13cc22
2026-12-20 22:10 /nix/var/nix/profiles/system-1164-link -> /nix/store/dfb16xbgnwai728fl1xq4v8p9fn129wq-nixos-system-thin-27.05.20261206.f13cc22
2026-12-21 21:16 /nix/var/nix/profiles/system-1165-link -> /nix/store/yll2xn4dq3pm4mlxf640lwjmxphgkn27-nixos-system-thin-27.05.20261206.f13cc22
```

## 2. Power, Thermals, CPU & Fan
```text
ACPI Profile: balanced
TLP Last Pwr: 0 0 (0=AC, 1=BAT)
BAT0: Not charging | 81% | 0.00 W | cycles: 246 | thresholds: 72-82%
--- ThinkPad Thermal & Fan ---
temperatures:	53 -128 0 0 42 0 0 0
status:		enabled
speed:		2513
level:		1
commands:	level <level> (<level> is 0-7, auto, disengaged, full-speed)
commands:	enable, disable
commands:	watchdog <timeout> (<timeout> is 0 (off), 1-120 (seconds))
--- CPU Frequency & Governor ---
Governor: powersave | EPP: balance_power | Freq: min=0.80G avg=0.80G max=0.80G (8 threads)
```

## 3. Memory, ZRAM, Disk & Top Processes
```text
               total        used        free      shared  buff/cache   available
Mem:            15Gi       6,0Gi       5,0Gi       1,0Gi       5,4Gi       9,4Gi
Swap:           23Gi       1,3Gi        22Gi
--- ZRAM ---
NAME       ALGORITHM DISKSIZE DATA  COMPR  TOTAL STREAMS MOUNTPOINT
/dev/zram0 zstd          7,7G 1,2G 262,5M 273,9M         [SWAP]
--- Disk ---
Filesystem      Size  Used Avail Use% Mounted on
/dev/sda2       233G  208G   13G  95% /
/dev/sda1      1022M   58M  965M   6% /boot
--- Top 8 RSS ---
    PID COMMAND         %CPU   RSS
96090   chrome              33.9%  1299.2 MiB
37041   firefox              1.8%   604.3 MiB
95081   chrome               5.1%   506.1 MiB
764076  chrome              16.0%   448.3 MiB
745717  chrome               2.1%   404.0 MiB
422501  Isolated             Web%     0.0 MiB
882236  mpv                 35.0%   357.3 MiB
39250   Isolated             Web%     0.0 MiB
--- Top 8 CPU ---
    PID COMMAND         %CPU   RSS
901769  ps                   200%     4.0 MiB
882236  mpv                 35.0%   357.3 MiB
96090   chrome              33.9%  1299.2 MiB
764076  chrome              16.0%   448.3 MiB
760788  .qbittorrent-wr      9.3%   131.8 MiB
901698  bash                 8.8%     4.2 MiB
95131   chrome               8.4%   212.3 MiB
900959  .kitty-wrapped       6.7%   109.5 MiB
```

## 4. Wayland, Outputs, Input Devices & GPU
```text
Desktop: sway | Wayland: wayland-1
--- Outputs ---
eDP-1: active=true 1920x1080@60.033Hz scale=1.0
--- Keyboards & Input Paths ---
0:0:Soundcore_Space_Q45_(AVRCP) | layout=English (US)
0:0:thin_(MCS) | layout=English (US)
1:1:kanata | layout=English (US)
6058:20564:ThinkPad_Extra_Buttons | layout=English (US)
1:1:AT_Translated_Set_2_keyboard | layout=English (US)
0:3:Sleep_Button | layout=English (US)
0:1:Power_Button | layout=English (US)
0:6:Video_Bus | layout=English (US)
0:0:HDA_Intel_PCH_Headphone | layout=English (US)
lrwxrwxrwx 1 root root 9 дек 21 01:22 /dev/input/by-path/platform-i8042-serio-0-event-kbd -> ../event0
--- Loaded Key Modules ---
i915                 5177344  77
kvm_intel             450560  0
thinkpad_acpi         204800  0
zram                   81920  1
```

## 5. Audio (PipeWire & LEDs)
```text
Sink:   Volume: 1.05
Source: Volume: 1.00
LEDs: mute=0 micmute=0 power=supported
MPD socket: inactive
inactive | service: inactive
inactive
```

## 6. Network, DNS & Listening Ports
```text
lo               UNKNOWN        127.0.0.1/8 ::1/128 
enp0s31f6        DOWN           
wlan0            UP             192.168.1.176/24 metric 300 fe80::da3b:bfff:fe84:caba/64 
--- Default Route ---
default via 192.168.1.1 dev wlan0 proto dhcp src 192.168.1.176 metric 300 
--- Resolved DNS ---
Global
           Protocols: +LLMNR +mDNS -DNSOverTLS DNSSEC=allow-downgrade/supported
  Current DNS Server: 1.1.1.1
         DNS Servers: 1.1.1.1 9.9.9.9
Fallback DNS Servers: 1.1.1.1 9.9.9.9
Link 4 (wlan0)
    Current Scopes: DNS LLMNR/IPv4 LLMNR/IPv6
         Protocols: +DefaultRoute +LLMNR -mDNS -DNSOverTLS
                    DNSSEC=allow-downgrade/supported
Current DNS Server: 8.8.8.8
       DNS Servers: 8.8.8.8
Link 2 (enp0s31f6)
    Current Scopes: none
         Protocols: -DefaultRoute +LLMNR -mDNS -DNSOverTLS
                    DNSSEC=allow-downgrade/supported
--- Listening Sockets ---
Netid State  Recv-Q Send-Q                     Local Address:Port  Peer Address:PortProcess
udp   UNCONN 0      0                                0.0.0.0:6771       0.0.0.0:*    users:((".qbittorrent-wr",pid=760788,fd=36))
udp   UNCONN 0      0                                0.0.0.0:6771       0.0.0.0:*    users:((".qbittorrent-wr",pid=760788,fd=35))
udp   UNCONN 0      0                             127.0.0.54:53         0.0.0.0:*   
udp   UNCONN 0      0                          127.0.0.53%lo:53         0.0.0.0:*   
udp   UNCONN 0      0                    192.168.1.176%wlan0:17776      0.0.0.0:*    users:((".qbittorrent-wr",pid=760788,fd=29))
udp   UNCONN 0      0                           127.0.0.1%lo:17776      0.0.0.0:*    users:((".qbittorrent-wr",pid=760788,fd=27))
udp   UNCONN 0      0                          192.168.1.176:50937      0.0.0.0:*    users:((".qbittorrent-wr",pid=760788,fd=44))
udp   UNCONN 0      0                            224.0.0.251:5353       0.0.0.0:*    users:(("chrome",pid=95081,fd=376))
udp   UNCONN 0      0                            224.0.0.251:5353       0.0.0.0:*    users:(("chrome",pid=95132,fd=66))
udp   UNCONN 0      0                            224.0.0.251:5353       0.0.0.0:*    users:(("chrome",pid=95132,fd=50))
udp   UNCONN 0      0                                0.0.0.0:5353       0.0.0.0:*   
udp   UNCONN 0      0                                0.0.0.0:5355       0.0.0.0:*   
udp   UNCONN 0      0                                      *:6771             *:*    users:((".qbittorrent-wr",pid=760788,fd=38))
udp   UNCONN 0      0                                      *:6771             *:*    users:((".qbittorrent-wr",pid=760788,fd=37))
udp   UNCONN 0      0      [fe80::da3b:bfff:fe84:caba]%wlan0:17776         [::]:*    users:((".qbittorrent-wr",pid=760788,fd=32))
udp   UNCONN 0      0                               [::1]%lo:17776         [::]:*    users:((".qbittorrent-wr",pid=760788,fd=30))
udp   UNCONN 0      0                                   [::]:5353          [::]:*   
udp   UNCONN 0      0                                   [::]:5355          [::]:*   
tcp   LISTEN 0      30                          127.0.0.1%lo:17776      0.0.0.0:*    users:((".qbittorrent-wr",pid=760788,fd=25))
tcp   LISTEN 0      4096                             0.0.0.0:5355       0.0.0.0:*   
tcp   LISTEN 0      4096                          127.0.0.54:53         0.0.0.0:*   
tcp   LISTEN 0      30                   192.168.1.176%wlan0:17776      0.0.0.0:*    users:((".qbittorrent-wr",pid=760788,fd=28))
tcp   LISTEN 0      4096                       127.0.0.53%lo:53         0.0.0.0:*   
tcp   LISTEN 0      128                              0.0.0.0:22         0.0.0.0:*   
```

## 7. Systemd Units & Recent Errors
```text
Failed system units: 0
Failed user units:   0
--- Key Services ---
sys  kanata-keys          active
sys  thinkfan             active
sys  tlp                  active
sys  systemd-resolved     active
sys  firewall             inactive
inactive
user thinkpad-daemon      active
user llama-server         inactive
inactive
user swaync               active
user udiskie              active
--- Kernel Errors (last 37) ---
2026-12-21T01:22:49+03:00 thin kernel: x86/cpu: SGX disabled or unsupported by BIOS.
2026-12-21T01:22:49+03:00 thin kernel: ACPI BIOS Error (bug): Failure creating named object [\_SB.PCI0.RP07.BRST], AE_ALREADY_EXISTS (20260408/dswload2-326)
2026-12-21T01:22:49+03:00 thin kernel: ACPI Error: AE_ALREADY_EXISTS, During name lookup/catalog (20260408/psobject-220)
2026-12-21T01:22:49+03:00 thin kernel: ACPI BIOS Error (bug): Failure creating named object [\_SB.PCI0.RP07.RSTX], AE_ALREADY_EXISTS (20260408/dswload2-326)
2026-12-21T01:22:49+03:00 thin kernel: ACPI Error: AE_ALREADY_EXISTS, During name lookup/catalog (20260408/psobject-220)
2026-12-21T01:22:49+03:00 thin kernel: ACPI BIOS Error (bug): Failure creating named object [\_SB.PCI0.RP07.RSTG], AE_ALREADY_EXISTS (20260408/dswload2-326)
2026-12-21T01:22:49+03:00 thin kernel: ACPI Error: AE_ALREADY_EXISTS, During name lookup/catalog (20260408/psobject-220)
2026-12-21T01:22:49+03:00 thin kernel: ACPI BIOS Error (bug): Failure creating named object [\_SB.PCI0.RP07.PXSX.L850], AE_ALREADY_EXISTS (20260408/dswload2-326)
2026-12-21T01:22:49+03:00 thin kernel: ACPI Error: AE_ALREADY_EXISTS, During name lookup/catalog (20260408/psobject-220)
2026-12-21T01:22:49+03:00 thin kernel: ACPI BIOS Error (bug): Failure creating named object [\_SB.PCI0.RP07.PXSX._RST], AE_ALREADY_EXISTS (20260408/dswload2-326)
2026-12-21T01:22:49+03:00 thin kernel: ACPI Error: AE_ALREADY_EXISTS, During name lookup/catalog (20260408/psobject-220)
2026-12-21T01:22:56+03:00 thin kernel: iwlwifi 0000:00:14.3: BIOS contains WGDS but no WRDS
2026-12-21T01:26:54+03:00 thin kernel: Bluetooth: hci0: SCO packet for unknown connection handle 257
2026-12-21T07:55:43+03:00 thin kernel: i915 0000:00:02.0: [drm] *ERROR* Atomic update failure on pipe A (start=76 end=77) time 3523 us, min 1073, max 1079, scanline start 915, end 15
--- System Errors (last 37) ---
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.gnome.keyring' in service file '/nix/store/ii0yyvmzq1s5gcrzcjxhmm968wfk62l2-gnome-keyring-50.0/share/dbus-1/services/org.gnome.keyring.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.flatpak.Authenticator.Oci' in service file '/nix/store/4al68hzx9cjln5s9wd2n9pj87z0lsr5n-flatpak-1.18.6/share/dbus-1/services/org.flatpak.Authenticator.Oci.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.Flatpak' in service file '/nix/store/4al68hzx9cjln5s9wd2n9pj87z0lsr5n-flatpak-1.18.6/share/dbus-1/services/org.freedesktop.Flatpak.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.portal.Flatpak' in service file '/nix/store/4al68hzx9cjln5s9wd2n9pj87z0lsr5n-flatpak-1.18.6/share/dbus-1/services/org.freedesktop.portal.Flatpak.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.blueman.Applet' in service file '/nix/store/6r5fsankr4inv2fl725gjx140ncmrm8g-blueman-2.4.6/share/dbus-1/services/org.blueman.Applet.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.blueman.Manager' in service file '/nix/store/6r5fsankr4inv2fl725gjx140ncmrm8g-blueman-2.4.6/share/dbus-1/services/org.blueman.Manager.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.FileManager1' in service file '/nix/store/lmc6xaa467b7nb4r3sk8cwp92za3px9s-nautilus-51.1/share/dbus-1/services/org.freedesktop.FileManager1.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.gnome.seahorse.Application' in service file '/nix/store/dwi61bxyqhdsawnkyggv7khjqmc3h6mr-seahorse-47.0.1/share/dbus-1/services/org.gnome.seahorse.Application.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'ca.desrt.dconf' in service file '/nix/store/ihq30fff36xkgzfwfr1253qd8wmcl5bi-dconf-51.0/share/dbus-1/services/ca.desrt.dconf.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.impl.portal.PermissionStore' in service file '/nix/store/g772amlrasl9a9arynavhc18a88jzhgz-xdg-desktop-portal-1.22.1/share/dbus-1/services/org.freedesktop.impl.portal.PermissionStore.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.portal.Desktop' in service file '/nix/store/g772amlrasl9a9arynavhc18a88jzhgz-xdg-desktop-portal-1.22.1/share/dbus-1/services/org.freedesktop.portal.Desktop.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.portal.Documents' in service file '/nix/store/g772amlrasl9a9arynavhc18a88jzhgz-xdg-desktop-portal-1.22.1/share/dbus-1/services/org.freedesktop.portal.Documents.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.impl.portal.desktop.gtk' in service file '/nix/store/5mi25xndqwqgmqfqyqbgk1sxinhwi91y-xdg-desktop-portal-gtk-1.15.3/share/dbus-1/services/org.freedesktop.impl.portal.desktop.gtk.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.impl.portal.desktop.gnome' in service file '/nix/store/9sk9mjkqznzil0rxgbqw36l73ym140qv-xdg-desktop-portal-gnome-51.0/share/dbus-1/services/org.freedesktop.impl.portal.desktop.gnome.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.impl.portal.Secret' in service file '/nix/store/ii0yyvmzq1s5gcrzcjxhmm968wfk62l2-gnome-keyring-50.0/share/dbus-1/services/org.freedesktop.impl.portal.Secret.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.secrets' in service file '/nix/store/ii0yyvmzq1s5gcrzcjxhmm968wfk62l2-gnome-keyring-50.0/share/dbus-1/services/org.freedesktop.secrets.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.gnome.keyring' in service file '/nix/store/ii0yyvmzq1s5gcrzcjxhmm968wfk62l2-gnome-keyring-50.0/share/dbus-1/services/org.gnome.keyring.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.impl.portal.desktop.gtk' in service file '/nix/store/5mi25xndqwqgmqfqyqbgk1sxinhwi91y-xdg-desktop-portal-gtk-1.15.3/share/dbus-1/services/org.freedesktop.impl.portal.desktop.gtk.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.impl.portal.desktop.gnome' in service file '/nix/store/9sk9mjkqznzil0rxgbqw36l73ym140qv-xdg-desktop-portal-gnome-51.0/share/dbus-1/services/org.freedesktop.impl.portal.desktop.gnome.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.impl.portal.desktop.gtk' in service file '/nix/store/5mi25xndqwqgmqfqyqbgk1sxinhwi91y-xdg-desktop-portal-gtk-1.15.3/share/dbus-1/services/org.freedesktop.impl.portal.desktop.gtk.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.impl.portal.desktop.hyprland' in service file '/nix/store/ck20fm0qlhpjx71y6vb7jl0470dkdsqg-xdg-desktop-portal-hyprland-1.5.0/share/dbus-1/services/org.freedesktop.impl.portal.desktop.hyprland.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.impl.portal.desktop.gtk' in service file '/nix/store/5mi25xndqwqgmqfqyqbgk1sxinhwi91y-xdg-desktop-portal-gtk-1.15.3/share/dbus-1/services/org.freedesktop.impl.portal.desktop.gtk.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.impl.portal.desktop.wlr' in service file '/nix/store/zcl0rad31z38mf20dlda5pbxi48042wl-xdg-desktop-portal-wlr-0.9.0/share/dbus-1/services/org.freedesktop.impl.portal.desktop.wlr.service'
2026-12-21T01:23:11+03:00 thin login[2295]: gkr-pam: couldn't unlock the login keyring.
2026-12-21T01:26:54+03:00 thin kernel: Bluetooth: hci0: SCO packet for unknown connection handle 257
2026-12-21T02:21:16+03:00 thin bluetoothd[1333]: src/profile.c:ext_io_disconnected() Unable to get io data for Hands-Free Voice gateway: getpeername: Transport endpoint is not connected (107)
2026-12-21T07:54:59+03:00 thin bluetoothd[1333]: profiles/audio/bap.c:bap_adapter_probe() BAP requires ISO Socket which is not enabled
2026-12-21T07:54:59+03:00 thin bluetoothd[1333]: bap: Operation not supported (95)
2026-12-21T07:55:43+03:00 thin kernel: i915 0000:00:02.0: [drm] *ERROR* Atomic update failure on pipe A (start=76 end=77) time 3523 us, min 1073, max 1079, scanline start 915, end 15
2026-12-21T07:55:44+03:00 thin bluetoothd[1333]: profiles/audio/bap.c:bap_adapter_probe() BAP requires ISO Socket which is not enabled
2026-12-21T07:55:44+03:00 thin bluetoothd[1333]: bap: Operation not supported (95)
2026-12-21T08:55:52+03:00 thin bluetoothd[1333]: profiles/audio/bap.c:bap_adapter_probe() BAP requires ISO Socket which is not enabled
2026-12-21T08:55:52+03:00 thin bluetoothd[1333]: bap: Operation not supported (95)
2026-12-21T14:20:52+03:00 thin bluetoothd[1333]: src/profile.c:ext_io_disconnected() Unable to get io data for Hands-Free Voice gateway: getpeername: Transport endpoint is not connected (107)
2026-12-21T18:28:59+03:00 thin bluetoothd[1333]: src/profile.c:ext_io_disconnected() Unable to get io data for Hands-Free Voice gateway: getpeername: Transport endpoint is not connected (107)
2026-12-21T19:16:44+03:00 thin bluetoothd[1333]: profiles/audio/bap.c:bap_adapter_probe() BAP requires ISO Socket which is not enabled
2026-12-21T19:16:44+03:00 thin bluetoothd[1333]: bap: Operation not supported (95)
--- User Session Errors (last 37) ---
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.thumbnails.Cache1' in service file '/nix/store/4q1nlh8iqj9zxx624v126d4nrpl8wq2m-system-path/share/dbus-1/services/org.xfce.Tumbler.Cache1.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.thumbnails.Manager1' in service file '/nix/store/4q1nlh8iqj9zxx624v126d4nrpl8wq2m-system-path/share/dbus-1/services/org.xfce.Tumbler.Manager1.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.thumbnails.Thumbnailer1' in service file '/nix/store/4q1nlh8iqj9zxx624v126d4nrpl8wq2m-system-path/share/dbus-1/services/org.xfce.Tumbler.Thumbnailer1.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'us.kirkland.terminals.byobu' in service file '/nix/store/4q1nlh8iqj9zxx624v126d4nrpl8wq2m-system-path/share/dbus-1/services/us.kirkland.terminals.byobu.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.bluez.obex' in service file '/nix/store/px744qb7hdr3fijdxi199093z0igcqsm-bluez-5.87/share/dbus-1/services/org.bluez.obex.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.gtk.vfs.AfcVolumeMonitor' in service file '/nix/store/2ryz82hm2af50bkm9biih1skam97njky-gvfs-1.62.0/share/dbus-1/services/org.gtk.vfs.AfcVolumeMonitor.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.gtk.vfs.Daemon' in service file '/nix/store/2ryz82hm2af50bkm9biih1skam97njky-gvfs-1.62.0/share/dbus-1/services/org.gtk.vfs.Daemon.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.gtk.vfs.GPhoto2VolumeMonitor' in service file '/nix/store/2ryz82hm2af50bkm9biih1skam97njky-gvfs-1.62.0/share/dbus-1/services/org.gtk.vfs.GPhoto2VolumeMonitor.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.gtk.vfs.GoaVolumeMonitor' in service file '/nix/store/2ryz82hm2af50bkm9biih1skam97njky-gvfs-1.62.0/share/dbus-1/services/org.gtk.vfs.GoaVolumeMonitor.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.gtk.vfs.MTPVolumeMonitor' in service file '/nix/store/2ryz82hm2af50bkm9biih1skam97njky-gvfs-1.62.0/share/dbus-1/services/org.gtk.vfs.MTPVolumeMonitor.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.gtk.vfs.Metadata' in service file '/nix/store/2ryz82hm2af50bkm9biih1skam97njky-gvfs-1.62.0/share/dbus-1/services/org.gtk.vfs.Metadata.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.gtk.vfs.UDisks2VolumeMonitor' in service file '/nix/store/2ryz82hm2af50bkm9biih1skam97njky-gvfs-1.62.0/share/dbus-1/services/org.gtk.vfs.UDisks2VolumeMonitor.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.impl.portal.Secret' in service file '/nix/store/ii0yyvmzq1s5gcrzcjxhmm968wfk62l2-gnome-keyring-50.0/share/dbus-1/services/org.freedesktop.impl.portal.Secret.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.secrets' in service file '/nix/store/ii0yyvmzq1s5gcrzcjxhmm968wfk62l2-gnome-keyring-50.0/share/dbus-1/services/org.freedesktop.secrets.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.gnome.keyring' in service file '/nix/store/ii0yyvmzq1s5gcrzcjxhmm968wfk62l2-gnome-keyring-50.0/share/dbus-1/services/org.gnome.keyring.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.flatpak.Authenticator.Oci' in service file '/nix/store/4al68hzx9cjln5s9wd2n9pj87z0lsr5n-flatpak-1.18.6/share/dbus-1/services/org.flatpak.Authenticator.Oci.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.Flatpak' in service file '/nix/store/4al68hzx9cjln5s9wd2n9pj87z0lsr5n-flatpak-1.18.6/share/dbus-1/services/org.freedesktop.Flatpak.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.portal.Flatpak' in service file '/nix/store/4al68hzx9cjln5s9wd2n9pj87z0lsr5n-flatpak-1.18.6/share/dbus-1/services/org.freedesktop.portal.Flatpak.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.blueman.Applet' in service file '/nix/store/6r5fsankr4inv2fl725gjx140ncmrm8g-blueman-2.4.6/share/dbus-1/services/org.blueman.Applet.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.blueman.Manager' in service file '/nix/store/6r5fsankr4inv2fl725gjx140ncmrm8g-blueman-2.4.6/share/dbus-1/services/org.blueman.Manager.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.FileManager1' in service file '/nix/store/lmc6xaa467b7nb4r3sk8cwp92za3px9s-nautilus-51.1/share/dbus-1/services/org.freedesktop.FileManager1.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.gnome.seahorse.Application' in service file '/nix/store/dwi61bxyqhdsawnkyggv7khjqmc3h6mr-seahorse-47.0.1/share/dbus-1/services/org.gnome.seahorse.Application.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'ca.desrt.dconf' in service file '/nix/store/ihq30fff36xkgzfwfr1253qd8wmcl5bi-dconf-51.0/share/dbus-1/services/ca.desrt.dconf.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.impl.portal.PermissionStore' in service file '/nix/store/g772amlrasl9a9arynavhc18a88jzhgz-xdg-desktop-portal-1.22.1/share/dbus-1/services/org.freedesktop.impl.portal.PermissionStore.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.portal.Desktop' in service file '/nix/store/g772amlrasl9a9arynavhc18a88jzhgz-xdg-desktop-portal-1.22.1/share/dbus-1/services/org.freedesktop.portal.Desktop.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.portal.Documents' in service file '/nix/store/g772amlrasl9a9arynavhc18a88jzhgz-xdg-desktop-portal-1.22.1/share/dbus-1/services/org.freedesktop.portal.Documents.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.impl.portal.desktop.gtk' in service file '/nix/store/5mi25xndqwqgmqfqyqbgk1sxinhwi91y-xdg-desktop-portal-gtk-1.15.3/share/dbus-1/services/org.freedesktop.impl.portal.desktop.gtk.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.impl.portal.desktop.gnome' in service file '/nix/store/9sk9mjkqznzil0rxgbqw36l73ym140qv-xdg-desktop-portal-gnome-51.0/share/dbus-1/services/org.freedesktop.impl.portal.desktop.gnome.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.impl.portal.Secret' in service file '/nix/store/ii0yyvmzq1s5gcrzcjxhmm968wfk62l2-gnome-keyring-50.0/share/dbus-1/services/org.freedesktop.impl.portal.Secret.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.secrets' in service file '/nix/store/ii0yyvmzq1s5gcrzcjxhmm968wfk62l2-gnome-keyring-50.0/share/dbus-1/services/org.freedesktop.secrets.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.gnome.keyring' in service file '/nix/store/ii0yyvmzq1s5gcrzcjxhmm968wfk62l2-gnome-keyring-50.0/share/dbus-1/services/org.gnome.keyring.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.impl.portal.desktop.gtk' in service file '/nix/store/5mi25xndqwqgmqfqyqbgk1sxinhwi91y-xdg-desktop-portal-gtk-1.15.3/share/dbus-1/services/org.freedesktop.impl.portal.desktop.gtk.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.impl.portal.desktop.gnome' in service file '/nix/store/9sk9mjkqznzil0rxgbqw36l73ym140qv-xdg-desktop-portal-gnome-51.0/share/dbus-1/services/org.freedesktop.impl.portal.desktop.gnome.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.impl.portal.desktop.gtk' in service file '/nix/store/5mi25xndqwqgmqfqyqbgk1sxinhwi91y-xdg-desktop-portal-gtk-1.15.3/share/dbus-1/services/org.freedesktop.impl.portal.desktop.gtk.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.impl.portal.desktop.hyprland' in service file '/nix/store/ck20fm0qlhpjx71y6vb7jl0470dkdsqg-xdg-desktop-portal-hyprland-1.5.0/share/dbus-1/services/org.freedesktop.impl.portal.desktop.hyprland.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.impl.portal.desktop.gtk' in service file '/nix/store/5mi25xndqwqgmqfqyqbgk1sxinhwi91y-xdg-desktop-portal-gtk-1.15.3/share/dbus-1/services/org.freedesktop.impl.portal.desktop.gtk.service'
2026-12-21T01:22:58+03:00 thin dbus-broker-launch[1844]: Ignoring duplicate name 'org.freedesktop.impl.portal.desktop.wlr' in service file '/nix/store/zcl0rad31z38mf20dlda5pbxi48042wl-xdg-desktop-portal-wlr-0.9.0/share/dbus-1/services/org.freedesktop.impl.portal.desktop.wlr.service'
```

## 8. Local AI Stack & Tool Versions
```text
Active env: LLAMA_MODEL=/home/user/.local/share/llama-models/gemma-3-4b-it-Q4_K_M.gguf
Models dir:
   2,4G /home/user/.local/share/llama-models/gemma-3-4b-it-Q4_K_M.gguf
   2,4G /home/user/.local/share/llama-models/Phi-4-mini-instruct-Q4_K_M.gguf
   2,0G /home/user/.local/share/llama-models/qwen2.5-coder-3b-instruct-q4_k_m.gguf
   4,4G /home/user/.local/share/llama-models/qwen2.5-coder-7b-instruct-q4_k_m.gguf
   2,4G /home/user/.local/share/llama-models/Qwen3-4B-Q4_K_M.gguf
   4,7G /home/user/.local/share/llama-models/Qwen3-8B-Q4_K_M.gguf
llama-server health: offline
Versions: nix (Lix, like Nix) 2.95.4
System type: x86_64-linux
Additional system types: i686-linux, x86_64-v1-linux, x86_64-v2-linux, x86_64-v3-linux
Features: gc, signed-caches
System configuration file: /etc/nix/nix.conf
User configuration files: /home/user/.config/nix/nix.conf:/etc/xdg/nix/nix.conf:/home/user/.local/share/flatpak/exports/etc/xdg/nix/nix.conf:/var/lib/flatpak/exports/etc/xdg/nix/nix.conf:/home/user/.nix-profile/etc/xdg/nix/nix.conf:/nix/profile/etc/xdg/nix/nix.conf:/home/user/.local/state/nix/profile/etc/xdg/nix/nix.conf:/etc/profiles/per-user/user/etc/xdg/nix/nix.conf:/nix/var/nix/profiles/default/etc/xdg/nix/nix.conf:/run/current-system/sw/etc/xdg/nix/nix.conf
Store directory: /nix/store
State directory: /nix/var/nix
Data directory: /nix/store/ii0lk8zs0fglgj2vmv3g0yl0cvmay6a6-lix-2.95.4/share | sway version 1.12 | NVIM v0.12.7
```

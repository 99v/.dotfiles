# Runtime System Snapshot (`thin`)

> Generated on demand via `sys-snap` (log depth: 37 lines). Contains live hardware, compositor, network, and service telemetry.

## 1. Host, Kernel & NixOS Generation
```text
Host:       thin
Timestamp:  2026-12-21T22:03:59+03:00
Kernel:     7.3.8
Uptime:     20:41
Cmdline:    initrd=\EFI\nixos\w28jfbgs1s2gy2glmrkd1zbansihw087-initrd-linux-7.3.8-initrd.efi init=/nix/store/dfb16xbgnwai728fl1xq4v8p9fn129wq-nixos-system-thin-27.05.20261206.f13cc22/init i915.enable_fbc=1 i915.enable_psr=1 thinkpad_acpi.fan_control=1 transparent_hugepage=madvise root=fstab loglevel=4 lsm=landlock,yama,bpf
Current:    /nix/store/p74azgmcwhx6spjasmpnpr1bjannr0rb-nixos-system-thin-27.05.20261206.f13cc22
Repo HEAD:  4097b22 (refactor)
Repo dirty: 2 uncommitted file(s)
--- Recent Generations ---
2026-12-20 22:10 /nix/var/nix/profiles/system-1164-link -> /nix/store/dfb16xbgnwai728fl1xq4v8p9fn129wq-nixos-system-thin-27.05.20261206.f13cc22
2026-12-21 21:16 /nix/var/nix/profiles/system-1165-link -> /nix/store/yll2xn4dq3pm4mlxf640lwjmxphgkn27-nixos-system-thin-27.05.20261206.f13cc22
2026-12-21 22:01 /nix/var/nix/profiles/system-1166-link -> /nix/store/p74azgmcwhx6spjasmpnpr1bjannr0rb-nixos-system-thin-27.05.20261206.f13cc22
```

## 2. Power, Thermals, CPU & Fan
```text
ACPI Profile: balanced
TLP Last Pwr: 0 0 (0=AC, 1=BAT)
BAT0: Not charging | 81% | 0.00 W | cycles: 246 | thresholds: 72-82%
--- ThinkPad Thermal & Fan ---
temperatures:	52 -128 0 0 40 0 0 0
status:		disabled
speed:		0
level:		0
commands:	level <level> (<level> is 0-7, auto, disengaged, full-speed)
commands:	enable, disable
commands:	watchdog <timeout> (<timeout> is 0 (off), 1-120 (seconds))
--- CPU Frequency & Governor ---
Governor: powersave | EPP: balance_power | Freq: min=1.90G avg=1.90G max=1.90G (8 threads)
```

## 3. Memory, ZRAM, Disk & Top Processes
```text
               total        used        free      shared  buff/cache   available
Mem:            15Gi       6,3Gi       3,8Gi       1,0Gi       6,4Gi       9,1Gi
Swap:           23Gi       1,2Gi        22Gi
--- ZRAM ---
NAME       ALGORITHM DISKSIZE DATA  COMPR  TOTAL STREAMS MOUNTPOINT
/dev/zram0 zstd          7,7G 1,1G 249,9M 268,7M         [SWAP]
--- Disk ---
Filesystem      Size  Used Avail Use% Mounted on
/dev/sda2       233G  200G   22G  91% /
/dev/sda1      1022M   58M  965M   6% /boot
--- Top 8 RSS ---
PID       %CPU        RSS  COMMAND
96090    32.0%  1271.4 MiB  chrome
37041     2.0%   641.8 MiB  firefox
95081     4.8%   505.4 MiB  chrome
764076   11.8%   452.2 MiB  chrome
745717    1.6%   404.0 MiB  chrome
794025    0.6%   381.0 MiB  Isolated Web Co
422501    1.1%   364.4 MiB  Isolated Web Co
39250     1.4%   357.4 MiB  Isolated Web Co
--- Top 8 CPU ---
PID       %CPU        RSS  COMMAND
922463   63.4%   312.1 MiB  mpv
96090    32.0%  1271.4 MiB  chrome
764076   11.8%   452.2 MiB  chrome
957316   11.1%     4.4 MiB  bash
956598    8.2%   110.2 MiB  .kitty-wrapped
95131     7.9%   212.1 MiB  chrome
760788    7.2%   131.8 MiB  .qbittorrent-wr
956658    5.7%     9.1 MiB  zsh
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
i915                 5177344  76
kvm_intel             450560  0
thinkpad_acpi         204800  0
zram                   81920  1
```

## 5. Audio (PipeWire & LEDs)
```text
Sink:   Volume: 1.05
Source: Volume: 1.00
LEDs: mute=0 micmute=0 power=supported
MPD socket: inactive | service: inactive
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
sys  nftables             active
user thinkpad-daemon      active
user llama-server         inactive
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
2026-12-21T01:22:57+03:00 thin bluetoothd[1333]: profiles/audio/bap.c:bap_adapter_probe() BAP requires ISO Socket which is not enabled
2026-12-21T01:22:57+03:00 thin bluetoothd[1333]: bap: Operation not supported (95)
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
Versions: nix (Lix, like Nix) 2.95.4 | sway version 1.12 | NVIM v0.12.7
```

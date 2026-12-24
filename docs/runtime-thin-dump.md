# Runtime System Snapshot (`thin`)

> Generated on demand via `sys-snap` (log depth: 38 lines). Contains live hardware, compositor, network, and service telemetry.

## 1. Host, Kernel & NixOS Generation
```text
Host:       thin
Timestamp:  2026-12-24T14:01:29+03:00
Kernel:     7.3.8
Uptime:     1 day 18:36
Cmdline:    initrd=\EFI\nixos\w28jfbgs1s2gy2glmrkd1zbansihw087-initrd-linux-7.3.8-initrd.efi init=/nix/store/jcri9y0pf2lpf0yf82bwm0q9d7w21343-nixos-system-thin-27.05.20261206.f13cc22/init i915.enable_fbc=1 i915.enable_psr=1 thinkpad_acpi.fan_control=1 transparent_hugepage=madvise root=fstab loglevel=4 lsm=landlock,yama,bpf
Current:    /nix/store/fxagqzhy2bfgkacfkg7zhzh52y9vgkkx-nixos-system-thin-27.05.20261206.f13cc22
Repo HEAD:  f840f2d (refactor)
Repo dirty: 4 uncommitted file(s)
--- Recent Generations ---
2026-12-23 22:16 /nix/var/nix/profiles/system-1187-link -> /nix/store/mvf2k22vmrfqknimi8mimvdjw29qc2q7-nixos-system-thin-27.05.20261206.f13cc22
2026-12-24 00:30 /nix/var/nix/profiles/system-1188-link -> /nix/store/kimnpvfdn1p908zfp6zq690ff1zfizrk-nixos-system-thin-27.05.20261206.f13cc22
2026-12-24 00:39 /nix/var/nix/profiles/system-1189-link -> /nix/store/fxagqzhy2bfgkacfkg7zhzh52y9vgkkx-nixos-system-thin-27.05.20261206.f13cc22
```

## 2. Power, Thermals, CPU & Fan
```text
ACPI Profile: balanced
TLP Last Pwr: 0 0 (0=AC, 1=BAT)
BAT0: Not charging | 82% | 0.00 W | cycles: 247 | thresholds: 72-82%
--- ThinkPad Thermal & Fan ---
temperatures:	52 -128 0 0 39 0 0 0
status:		disabled
speed:		0
level:		0
commands:	level <level> (<level> is 0-7, auto, disengaged, full-speed)
commands:	enable, disable
commands:	watchdog <timeout> (<timeout> is 0 (off), 1-120 (seconds))
--- CPU Frequency & Governor ---
Governor: powersave | EPP: balance_power | Freq: min=1.30G avg=1.30G max=1.30G (8 threads)
```

## 3. Memory, ZRAM, Disk & Top Processes
```text
               total        used        free      shared  buff/cache   available
Mem:            15Gi       9,6Gi       3,0Gi       1,3Gi       3,8Gi       5,8Gi
Swap:           23Gi       3,0Gi        20Gi
--- ZRAM ---
NAME       ALGORITHM DISKSIZE DATA  COMPR  TOTAL STREAMS MOUNTPOINT
/dev/zram0 zstd          7,7G 2,8G 693,9M 713,9M         [SWAP]
--- Disk ---
Filesystem      Size  Used Avail Use% Mounted on
/dev/sda2       233G  190G   32G  86% /
/dev/sda1      1022M   59M  964M   6% /boot
--- Top 8 RSS ---
PID       %CPU        RSS  COMMAND
2119288  20.2%   999.3 MiB  Isolated Web Co
794195   23.8%   935.0 MiB  chrome
1504536   3.5%   681.2 MiB  Isolated Web Co
841431    7.9%   626.7 MiB  firefox
808823    1.2%   566.5 MiB  chrome
2080926  10.7%   561.7 MiB  .Telegram-wrapp
2105876  25.8%   553.4 MiB  chrome
842259    0.2%   496.7 MiB  Isolated Web Co
--- Top 8 CPU ---
PID       %CPU        RSS  COMMAND
2105876  25.8%   553.4 MiB  chrome
794195   23.8%   935.0 MiB  chrome
2119288  20.2%   999.3 MiB  Isolated Web Co
2080926  10.7%   561.7 MiB  .Telegram-wrapp
841431    7.9%   626.7 MiB  firefox
2097192   7.2%   444.8 MiB  chrome
793270    7.0%   201.3 MiB  chrome
2309790   6.5%   249.0 MiB  chrome
```

## 4. Wayland, Outputs, Input Devices & GPU
```text
Desktop: sway | Wayland: wayland-1
--- Outputs ---
eDP-1: active=true 1920x1080@60.033Hz scale=1.0
--- Keyboards & Input Paths ---
0:0:Soundcore_Space_Q45_(AVRCP) | layout=English (US)
1:1:kanata | layout=English (US)
6058:20564:ThinkPad_Extra_Buttons | layout=English (US)
1:1:AT_Translated_Set_2_keyboard | layout=English (US)
0:3:Sleep_Button | layout=English (US)
0:1:Power_Button | layout=English (US)
0:6:Video_Bus | layout=English (US)
0:0:HDA_Intel_PCH_Headphone | layout=English (US)
lrwxrwxrwx 1 root root 9 дек 22 19:25 /dev/input/by-path/platform-i8042-serio-0-event-kbd -> ../event0
--- Loaded Key Modules ---
i915                 5177344  105
kvm_intel             450560  0
thinkpad_acpi         204800  0
zram                   81920  1
```

## 5. Audio (PipeWire & LEDs)
```text
Sink:   Volume: 1.15
Source: Volume: 1.00
LEDs: mute=0 micmute=0 power=supported
MPD socket: inactive | service: inactive
```

## 6. Network, DNS & Listening Ports
```text
lo               UNKNOWN        127.0.0.1/8 ::1/128 
enp0s31f6        DOWN           
wlan0            UP             192.168.1.176/24 metric 300 fe80::da3b:bfff:fe84:caba/64 
tun0             UNKNOWN        10.9.100.24/24 fe80::ab8d:1810:3f91:5d2/64 
--- Default Route ---
default via 192.168.1.1 dev wlan0 proto dhcp src 192.168.1.176 metric 300 
--- Resolved DNS ---
Global
           Protocols: +LLMNR +mDNS -DNSOverTLS DNSSEC=allow-downgrade/supported
  Current DNS Server: 9.9.9.9
         DNS Servers: 1.1.1.1 9.9.9.9
Fallback DNS Servers: 1.1.1.1 9.9.9.9
Link 2 (enp0s31f6)
    Current Scopes: none
         Protocols: -DefaultRoute +LLMNR -mDNS -DNSOverTLS
                    DNSSEC=allow-downgrade/supported
Link 4 (wlan0)
    Current Scopes: LLMNR/IPv4 LLMNR/IPv6
         Protocols: -DefaultRoute +LLMNR -mDNS -DNSOverTLS
                    DNSSEC=allow-downgrade/supported
Link 7 (tun0)
    Current Scopes: LLMNR/IPv4 LLMNR/IPv6 mDNS/IPv4 mDNS/IPv6
         Protocols: -DefaultRoute +LLMNR +mDNS -DNSOverTLS
                    DNSSEC=allow-downgrade/supported
--- Listening Sockets ---
Netid State  Recv-Q Send-Q Local Address:Port  Peer Address:PortProcess
udp   UNCONN 0      0        224.0.0.251:5353       0.0.0.0:*    users:(("chrome",pid=793201,fd=235))
udp   UNCONN 0      0        224.0.0.251:5353       0.0.0.0:*    users:(("chrome",pid=793201,fd=179))
udp   UNCONN 0      0        224.0.0.251:5353       0.0.0.0:*    users:(("chrome",pid=793271,fd=272))
udp   UNCONN 0      0        224.0.0.251:5353       0.0.0.0:*    users:(("chrome",pid=793271,fd=259))
udp   UNCONN 0      0        224.0.0.251:5353       0.0.0.0:*    users:(("chrome",pid=793271,fd=54))
udp   UNCONN 0      0        224.0.0.251:5353       0.0.0.0:*    users:(("chrome",pid=793271,fd=41))
udp   UNCONN 0      0            0.0.0.0:5353       0.0.0.0:*   
udp   UNCONN 0      0            0.0.0.0:5355       0.0.0.0:*   
udp   UNCONN 0      0         127.0.0.54:53         0.0.0.0:*   
udp   UNCONN 0      0      127.0.0.53%lo:53         0.0.0.0:*   
udp   UNCONN 0      0            0.0.0.0:45973      0.0.0.0:*   
udp   UNCONN 0      0               [::]:5353          [::]:*   
udp   UNCONN 0      0               [::]:5355          [::]:*   
tcp   LISTEN 0      4096         0.0.0.0:5355       0.0.0.0:*   
tcp   LISTEN 0      4096   127.0.0.53%lo:53         0.0.0.0:*   
tcp   LISTEN 0      4096      127.0.0.54:53         0.0.0.0:*   
tcp   LISTEN 0      128          0.0.0.0:22         0.0.0.0:*   
tcp   LISTEN 0      5                  *:6600             *:*   
tcp   LISTEN 0      4096            [::]:5355          [::]:*   
tcp   LISTEN 0      128             [::]:22            [::]:*   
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
--- Kernel Errors (last 38) ---
2026-12-22T19:25:06+03:00 thin kernel: x86/cpu: SGX disabled or unsupported by BIOS.
2026-12-22T19:25:06+03:00 thin kernel: ACPI BIOS Error (bug): Failure creating named object [\_SB.PCI0.RP07.BRST], AE_ALREADY_EXISTS (20260408/dswload2-326)
2026-12-22T19:25:06+03:00 thin kernel: ACPI Error: AE_ALREADY_EXISTS, During name lookup/catalog (20260408/psobject-220)
2026-12-22T19:25:06+03:00 thin kernel: ACPI BIOS Error (bug): Failure creating named object [\_SB.PCI0.RP07.RSTX], AE_ALREADY_EXISTS (20260408/dswload2-326)
2026-12-22T19:25:06+03:00 thin kernel: ACPI Error: AE_ALREADY_EXISTS, During name lookup/catalog (20260408/psobject-220)
2026-12-22T19:25:06+03:00 thin kernel: ACPI BIOS Error (bug): Failure creating named object [\_SB.PCI0.RP07.RSTG], AE_ALREADY_EXISTS (20260408/dswload2-326)
2026-12-22T19:25:06+03:00 thin kernel: ACPI Error: AE_ALREADY_EXISTS, During name lookup/catalog (20260408/psobject-220)
2026-12-22T19:25:06+03:00 thin kernel: ACPI BIOS Error (bug): Failure creating named object [\_SB.PCI0.RP07.PXSX.L850], AE_ALREADY_EXISTS (20260408/dswload2-326)
2026-12-22T19:25:06+03:00 thin kernel: ACPI Error: AE_ALREADY_EXISTS, During name lookup/catalog (20260408/psobject-220)
2026-12-22T19:25:06+03:00 thin kernel: ACPI BIOS Error (bug): Failure creating named object [\_SB.PCI0.RP07.PXSX._RST], AE_ALREADY_EXISTS (20260408/dswload2-326)
2026-12-22T19:25:06+03:00 thin kernel: ACPI Error: AE_ALREADY_EXISTS, During name lookup/catalog (20260408/psobject-220)
2026-12-22T19:25:12+03:00 thin kernel: iwlwifi 0000:00:14.3: BIOS contains WGDS but no WRDS
2026-12-22T19:35:03+03:00 thin kernel: Bluetooth: hci0: SCO packet for unknown connection handle 257
2026-12-22T19:53:28+03:00 thin kernel: Bluetooth: hci0: SCO packet for unknown connection handle 257
2026-12-22T20:56:01+03:00 thin kernel: Bluetooth: hci0: SCO packet for unknown connection handle 257
2026-12-23T00:53:47+03:00 thin kernel: Bluetooth: hci0: corrupted SCO packet
--- System Errors (last 38) ---
2026-12-24T11:35:20+03:00 thin (udev-worker)[2252036]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001b, and key code 224: Invalid argument
2026-12-24T11:35:20+03:00 thin (udev-worker)[2252036]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001d, and key code 372: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90010, and key code 248: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90011, and key code 148: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90012, and key code 152: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90013, and key code 236: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90014, and key code 238: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90015, and key code 212: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90016, and key code 227: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90017, and key code 530: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90019, and key code 205: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001a, and key code 225: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001b, and key code 224: Invalid argument
2026-12-24T11:35:38+03:00 thin (udev-worker)[2252355]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001d, and key code 372: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90010, and key code 248: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90011, and key code 148: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90012, and key code 152: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90013, and key code 236: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90014, and key code 238: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90015, and key code 212: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90016, and key code 227: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90017, and key code 530: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90019, and key code 205: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001a, and key code 225: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001b, and key code 224: Invalid argument
2026-12-24T11:35:44+03:00 thin (udev-worker)[2252465]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001d, and key code 372: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90010, and key code 248: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90011, and key code 148: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90012, and key code 152: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90013, and key code 236: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90014, and key code 238: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90015, and key code 212: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90016, and key code 227: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90017, and key code 530: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x90019, and key code 205: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001a, and key code 225: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001b, and key code 224: Invalid argument
2026-12-24T13:21:13+03:00 thin (udev-worker)[2373669]: event15: Failed to call EVIOCSKEYCODE with scan code 0x9001d, and key code 372: Invalid argument
--- User Session Errors (last 38) ---
                                                         Module .flameshot-wrapped without build-id.
                                                         Stack trace of thread 384731:
                                                         #0  0x00007d4a7aca18ac __pthread_kill_implementation (libc.so.6 + 0xa18ac)
                                                         #1  0x00007d4a7ac428be raise (libc.so.6 + 0x428be)
                                                         #2  0x00007d4a7ac2943f abort (libc.so.6 + 0x2943f)
                                                         #3  0x00007d4a7b4d34e0 _Z6qAbortv (libQt6Core.so.6 + 0xd34e0)
                                                         #4  0x00007d4a7b5354b9 _ZL10qt_message9QtMsgTypeRK18QMessageLogContextPKcP13__va_list_tag (libQt6Core.so.6 + 0x1354b9)
                                                         #5  0x00007d4a7b4d5331 _ZNK14QMessageLogger5fatalEPKcz (libQt6Core.so.6 + 0xd5331)
                                                         #6  0x00007d4a7be1483c _ZL13init_platformRK7QStringS1_S1_RiPPc (libQt6Gui.so.6 + 0x21483c)
                                                         #7  0x00007d4a7be177cc _ZN22QGuiApplicationPrivate25createPlatformIntegrationEv (libQt6Gui.so.6 + 0x2177cc)
                                                         #8  0x00007d4a7be18430 _ZN22QGuiApplicationPrivate21createEventDispatcherEv (libQt6Gui.so.6 + 0x218430)
                                                         #9  0x00007d4a7b5d83cd _ZN23QCoreApplicationPrivate4initEv (libQt6Core.so.6 + 0x1d83cd)
                                                         #10 0x00007d4a7be1c706 _ZN22QGuiApplicationPrivate4initEv (libQt6Gui.so.6 + 0x21c706)
                                                         #11 0x00007d4a7cdb3f95 _ZN19QApplicationPrivate4initEv (libQt6Widgets.so.6 + 0x1b3f95)
                                                         #12 0x00005631c5ff73c6 main (.flameshot-wrapped + 0x7f3c6)
                                                         #13 0x00007d4a7ac2b391 __libc_start_call_main (libc.so.6 + 0x2b391)
                                                         #14 0x00007d4a7ac2b4a8 __libc_start_main@@GLIBC_2.34 (libc.so.6 + 0x2b4a8)
                                                         #15 0x00005631c5ff9d75 _start (.flameshot-wrapped + 0x81d75)
                                                         
                                                         Stack trace of thread 384736:
                                                         #0  0x00007d4a7aca8472 __syscall_cancel_arch (libc.so.6 + 0xa8472)
                                                         #1  0x00007d4a7ad1c067 ppoll (libc.so.6 + 0x11c067)
                                                         #2  0x00007d4a7a8cc156 g_main_context_iterate_unlocked.isra.0 (libglib-2.0.so.0 + 0x6a156)
                                                         #3  0x00007d4a7a8cc99f g_main_context_iteration (libglib-2.0.so.0 + 0x6a99f)
                                                         #4  0x00007d4a7b96375d _ZN20QEventDispatcherGlib13processEventsE6QFlagsIN10QEventLoop17ProcessEventsFlagEE (libQt6Core.so.6 + 0x56375d)
                                                         #5  0x00007d4a7b5ded6b _ZN10QEventLoop4execE6QFlagsINS_17ProcessEventsFlagEE (libQt6Core.so.6 + 0x1ded6b)
                                                         #6  0x00007d4a7b71cce3 _ZN7QThread4execEv (libQt6Core.so.6 + 0x31cce3)
                                                         #7  0x00007d4a7cb57fd4 _ZN22QDBusConnectionManager3runEv (libQt6DBus.so.6 + 0x47fd4)
                                                         #8  0x00007d4a7b7ddd40 _ZN14QThreadPrivate5startEPv (libQt6Core.so.6 + 0x3ddd40)
                                                         #9  0x00007d4a7ac9f751 start_thread (libc.so.6 + 0x9f751)
                                                         #10 0x00007d4a7ad2ba4c __clone3 (libc.so.6 + 0x12ba4c)
                                                         ELF object binary architecture: AMD x86-64
2026-12-23T09:10:10+03:00 thin sudo[804102]: pam_unix(sudo:auth): conversation failed
2026-12-23T09:10:10+03:00 thin sudo[804102]: pam_unix(sudo:auth): auth could not identify password for [user]
2026-12-23T09:52:44+03:00 thin systemd[1304]: Failed to start Music Player Daemon.
2026-12-23T09:55:29+03:00 thin systemd[1304]: Failed to start Music Player Daemon.
2026-12-24T01:42:10+03:00 thin sudo[1948562]: pam_unix(sudo:auth): conversation failed
2026-12-24T01:42:10+03:00 thin sudo[1948562]: pam_unix(sudo:auth): auth could not identify password for [user]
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

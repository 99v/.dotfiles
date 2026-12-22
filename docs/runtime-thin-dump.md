# Runtime System Snapshot (`thin`)

> Generated on demand via `sys-snap` (log depth: 37 lines). Contains live hardware, compositor, network, and service telemetry.

## 1. Host, Kernel & NixOS Generation
```text
Host:       thin
Timestamp:  2026-12-23T01:26:53+03:00
Kernel:     7.3.8
Uptime:     6:01
Cmdline:    initrd=\EFI\nixos\w28jfbgs1s2gy2glmrkd1zbansihw087-initrd-linux-7.3.8-initrd.efi init=/nix/store/jcri9y0pf2lpf0yf82bwm0q9d7w21343-nixos-system-thin-27.05.20261206.f13cc22/init i915.enable_fbc=1 i915.enable_psr=1 thinkpad_acpi.fan_control=1 transparent_hugepage=madvise root=fstab loglevel=4 lsm=landlock,yama,bpf
Current:    /nix/store/7kard2z5wnk2z0dc8qrgx8j35niwb58j-nixos-system-thin-27.05.20261206.f13cc22
Repo HEAD:  b398f75 (refactor)
Repo dirty: 2 uncommitted file(s)
--- Recent Generations ---
2026-12-23 00:32 /nix/var/nix/profiles/system-1183-link -> /nix/store/hwy1ik29x423j2i6rqrilqpbmzlhq16w-nixos-system-thin-27.05.20261206.f13cc22
2026-12-23 00:45 /nix/var/nix/profiles/system-1184-link -> /nix/store/kycp4jzb0incm91lxz710vh45cprjv49-nixos-system-thin-27.05.20261206.f13cc22
2026-12-23 00:49 /nix/var/nix/profiles/system-1185-link -> /nix/store/7kard2z5wnk2z0dc8qrgx8j35niwb58j-nixos-system-thin-27.05.20261206.f13cc22
```

## 2. Power, Thermals, CPU & Fan
```text
ACPI Profile: balanced
TLP Last Pwr: 0 0 (0=AC, 1=BAT)
BAT0: Not charging | 82% | 0.00 W | cycles: 247 | thresholds: 72-82%
--- ThinkPad Thermal & Fan ---
temperatures:	56 -128 0 0 42 0 0 -128
status:		disabled
speed:		0
level:		0
commands:	level <level> (<level> is 0-7, auto, disengaged, full-speed)
commands:	enable, disable
commands:	watchdog <timeout> (<timeout> is 0 (off), 1-120 (seconds))
--- CPU Frequency & Governor ---
Governor: powersave | EPP: balance_power | Freq: min=0.80G avg=0.80G max=0.80G (8 threads)
```

## 3. Memory, ZRAM, Disk & Top Processes
```text
               total        used        free      shared  buff/cache   available
Mem:            15Gi       4,6Gi       5,9Gi       909Mi       4,9Gi        10Gi
Swap:           23Gi          0B        23Gi
--- ZRAM ---
NAME       ALGORITHM DISKSIZE DATA COMPR TOTAL STREAMS MOUNTPOINT
/dev/zram0 zstd          7,7G   4K   64B   20K         [SWAP]
--- Disk ---
Filesystem      Size  Used Avail Use% Mounted on
/dev/sda2       233G  189G   33G  86% /
/dev/sda1      1022M   59M  964M   6% /boot
--- Top 8 RSS ---
PID       %CPU        RSS  COMMAND
3502     10.3%   899.9 MiB  Isolated Web Co
3084      5.1%   888.9 MiB  Isolated Web Co
2644     17.3%   829.9 MiB  firefox
176318   13.2%   751.5 MiB  Isolated Web Co
540749   10.5%   557.3 MiB  Isolated Web Co
3901      0.0%   330.4 MiB  Isolated Web Co
556423   10.4%   295.6 MiB  Isolated Web Co
2986      0.2%   237.8 MiB  Privileged Cont
--- Top 8 CPU ---
PID       %CPU        RSS  COMMAND
567898  200.0%     3.9 MiB  ps
2644     17.3%   829.9 MiB  firefox
176318   13.2%   751.5 MiB  Isolated Web Co
2950     12.7%   176.8 MiB  RDD Process
567828   11.1%     4.2 MiB  bash
540749   10.5%   557.3 MiB  Isolated Web Co
556423   10.4%   295.6 MiB  Isolated Web Co
3502     10.3%   899.9 MiB  Isolated Web Co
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
i915                 5177344  44
kvm_intel             450560  0
thinkpad_acpi         204800  0
zram                   81920  1
```

## 5. Audio (PipeWire & LEDs)
```text
Sink:   Volume: 1.20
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
--- Listening Sockets ---
Netid State  Recv-Q Send-Q Local Address:Port Peer Address:PortProcess
udp   UNCONN 0      0            0.0.0.0:5353      0.0.0.0:*   
udp   UNCONN 0      0            0.0.0.0:5355      0.0.0.0:*   
udp   UNCONN 0      0         127.0.0.54:53        0.0.0.0:*   
udp   UNCONN 0      0      127.0.0.53%lo:53        0.0.0.0:*   
udp   UNCONN 0      0               [::]:5353         [::]:*   
udp   UNCONN 0      0               [::]:5355         [::]:*   
tcp   LISTEN 0      4096         0.0.0.0:5355      0.0.0.0:*   
tcp   LISTEN 0      4096   127.0.0.53%lo:53        0.0.0.0:*   
tcp   LISTEN 0      4096      127.0.0.54:53        0.0.0.0:*   
tcp   LISTEN 0      128          0.0.0.0:22        0.0.0.0:*   
tcp   LISTEN 0      5                  *:6600            *:*   
tcp   LISTEN 0      4096            [::]:5355         [::]:*   
tcp   LISTEN 0      128             [::]:22           [::]:*   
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
--- System Errors (last 37) ---
                                                         Module libkdsingleapplication-qt6.so.1.2 without build-id.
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
2026-12-23T00:01:31+03:00 thin bluetoothd[1190]: src/profile.c:ext_io_disconnected() Unable to get io data for Hands-Free Voice gateway: getpeername: Transport endpoint is not connected (107)
2026-12-23T00:53:17+03:00 thin login[524238]: gkr-pam: couldn't unlock the login keyring.
2026-12-23T00:53:47+03:00 thin kernel: Bluetooth: hci0: corrupted SCO packet
2026-12-23T00:53:48+03:00 thin login[525184]: gkr-pam: couldn't unlock the login keyring.
--- User Session Errors (last 37) ---
                                                         Module libgcc_s.so.1 without build-id.
                                                         Module libstdc++.so.6 without build-id.
                                                         Module libOpenGL.so.0 without build-id.
                                                         Module libGLX.so.0 without build-id.
                                                         Module libkdsingleapplication-qt6.so.1.2 without build-id.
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

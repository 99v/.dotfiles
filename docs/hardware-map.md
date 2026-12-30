# Hardware Map (`thin` & `fat`)

## 1. Host Comparison Matrix

| Subsystem | `thin` (ThinkPad X390) | `fat` (ThinkPad P14s Gen 5 AMD) |
| :--- | :--- | :--- |
| **CPU / GPU** | Intel (`i915`, `undervolt` -70mV) | AMD Ryzen 7 PRO 8840HS / Radeon 780M (`amd_pstate=active`) |
| **Keyboard (`kanata`)** | `nixos/hosts/thin/kanata.kbd` (`platform-i8042-serio-0-event-kbd` `[ПРОВЕРИТЬ]`) | `nixos/hosts/fat/kanata.kbd` (`platform-i8042-serio-0-event-kbd` `[ПРОВЕРИТЬ]`) |
| **TrackPoint** | Elan + `trackpoint-smooth.service` (`uinput`, 240Hz) | `[ПРОВЕРИТЬ]` (libinput flat profile, `serio*` sensitivity/speed 250) |
| **Display Output** | `eDP-1` `[ПРОВЕРИТЬ]` | `eDP-1` `[ПРОВЕРИТЬ]` (`amdgpu.sg_display=0`) |
| **Power / RAPL** | `/sys/class/powercap/intel-rapl:0` `[ПРОВЕРИТЬ]` | AMD energy counters / `BAT0` (`watts-step.sh`) `[ПРОВЕРИТЬ]` |
| **Thunderbolt P2P** | `thunderbolt0` -> `10.100.0.2/30` (MTU `65520`) | `thunderbolt0` -> `10.100.0.1/30` (MTU `65520`) |
| **Local LLM** | `Qwen2.5-Coder-7B-Q4_K_M` (`4` threads, `-c 8192`) | `Qwen2.5-Coder-14B-Q4_K_M` (`8` threads, `-c 16384`) |

## 2. Shared ThinkPad ACPI & LEDs (`common-laptop.nix`)
- **Thermal Sensor:** `/proc/acpi/ibm/thermal` (`services.thinkfan`)
- **Power LED:** `/proc/acpi/ibm/led` (`0 off` on boot; synced with RU layout & low battery via `thinkpad-daemon.go`)
- **Mute LEDs:** `/sys/class/leds/platform::micmute/brightness`, `/sys/class/leds/platform::mute/brightness` (group `users`, mode `0664`)
- **Battery Thresholds (TLP):** `START_CHARGE_THRESH_BAT0 = 72`, `STOP_CHARGE_THRESH_BAT0 = 82`

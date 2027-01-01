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

## 3. Аппаратные инварианты `fat` (P14s Gen 5 AMD)
- **Теплопакет и защита от EC STAPM (`nixos/hosts/fat/default.nix`):**
  - В режиме `performance` без ограничения тонкое шасси уходит в мгновенное отключение по перегреву (~54 Вт), а на батарее/пороге EC зажимает пакет в 16–24 Вт.
  - Рабочий профиль `gamemode`: переключение `platform_profile` -> `performance` через `pkexec` (авторизовано в `security.polkit.extraConfig`, `NoNewPrivileges = false` для `gamemoded.service`), без ручного оверрайда лимитов (~28–35 Вт под управлением штатного ACPI DYTC).
  - **КРИТИЧЕСКИЙ ЗАПРЕТ (`ryzen_smu` / циклы `ryzenadj`):** на P14s Gen 5 AMD **нельзя** использовать `ryzen_smu` и фоновые циклы `ryzenadj` поверх активного ACPI `DYTC` — одновременная запись в регистры SMU вызывает `AE_AML_LOOP_TIMEOUT` в `\_SB.PCI0.LPC0.EC0.HKEY.DYTC` и зависание `amdgpu` (`SMU: No response` / `GPU Recovery Failed: -62`) с чёрным экраном.
  - **D-Bus / Steam (`services.upower.enable = true`):** обязателен на ноутбуке — без `org.freedesktop.UPower` на шине D-Bus современные сборки `steamwebhelper` падают с `SEGV` при опросе батареи (при этом `upower` полностью совместим с `tlp`).
  - В `services.tlp.settings` намеренно **не заданы** `PLATFORM_PROFILE_ON_AC/BAT`, чтобы TLP не сбрасывал `performance` в `balanced` при достижении порога заряда 80%.
- **Охлаждение (`thinkfan`):** ранняя кривая `[0 0 50] .. [7 76 32767]` удерживает ~70–72 °C под 3D-нагрузкой.
- **GPU (`Radeon 780M`):** `power_dpm_force_performance_level` оставлен в `auto` (принудительный `high` отбирает весь общий бюджет PPT у ядер CPU и роняет их частоту до 1.3 GHz).

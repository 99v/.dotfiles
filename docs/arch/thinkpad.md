# ThinkPad Hardware, Power & LED Daemon

## Power & Thermals (`nixos/hosts/common-laptop.nix` + `{thin,fat}/default.nix`)
- **TLP:** Battery charge thresholds `72%`–`82%`; `CPU_BOOST_ON_BAT = 0`, `CPU_MAX_PERF_ON_BAT = 80`, `PCIE_ASPM_ON_BAT = "powersupersave"`.
- **Undervolt (`services.undervolt`):** `coreOffset = -70`, `uncoreOffset = -70`, `gpuOffset = -35`, `p1 = 20W (28s)`, `p2 = 30W (2.0s)`, thermal trip point `temp = 85` °C.
- **Cooling (`services.thinkfan`):** Custom fan curve reading `/proc/acpi/ibm/thermal` (`0` up to 58°C, max `7` above 74°C).
- **Memory & OOM (`boot.nix`):** `zramSwap` (zstd, 50%, priority 100) + 16GB `/var/lib/swapfile`, `vm.swappiness = 150`. `earlyoom` kills heavy compilers/nix-daemon before Sway/terminals.

## Power Button LED Daemon (`nixos/hosts/scripts/thinkpad-led-daemon.py`)
- `/proc/acpi/ibm/led` permissions set to `0664 root:users` via `tmpfiles` and restored on resume by `thinkpad-led-resume.service`.
- User systemd service `thinkpad-led-daemon` listens to Sway IPC (`i3ipc` `INPUT` events):
  - **Russian layout active:** LED `0 on`.
  - **US layout active:** LED `0 off`.
  - **Battery < 15% (Discharging):** pulses `0 blink` for 1.5s every 15s.
  - **`SIGUSR1`:** forces immediate layout resync (used by `ai.nix` and `CodeCompanion` after LLM streaming finishes).

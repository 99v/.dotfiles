# Desktop, Audio, Keyboard & Labs

## Wayland & Compositors (`nixos/modules/desktop/wayland.nix`)
- Primary compositor: `Sway` (plus `Niri` and `Hyprland` available), `WLR_DRM_NO_ATOMIC = "1"`.
- Portals: `xdg-desktop-portal-wlr` + `gtk` + `gnome`.
- Lid switch ignored (`HandleLidSwitch = "ignore"`) for external display / clamshell workflows.

## Audio (`nixos/modules/desktop/audio.nix`)
- `PipeWire` (48kHz base, 44.1/48/88.2/96kHz allowed) + `rtkit`.
- `MPD` socket-activated (`mpd.socket`), configured for bit-perfect ALSA output (`hw:CARD=NANO,DEV=0`, DoP enabled) + FIFO visualizer feed (`/tmp/mpd.fifo`).

## Keyboard Remapping (`nixos/modules/programs/kanata/` & `nixos/hosts/{thin,fat}/kanata.kbd`)
- `kanata` intercepts `mySystem.kanata.device` (default `/dev/input/by-path/platform-i8042-serio-0-event-kbd`) with `CPUSchedulingPolicy = "idle"` and per-host `mySystem.kanata.configFile`.
- `CapsLock` -> tap `Esc`, hold `extra` layer (Vim navigation `hjkl`, `e` toggles `numpad` layer).
- `Space` -> tap `Space`, hold `Super` (`lmet`); `'` -> tap `'`, hold `RCtrl`.
- `LMet` -> toggles `disabled` layer (raw passthrough for gaming/VMs).

## Host Config Overlays & Gaming (`config/hosts/` & `fat`)
- User configs in `config/` are symlinked to `~/.config/` via `system.userActivationScripts.linkDotfiles`, with host-specific overrides layered from `config/hosts/<hostname>/` (e.g., `sway/outputs`).
- Host `fat` enables `programs.steam` (with `gamescopeSession`, `remotePlay`, `localNetworkGameTransfers`) and `programs.gamemode`.

## Optional Feature Flags (`mySystem.*`)
- `mySystem.virtualization.enable` (`virtualization.nix`): socket-activated `libvirtd` + `virt-manager`, rootless `podman` (dockerCompat, cgroupfs), `distrobox`, `quickemu`.
- `mySystem.netLab.enable` (`net-lab.nix`): `gns3-server` + `ubridge` + `vpcs` + `dynamips`, `wireshark`, `termshark`, `trippy`, `iperf3`. Untrusted lab interfaces (`br*`, `tap*`, `veth*`, `virbr*`) are unmanaged by `networkd` and trusted in `nftables`.

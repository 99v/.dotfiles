# TODO
## Niri (параллельно со Sway)
- [ ] Доработать `config/niri/config.kdl` (Tokyo Night фокус-кольцо, `prefer-no-csd`, бинды под скролл-тайлинг: `Mod+C` center-column, `Mod+J/K` window-or-workspace, `Mod+O` overview, нативные скриншоты `Print`, правила окон и `switch-events` для крышки).
- [ ] Разделить окружение Sway и Niri при параллельной работе в рамках одной user-сессии:
  - Изолированные инстансы `waybar` (без взаимного `pkill`), стили `#workspaces button.urgent` в `style.css`.
  - Защита от дублей `clipse -listen` и `swaync`.
  - Синхронизация `WAYLAND_DISPLAY` и перезапуск `polkit-gnome-authentication-agent-1` + `xdg-desktop-portal` при переключении активного TTY.
- [ ] Добавить поддержку `NIRI_SOCKET` (`niri msg -j keyboard-layouts`) в `nixos/modules/hardware/thinkpad-daemon.go` для индикации русской раскладки светодиодом кнопки питания.

## Kanata
- [ ] Добавить переключение TTY1–TTY4 по удержанию `Space + F1..F4` (без необходимости зажимать `Fn` на ThinkPad: перехват `f1..f4` и мультимедиа-кодов `mute`, `vold`, `volu`, `f20` через `fork` с `release-key` + `devices = [ ]` для объединения `AT Translated Set 2` и `ThinkPad Extra Buttons`).

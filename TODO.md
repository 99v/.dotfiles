
## Waybar & Desktop HUD
- [ ] **Общий центральный HUD по горячей клавише (`waybar-widgets hud`)**
  - Добавить подкоманду `hud` в `nixos/modules/desktop/scripts/waybar-widgets.go`, собирающую все карточки (`CPU`, `MEM`, `DISK`, `BAT`, `NET`, `AUDIO`, `SYS`) в единую сетку 2×3.
  - Запускать в плавающем окне `foot` по центру экрана (обновление `1s`, закрытие по `Esc`/`q` или повторному нажатию хоткея).
  - Привязать к свободной комбинации в `config/sway/config` (например, `Mod+i`).

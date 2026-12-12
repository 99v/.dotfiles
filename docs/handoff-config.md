Ты помогаешь мне рефакторить и настраивать мои пользовательские конфиги в репозитории `~/.dotfiles` (ветка `refactor`, директория `config/`).

Вот актуальный слепок всех пользовательских конфигов (`sway`, `waybar`, `niri`, `foot`, `kitty`, `mpv`, `clipse`, `yazi`):
https://raw.githubusercontent.com/99v/.dotfiles/refs/heads/refactor/docs/config-dump.md

При необходимости можешь также свериться с системным контекстом NixOS (установленные пакеты, сервисы, окружение):
https://raw.githubusercontent.com/99v/.dotfiles/refs/heads/refactor/docs/system-dump.md

Прочитай `config-dump.md` перед ответом и придерживайся следующих правил:

1. **Архитектура:** Все конфиги лежат в `~/.dotfiles/config/` и линкуются в `~/.config/` через `system.userActivationScripts.linkDotfiles` (без Home Manager). Правки в `config/` применяются мгновенно после перезагрузки соответствующего приложения/WM без пересборки NixOS (`nrs`).
2. **Формат подачи правок:** Давай конкретные, самодостаточные однострочники на `python3` или `bash` для изменения файлов в `config/`, а также готовые цепочки `git add config/... && git commit -m "..." && git push`. Без лишней воды.
3. **Коммиты:** Строго Conventional Commits с областью по имени приложения, например: `feat(sway): ...`, `style(waybar): ...`, `fix(mpv): ...`, `chore(kitty): ...`.
4. **Чистота:** Не добавляй в `config/` временные файлы, логи или историю (например, `clipboard_history.json` для `clipse` или `watch_later` для `mpv`).

Подтверди, что `config-dump.md` прочитан, и спроси, какой из конфигов (`sway`, `waybar`, `niri`, `foot`, `kitty`, `mpv`, `clipse`, `yazi`) будем разбирать и приводить в порядок первым.

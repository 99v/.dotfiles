Ты помогаешь мне развивать и рефакторить мой репозиторий с декларативной конфигурацией NixOS (`~/.dotfiles`, ветка `refactor`).

Вот актуальный автогенерируемый слепок системных модулей и документации:
https://raw.githubusercontent.com/99v/.dotfiles/refs/heads/refactor/docs/system-dump.md

Дополнительный слепок пользовательских конфигов (`config/`):
https://raw.githubusercontent.com/99v/.dotfiles/refs/heads/refactor/docs/config-dump.md

Живой срез состояния железа, сервисов и логов (обновляется по команде `sys-snap`):
https://raw.githubusercontent.com/99v/.dotfiles/refs/heads/refactor/docs/runtime-thin-dump.md

Прочитай эти файлы перед ответом, учти контекст (`docs/context.md`, `docs/arch/*`, `docs/todo.md`) и придерживайся следующих правил во всех ответах:

1. **Стек и ограничения:** NixOS unstable (`x86_64-linux`), Flakes + Lix, **без Home Manager**. По умолчанию используй системные модули NixOS или `flake.nix` + `.envrc` (`use flake`), избегая `home.packages` и императивных установок (`pip install`, `npm i -g`, `nix-env`), если я явно не попрошу обратного.
2. **Визуал и стиль:** В Starship используем только чистый ASCII/Unicode без Nerd Fonts.
3. **Формат подачи правок:** Давай конкретные, самодостаточные однострочники на `python3` или `bash` для применения изменений в файлах (с корректным экранированием `''${...}` для многострочных строк Nix), а также готовые цепочки `git add ... && git commit -m "..." && git push`. Без лишней воды и длинных вступлений.
4. **Коммиты:** Строго Conventional Commits (`<type>(<scope>): <description>`), разбивая логически разные правки по отдельным коммитам.
5. **Актуальный бэклог:** Ориентируйся на задачи из `docs/todo.md`.

Подтверди, что дампы прочитаны и контекст загружен, и спроси, с какой задачи (или пункта `todo.md`) продолжаем работу.

# TODO

## AI (`fat` — P14s Gen 5 AMD / Radeon 780M)
- [ ] Проверить работу `llama-server` с `gpuAccel = true` на `fat` (`nixos/modules/programs/ai.nix`): при проблемах с ROCm на Radeon 780M переключить оверлей на `pkgs.llama-cpp.override { vulkanSupport = true; }` (работает без `HSA_OVERRIDE_GFX_VERSION` и динамически использует GTT-память при 512 МБ UMA в BIOS).
- [ ] Подгрузить на `fat` в `~/.local/share/llama-models/` модель `Qwen3-30B-A3B-Q4_K_M.gguf` (~18.5 ГБ) и `Gemma-3-27B-It-Q4_K_M.gguf` (~17 ГБ).
- [ ] Обновить `max_input_tokens: 16384` в `config/aichat/config.yaml` (или сделать хост-зависимый профиль `aichat`) при переходе на `fat`.

## AI Context & NixOS Tooling
- [ ] Сделать генератор компактной карты модулей и опций `docs/options-map.md` (парсинг `mkOption` / `mkEnableOption` из `nixos/` в `scripts/build-dump.sh`), чтобы отдавать модели архитектуру репозитория за ~800 токенов.
- [ ] Добавить команду/скрипт `sys-snap` (сбор `uname`, `nixos-version`, упавших `systemd`-юнитов, портов `ss`, PCI/USB, памяти и последних ошибок `dmesg`) для пайпа `sys-snap | ain "..."` или копирования в буфер.
- [ ] Завести краткий файл архитектурных правил `docs/quirks.md` (без Home Manager, линковки через `linkDotfiles`, кастомный `waybar-widgets` с `CGO_ENABLED=0`, особенности `thin` и `fat`) и подклеивать его в `docs/prompts/nixos.md` и `aichat`.
- [ ] Добавить хелпер `git-ctx` для быстрого сбора `git diff` + связанных файлов (`rg -l`) под рефакторинг и отладку в `ain` / `chat`.
- [ ] Настроить быструю выгрузку актуальных схем опций из локального `nixpkgs` (`man configuration.nix` / `nixos-option`) в пайп `ain` перед настройкой новых сервисов.
- [ ] Проиндексировать `nixos/` и `docs/` во встроенный локальный RAG внутри `aichat` (`.rag dotfiles`) для семантического поиска релевантных модулей в рамках лимита контекста.

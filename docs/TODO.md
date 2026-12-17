# TODO

## AI (`fat` — P14s Gen 5 AMD / Radeon 780M)
- [ ] Проверить работу `llama-server` с `gpuAccel = true` на `fat` (`nixos/modules/programs/ai.nix`): при проблемах с ROCm на Radeon 780M переключить оверлей на `pkgs.llama-cpp.override { vulkanSupport = true; }` (работает без `HSA_OVERRIDE_GFX_VERSION` и динамически использует GTT-память при 512 МБ UMA в BIOS).
- [ ] Подгрузить на `fat` в `~/.local/share/llama-models/` модель `Qwen3-30B-A3B-Q4_K_M.gguf` (~18.5 ГБ) и `Gemma-3-27B-It-Q4_K_M.gguf` (~17 ГБ).
- [ ] Обновить `max_input_tokens: 16384` в `config/aichat/config.yaml` (или сделать хост-зависимый профиль `aichat`) при переходе на `fat`.

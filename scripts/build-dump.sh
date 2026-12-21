#!/usr/bin/env bash
set -euo pipefail

SYS_OUT="docs/system-dump.md"
CFG_OUT="docs/config-dump.md"
mkdir -p "$(dirname "$SYS_OUT")"

dump_files() {
  while IFS= read -r file; do
    [ -f "$file" ] || continue
    base="${file##*/}"
    ext="${base##*.}"
    [ "$ext" = "$base" ] && ext="text"
    if [ "$file" = "docs/todo.md" ]; then
      echo "## \`$file\` (BACKLOG ONLY — NOT IMPLEMENTED)"
    else
      echo "## \`$file\`"
    fi
    echo "\`\`\`$ext"
    cat "$file"
    echo ""
    echo "\`\`\`"
    echo ""
  done
}

# 1. Системный дамп (всё кроме config/, flake.lock и самих дампов)
{
  echo "# System Configuration Dump"
  echo ""
  echo "> Auto-generated on commit. Contains NixOS modules, scripts, cheats, and docs."
  echo ""
  echo "## Repository Tree"
  echo '```text'
  git ls-files | sort
  echo '```'
  echo ""

  echo "## Commit History (all branches)"
  echo '```text'
  git log --all --oneline --graph --decorate
  echo '```'
  echo ""

  git ls-files | grep -Ev '(^|/)flake\.lock$|^docs/(system|config|runtime)-dump\.md$|^config/|^docs/wallpaper/|^nixos/modules/desktop/scripts/pulsar_wallpaper\.go$' | sort | dump_files
} > "$SYS_OUT"

# 2. Дамп пользовательских конфигов (волько config/)
{
  echo "# User Configs Dump (\`config/\`)"
  echo ""
  echo "> Auto-generated on commit. Contains tracked dotfiles from \`config/\`."
  echo ""
  echo "## Config Tree"
  echo '```text'
  git ls-files config/ | sort
  echo '```'
  echo ""

  git ls-files config/ | grep -Ev '^config/mpv/scripts/osd_clock\.lua$' | sort | dump_files
} > "$CFG_OUT"

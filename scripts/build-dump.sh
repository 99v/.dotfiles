#!/usr/bin/env bash
set -euo pipefail

OUT="docs/system-dump.md"
mkdir -p "$(dirname "$OUT")"

{
  echo "# System Configuration Dump"
  echo ""
  echo "> Auto-generated on commit. Contains tracked repository files."
  echo ""
  echo "## Repository Tree"
  echo '```text'
  git ls-files | sort
  echo '```'
  echo ""

  git ls-files | grep -Ev '(^|/)flake\.lock$|^docs/system-dump\.md$' | sort | while IFS= read -r file; do
    [ -f "$file" ] || continue
    ext="${file##*.}"
    [ "$ext" = "$file" ] && ext="text"
    echo "## \`$file\`"
    echo "\`\`\`$ext"
    cat "$file"
    echo ""
    echo "\`\`\`"
    echo ""
  done
} > "$OUT"

#!/usr/bin/env python3
from pathlib import Path
import re
import subprocess

def replace_marker(file_path: Path, marker: str, new_body: str) -> None:
    if not file_path.exists():
        return
    text = file_path.read_text()
    pattern = re.compile(rf"(<!-- AUTO:{marker} -->\n).*?(<!-- /AUTO:{marker} -->)", re.DOTALL)
    updated, count = pattern.subn(rf"\1{new_body}\n\2", text, count=1)
    if count == 1 and updated != text:
        file_path.write_text(updated)

# 1. Собираем актуальное дерево из git ls-files
files = subprocess.check_output(["git", "ls-files"], text=True).splitlines()
files = sorted(files)

tree_lines = [".dotfiles/"]
dirs_seen = set()
for f in files:
    parts = f.split("/")
    for i in range(1, len(parts)):
        d = "/".join(parts[:i])
        if d not in dirs_seen:
            dirs_seen.add(d)
            indent = "│   " * (i - 1)
            tree_lines.append(f"{indent}├── {parts[i-1]}/")
    indent = "│   " * (len(parts) - 1)
    tree_lines.append(f"{indent}└── {parts[-1]}")

tree_block = (
    "<details>\n"
    "<summary><b>Полное дерево файлов репозитория (нажмите, чтобы развернуть)</b></summary>\n\n"
    "```text\n" + "\n".join(tree_lines) + "\n```\n\n"
    "</details>"
)
replace_marker(Path("README.md"), "TREE", tree_block)

# 2. Парсим алиасы из zsh.nix и ai.nix
alias_lines = []
for src in [Path("nixos/modules/programs/shell/zsh.nix"), Path("nixos/modules/programs/ai.nix")]:
    if not src.exists():
        continue
    content = src.read_text()
    # Nix shellAliases: name = "cmd";
    for m in re.finditer(r'^\s+([a-zA-Z0-9_-]+)\s*=\s*"([^"]+)";', content, re.MULTILINE):
        if m.group(1) in {"lg", "ls", "ll", "lt", "cat", "gs", "gd", "gp", "gl", "nrs", "nrb", "ssh"}:
            alias_lines.append(f"- `{m.group(1)}` -> `{m.group(2)}`")
    # Zsh aliases: alias name='cmd'
    for m in re.finditer(r"^\s+alias\s+([a-zA-Z0-9_-]+)='([^']+)'", content, re.MULTILINE):
        alias_lines.append(f"- `{m.group(1)}` -> `{m.group(2)}`")

alias_lines.append("- `watts` -> live RAPL power draw monitor (`viddy` + `watts-step.sh`)")
alias_lines.append("- `ai-on` / `ai-off` -> start/stop user `llama-server`")
replace_marker(Path("docs/context.md"), "ALIASES", "\n".join(alias_lines))

# 3. Сканируем опции mySystem.*
opt_lines = []
for nix_file in sorted(Path("nixos").rglob("*.nix")):
    txt = nix_file.read_text()
    for m in re.finditer(r"options\.(mySystem\.[a-zA-Z0-9_.]+)", txt):
        opt_lines.append(f"- `{m.group(1)}` (`{nix_file}`)")

if opt_lines:
    replace_marker(Path("docs/context.md"), "OPTIONS", "\n".join(sorted(set(opt_lines))))

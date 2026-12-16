#!/bin/sh
# `todo` komutunu ~/.local/bin altına kurar (zaten PATH'te).
set -e
dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
mkdir -p "$HOME/.local/bin"
ln -sf "$dir/todo" "$HOME/.local/bin/todo"
chmod +x "$dir/todo" "$dir/todo.py"
echo "Kuruldu: ~/.local/bin/todo -> $dir/todo"
echo "Artık her yerden:  todo   (TUI)  ·  todo add ...  ·  todo list"

#!/bin/sh
# `todo` komutunu ~/.local/bin altına kurar.
# Kullanım: ./install.sh
set -e

fail() {
    echo "Hata: $1" >&2
    exit 1
}

# 1) Python 3.10+ var mı?
command -v python3 >/dev/null 2>&1 || fail "python3 bulunamadı. Önce Python 3.10+ kurmalısın."
python3 -c 'import sys; sys.exit(0 if sys.version_info >= (3, 10) else 1)' \
    || fail "Python 3.10+ gerekli (sende: $(python3 --version 2>&1))."

# 2) curses modülü var mı? (Linux'ta genelde hazırdır; yoksa ncurses gerekir)
python3 -c 'import curses' 2>/dev/null \
    || fail "curses modülü yok. Fedora/RHEL: sudo dnf install python3-curses · Debian/Ubuntu: sudo apt install python3-curses"

# 3) Symlink'i kur
dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
mkdir -p "$HOME/.local/bin"
chmod +x "$dir/todo" "$dir/todo.py"
ln -sf "$dir/todo" "$HOME/.local/bin/todo"
echo "Kuruldu: ~/.local/bin/todo -> $dir/todo"

# 4) ~/.local/bin PATH'te değilse uyar (komut bulunamazsa sebebi budur)
case ":$PATH:" in
    *":$HOME/.local/bin:"*) ;;
    *)
        echo ""
        echo "UYARI: ~/.local/bin, PATH'inde değil. Şunu shell ayarına ekleyip terminali yeniden aç:"
        echo '  echo '\''export PATH="$HOME/.local/bin:$PATH"'\'' >> ~/.bashrc   # bash için'
        echo '  echo '\''export PATH="$HOME/.local/bin:$PATH"'\'' >> ~/.zshrc    # zsh için'
        ;;
esac

echo ""
echo "Hazır. Artık her yerden çalıştırabilirsin:"
echo "  todo            (arayüz)"
echo "  todo list"
echo "  todo add \"Süt al\""

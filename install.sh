#!/bin/sh
# todo'yu derleyip ~/.local/bin/todo olarak kurar.
# Kullanım: ./install.sh
#
# Go SADECE burada, derleme sırasında gerekir. Kurulumdan sonra
# `todo` tek başına çalışan bir binary'dir; Go'ya da Python'a da gerek yoktur.
set -e

fail() {
    echo "Hata: $1" >&2
    exit 1
}

dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
cd "$dir"

# 1) Go var mı? (derlemek için şart)
if ! command -v go >/dev/null 2>&1; then
    fail "go bulunamadı. Derlemek için Go gerekli (çalıştırmak için değil):
  Fedora/RHEL:    sudo dnf install golang
  Debian/Ubuntu:  sudo apt install golang-go
  macOS:          brew install go
  veya:           https://go.dev/dl"
fi
echo "Go: $(go version)"

# 2) Derle
echo "Derleniyor..."
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o todo ./cmd/todo
echo "Binary: ./todo ($(du -h ./todo | cut -f1))"

# 3) ~/.local/bin altına kur (varsa eski symlink'in üstüne yazma, önce kaldır)
mkdir -p "$HOME/.local/bin"
rm -f "$HOME/.local/bin/todo"
cp ./todo "$HOME/.local/bin/todo"
chmod +x "$HOME/.local/bin/todo"
echo "Kuruldu: ~/.local/bin/todo"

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

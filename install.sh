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

# 3b) Masaüstü başlatıcı (görev çubuğu/dock simgesi) — tüm terminallerde çalışır
cp ./todo-launch "$HOME/.local/bin/todo-launch"
chmod +x "$HOME/.local/bin/todo-launch"
mkdir -p "$HOME/.local/share/applications" "$HOME/.local/share/icons/hicolor/scalable/apps"
cp ./assets/todo.svg "$HOME/.local/share/icons/hicolor/scalable/apps/todo.svg"
# PNG boyutları + index.theme (yoksa oluştur) — ikonun temada bulunması için şart
for sz in 48 128 256; do
    mkdir -p "$HOME/.local/share/icons/hicolor/${sz}x${sz}/apps"
    cp "./assets/todo-${sz}.png" "$HOME/.local/share/icons/hicolor/${sz}x${sz}/apps/todo.png"
done
if [ ! -f "$HOME/.local/share/icons/hicolor/index.theme" ]; then
    cp ./assets/hicolor/index.theme "$HOME/.local/share/icons/hicolor/index.theme"
fi
cat > "$HOME/.local/share/applications/todo.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=todo
GenericName=Todo List
Comment=Neovim tarzı terminal görev yöneticisi
Exec=$HOME/.local/bin/todo-launch
Icon=$HOME/.local/share/icons/hicolor/128x128/apps/todo.png
Terminal=false
Categories=Utility;
Keywords=todo;tasks;planner;görev;
StartupWMClass=todo
StartupNotify=true
EOF
if command -v gtk-update-icon-cache >/dev/null 2>&1; then
    gtk-update-icon-cache -f -t "$HOME/.local/share/icons/hicolor" >/dev/null 2>&1 || true
fi
# Masaüstüne de simge koy (varsa)
desk_dir=$(xdg-user-dir DESKTOP 2>/dev/null || true)
if [ -n "$desk_dir" ] && [ -d "$desk_dir" ]; then
    cp "$HOME/.local/share/applications/todo.desktop" "$desk_dir/todo.desktop"
    chmod +x "$desk_dir/todo.desktop"
fi
echo "Masaüstü simgesi kuruldu: uygulamalar menüsünden todo'yu dock'a/görev çubuğuna sabitleyebilirsin"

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

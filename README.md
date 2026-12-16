# todo — Terminal Todo Listesi

Neovim tarzı klavye kısayollarına sahip, hafif ve temiz bir terminal todo uygulaması.
**Go** ile yazıldı, dış bağımlılığı yoktur; kurulumdan sonra `todo` tek başına çalışan bir binary'dir.

Arayüz, **LazyVim**'den ilhamla tasarlandı: `todo` yazınca önce dashboard açılış ekranı gelir,
Enter'a basınca tam ekran editör (buffer sekmeleri, sol panel, statusline) açılır; her iş popup ile yapılır.

```text
   ████████╗ ██████╗ ██████╗  ██████╗
   ╚══██╔══╝██╔══██╗██╔══██╗██╔═══╝
      ██║   ██████╔╝██████╔╝██║
      ██║   ██╔══██╗██╔══██╗██║
      ██║   ██████╔╝██████╔╝╚██████╗
      ╚═╝   ╚═════╝ ╚═════╝  ╚═════╝

      Neovim tarzı terminal görev yöneticisi
      ✓ 3 aktif   ■ 1 bitti   ● 4 toplam

  › Görevleri aç                              Enter
    Yeni görev ekle                               i
    Komut paleti                                  :
    Ara                                           /
    Which-key kısayolları                         w
    Yardım                                        ?
    Çıkış                                         q
```

## Özellikler

- **Neovim tarzı kısayollar:** `j/k`, `gg/G`, `5j` gibi sayı önekleri, `dd`, `u`, `/` arama…
- **Komut satırı:** `todo add`, `todo list`, `todo done`, `todo rm`…
- **Öncelikler:** yok → `↓` düşük → `*` orta → `!` yüksek
- **Filtreler:** Tümü / Aktif / Bitti
- **LazyVim tarzı arayüz:** Tokyonight teması, dashboard açılış ekranı, sol panel (Neo-tree gibi),
  buffer sekmeleri, lualine tarzı statusline
- **Popup'lar:** Yeni görev/düzenleme, silme onayı, yardım, which-key ve Teleskop tarzı komut paleti (`:`)
- **Bildirimler:** İşlem sonuçları sağ altta snacks-notifier tarzı bildirim olarak belirir
- **Tek binary:** Python, Node vb. çalıştığı ortamda gerekmez. Veriler JSON olarak yerel dosyada saklanır.
  Terminalin truecolor destekliyorsa 24-bit renk, yoksa 256-renk paleti kullanılır.

## Gereksinimler

- **Linux veya macOS terminali**
- **Go — sadece derlemek için.** Programı yazıp binary hâline getirmek için gerekir;
  kurulumdan sonra `todo`'yu çalıştırmak için Go'ya (ve başka hiçbir şeye) gerek yoktur.

Go kurulu mu kontrolü:

```sh
go version    # örn. go version go1.26.11 linux/amd64
```

Go yoksa dağıtımının paket yöneticisiyle kur:

```sh
# Fedora/RHEL
sudo dnf install golang
# Debian/Ubuntu
sudo apt install golang-go
# macOS (Homebrew)
brew install go
```

veya <https://go.dev/dl> adresinden indirebilirsin.

## Kurulum

### 1. Repoyu indir

```sh
git clone https://github.com/akamusti/todo.git
cd todo
```

### 2. Kurulum betiğini çalıştır

```sh
./install.sh
```

Bu betik şunu yapar:

- Go'nun kurulu olduğunu kontrol eder (yoksa ne yapacağını söyler),
- Projeyi derler (`go build`, ~3MB'lık tek binary),
- Binary'yi `~/.local/bin/todo` yoluna kurar,
- `~/.local/bin` klasörünün `PATH`'inde olup olmadığını kontrol eder.

Beklenen çıktı:

```text
Go: go version go1.26.11 linux/amd64
Derleniyor...
Binary: ./todo (3.3M)
Kuruldu: ~/.local/bin/todo

Hazır. Artık her yerden çalıştırabilirsin:
  todo            (arayüz)
  todo list
  todo add "Süt al"
```

### 3. Kurulumu doğrula

Yeni bir terminal açıp şunu yaz:

```sh
which todo        # /home/kullanici/.local/bin/todo yazması lazım
todo --help       # komut listesini gösterir
todo list         # ilk çalıştırmada örnek görevlerle gelir
```

### 4. Kullanmaya başla

```sh
todo add "Süt al"     # ilk görevini ekle
todo list
todo                  # arayüzü aç
```

Bitti. Bundan sonra hangi klasörde olursan ol, `todo` yazman yeterli.

### Elle derleyip kurulum (install.sh kullanmak istemezsen)

```sh
go build -o todo .                    # ./todo binary'sini derle
mkdir -p ~/.local/bin
cp ./todo ~/.local/bin/todo           # PATH'e kur
chmod +x ~/.local/bin/todo
```

### Kurulum yapmadan denemek istersen

İndirdiğin klasörün içindeyken derlenmiş binary'yi doğrudan çalıştırabilirsin:

```sh
go build -o todo .
./todo                # arayüz
./todo list           # liste
./todo add "Süt al"
```

## Komutlar

| Komut | Açıklama |
|---|---|
| `todo` | Arayüzü aç (TUI) |
| `todo add "metin"` | Görev ekle. Tırnaksız da olur: `todo add Süt al` |
| `todo add -p 3 "metin"` | Öncelikli ekle: `1` düşük · `2` orta · `3` yüksek |
| `todo list` | Tüm görevleri listele |
| `todo list active` | Sadece aktif görevler |
| `todo list done` | Sadece biten görevler |
| `todo done 2` | Görevi bitir (`todo list` çıktısındaki numara) |
| `todo done 1 3` | Birden fazla görevi bitir |
| `todo undone 2` | Bitmiş görevi geri al |
| `todo edit 2 "Yeni metin"` | Görevi düzenle |
| `todo rm 2` | Görevi sil |
| `todo clear-done` | Bitmiş tüm görevleri temizle |
| `todo --help` | Yardım |

Numaralar `todo list` çıktısındaki sıradır:

```text
$ todo list
1. [ ] * Neovim kısayollarını dene: j / k / gg / G
2. [✓]   Süt al
$ todo done 1
Bitti [1]: Neovim kısayollarını dene: j / k / gg / G
```

## Arayüz (TUI) — LazyVim Tarzı

`todo` (`nvim` yazmış gibi) tam ekran bir editör açar:

- **Dashboard:** Açılışta logo, görev istatistiği ve menü gelir. `j/k` ile seç, `Enter` ile aç.
  `i` yeni görev, `:` komut paleti, `q` çıkış. Dashboard'a geri dönmek için paletten
  **"Başlangıç ekranı (dashboard)"** komutunu seç.
- **Buffer sekmeleri (üstte):** Filtreler `Tümü / Aktif / Bitti` sekmeleri olarak görünür; `Tab` ile değişir.
- **Sol panel (Neo-tree tarzı):** Filtreler ve sayaçları, ilerleme çubuğu, öncelik açıklamaları, istatistikler.
- **Winbar:** Açık dosyanın adı (`todos.json`) ve arama durumu üstte gösterilir.
- **Statusline (altta, lualine tarzı):** Mod göstergesi (NORMAL mavi / INSERT yeşil / COMMAND sarı /
  SEARCH sarı), dosya adı, filtre, yüzde, `Ln` satır numarası ve saat.
- **Komut satırı:** Son mesaj / bekleyen tuşlar (`d`, `5j`…) statusline'ın üstünde yazılır.
- **Popup pencereler (snacks tarzı):** Yeni görev/düzenleme ortada yüzen pencereyle sorulur;
  silme onayı (`dd` → `[y] Evet / [n] Hayır`), yardım (`?`) ve arama da popup açar.
- **Which-key (`w`):** Kısayolları gruplar hâlinde alt popup'ta gösterir (LazyVim'deki gibi).
- **Komut paleti (`:` veya `Ctrl-P`, Telescope tarzı):** Yazarak komut ara, ok tuşları/`Ctrl-N`/`Ctrl-P`
  ile gez, `Enter` ile çalıştır.
- **Bildirimler:** "Eklendi", "Silindi" gibi mesajlar sağ altta küçük bildirim kutusu olarak belirir.

Fare gerekmez; her şey klavyeden yapılır:

| Tuş | İşlev |
|---|---|
| `j` / `↓`, `k` / `↑` | Aşağı / yukarı |
| `gg`, `G` (`$`) | En üste / en alta |
| `H` `M` `L` | Üst / orta / alt görev |
| `3j`, `12k` | Sayı önekiyle tekrarla (vim'deki gibi) |
| `Ctrl-D` / `Ctrl-U` | Yarım sayfa aşağı / yukarı |
| `Space` / `x` / `l` | Tamamla / geri al |
| `i`, `a`, `o` | Altına yeni görev |
| `O` | Üstüne yeni görev |
| `e` / `Enter` | Düzenle |
| `dd` | Sil (onay popup'ı çıkar: `y` evet, `n`/`Esc` hayır) |
| `u` | Geri al |
| `p` | Öncelik değiştir: yok → `↓` → `*` → `!` |
| `J` / `K` | Görevi aşağı / yukarı taşı |
| `Tab` / `h` | Filtre: Tümü → Aktif → Bitti |
| `/` | Ara (`n`/`N` sonraki/önceki sonuç, `Esc` temizle) |
| `:` / `Ctrl-P` | Komut paleti (Telescope tarzı) |
| `w` | Which-key popup'ı |
| `?` | Yardım ekranı |
| `q` / `Ctrl-C` | Çıkış |

Düzenleme modunda: `Enter` kaydeder, `Esc` iptal eder.
`Ctrl-U` satırı, `Ctrl-W` önceki kelimeyi siler; `Ctrl-A`/`Ctrl-E` satır başı/sonu.

## Veriler Nerede Saklanıyor?

Varsayılan: `~/.local/share/todo-terminal/todos.json`

Başka bir dosya kullanmak istersen:

```sh
TODO_FILE=/tmp/görevlerim.json todo     # tek çalıştırmalık
# veya
todo --file /tmp/görevlerim.json list
```

> Not: Veri formatı JSON'dur; önceki Python sürümünden kalan `todos.json` dosyan
> aynen kullanılır, taşıma gerekmez.

## Güncelleme

```sh
cd todo          # repoyu indirdiğin klasör
git pull
./install.sh     # yeniden derle ve kur
```

## Kaldırma

```sh
rm ~/.local/bin/todo                                    # komutu kaldır
rm -rf ~/.local/share/todo-terminal                     # görev verilerini de sil (isteğe bağlı)
rm -rf todo                                             # indirdiğin klasörü sil (isteğe bağlı)
```

## Sorun Giderme

**`todo: command not found`**
→ `~/.local/bin`, `PATH`'inde değildir. `echo $PATH` ile bak; yoksa shell ayarına ekle:

```sh
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc   # bash
# veya
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc    # zsh
```

Sonra terminali kapatıp aç (ya da `source ~/.bashrc`).

**`go: command not found` (kurulum sırasında)**
→ Yukarıdaki "Gereksinimler" bölümünden Go'yu kur. Go sadece derlemek için gerekir;
binary bir kez kurulduktan sonra Go'yu kaldırsan bile `todo` çalışmaya devam eder.

**Arayüz açılmıyor / garip görünüyor**
→ `todo` komutu bir terminal içinde çalıştırılmalı. Ucuz veya çok küçük pencerelerde
kutu düzgün çizilemeyebilir; terminali büyütmeyi dene.

## Geliştirme

Kaynak dosyalar:

| Dosya | İş |
|---|---|
| `main.go` | Komut satırı (`add/list/done/rm…`), argüman çözümleme |
| `store.go` | Görev modeli, JSON kayıt/okuma, veri yolu |
| `app.go` | Arayüz durumu ve tuş işleme (kısayollar, filtre, undo…) |
| `tui.go` | Terminal raw modu, tuş okuma, ekrana ANSI çizim (dashboard/editör/popup'lar) |
| `theme.go` | Tokyonight teması (truecolor / 256-renk otomatik seçimi) |
| `todo_test.go` | Birim testleri |

Dış bağımlılık yoktur; her şey Go standart kütüphanesindedir (`go.mod` sadece modül adı bildirir).

Testler ve kontroller:

```sh
go test ./...     # birim testleri
go vet ./...      # statik analiz
gofmt -w .        # biçimlendirme
```

Derleyip yerinde denemek:

```sh
go build -o todo . && ./todo list
```

## Lisans

MIT

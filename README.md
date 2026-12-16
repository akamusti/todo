# todo — Terminal Todo Listesi

Neovim tarzı klavye kısayollarına sahip, hafif ve temiz bir terminal todo uygulaması.
Tek dosyalık Python programı (`todo.py`); standart kütüphane dışında hiçbir bağımlılığı yoktur.
Kurulumdan sonra `python` yazmana gerek yok — her yerden `todo` yazman yeterli.

```text
╭──────────────────────────────────────────────────────────────────────────────╮
│ ◈ TODO                                             3 aktif · 1 bitti        │
│  [Tümü]   Aktif    Bitti                                                     │
│  ▓▓▓▓▓▓▓▓▓▓░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░ 25%                                 │
│                                                                              │
│  [ ] * Neovim kısayollarını dene: j / k / gg / G                              │
│  [ ] ↓ Space ile görevi tamamla                                               │
│  [ ]   `?` tuşuyla tüm kısayolları gör                                        │
│ [✓]   dd ile sil, u ile geri al                                               │
│                                                                              │
│                                                                             1/4 │
╰──────────────────────────────────────────────────────────────────────────────╯
j/k hareket · gg/G baş/son · Space ✓ · i ekle · e düzenle · dd sil · p öncelik · ? yardım · q çıkış
```

## Özellikler

- **Neovim tarzı kısayollar:** `j/k`, `gg/G`, `5j` gibi sayı önekleri, `dd`, `u`, `/` arama…
- **Komut satırı:** `todo add`, `todo list`, `todo done`, `todo rm`…
- **Öncelikler:** yok → `↓` düşük → `*` orta → `!` yüksek
- **Filtreler:** Tümü / Aktif / Bitti
- **Hafif:** Bağımlılık yok, tek dosya. Veriler JSON olarak yerel dosyada saklanır.

## Gereksinimler

- **Linux veya macOS terminali**
- **Python 3.10 veya üzeri** (sadece çalışması için; sen `python` yazmıyorsun)

Kontrol etmek için:

```sh
python3 --version    # 3.10 veya üstü olmalı
```

> Python yoksa dağıtımının paket yöneticisiyle kur:
> Fedora/RHEL: `sudo dnf install python3` · Debian/Ubuntu: `sudo apt install python3` · macOS: `brew install python3`
> Arayüz için gereken `curses` modülü genelde hazır gelir; yoksa kurulum betiği sana söyler
> (örn. Fedora: `sudo dnf install python3-curses`, Debian/Ubuntu: `sudo apt install python3-curses`).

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

- Python 3.10+ ve `curses` kontrolü yapar (eksikse ne yapacağını söyler),
- `todo` başlatıcısını `~/.local/bin/todo` yoluna **sembolik bağ (symlink)** ile kurar,
- `~/.local/bin` klasörünün `PATH`'inde olup olmadığını kontrol eder.

Beklenen çıktı:

```text
Kuruldu: ~/.local/bin/todo -> /home/kullanici/.../todo/todo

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

### Kurulum yapmadan denemek istersen

İndirdiğin klasörün içindeyken doğrudan başlatıcıyı çalıştırabilirsin:

```sh
./todo                # arayüz
./todo list           # liste
./todo add "Süt al"
```

### Elle kurulum (install.sh kullanmak istemezsen)

```sh
chmod +x todo todo.py
mkdir -p ~/.local/bin
ln -s "$PWD/todo" ~/.local/bin/todo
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

## Arayüz (TUI) Kısayolları

Arayüzdeyken fare gerekmez; her şey klavyeden yapılır:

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
| `dd` | Sil |
| `u` | Geri al |
| `p` | Öncelik değiştir: yok → `↓` → `*` → `!` |
| `J` / `K` | Görevi aşağı / yukarı taşı |
| `Tab` / `h` | Filtre: Tümü → Aktif → Bitti |
| `/` | Ara (`n`/`N` sonraki/önceki sonuç, `Esc` temizle) |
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

## Güncelleme

Kurulum bir **symlink** olduğu için güncelleme basittir; yeniden kurmana gerek yok:

```sh
cd todo          # repoyu indirdiğin klasör
git pull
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

**`Permission denied`**
→ Çalıştırma izni kaybolmuştur:

```sh
chmod +x todo todo.py install.sh
```

**`Python 3.10+ gerekli`**
→ `python3 --version` ile kontrol et, gerekirse yukarıdaki "Gereksinimler" bölümünden yükselt.

**Arayüz açılmıyor / garip görünüyor**
→ `todo` komutu bir terminal içinde çalıştırılmalı. Ucuz veya çok küçük pencerelerde
kutu düzgün çizilemeyebilir; terminali büyütmeyi dene.

## Geliştirme

Tek dosyalık uygulama (`todo.py`):
`todo` başlatıcısı ve `install.sh` sadece bu dosyayı `PATH`'e bağlar; uygulama mantığı tamamen `todo.py` içindedir.

Testler:

```sh
python3 -m unittest -v
```

## Lisans

MIT

# todo-terminal

Neovim tarzı kısayollara sahip, hafif ve temiz bir terminal todo listesi.

## Kurulum

```sh
./install.sh
```

Bu, `todo` komutunu `~/.local/bin/todo` altına kurar. Sonra her klasörden yazabilirsin:

## Komutlar

```sh
todo                          # arayüzü aç (TUI)
todo add "Süt al"             # görev ekle  (tırnaksız da olur: todo add Süt al)
todo add -p 3 "Acil iş"       # öncelikli ekle (1 düşük · 2 orta · 3 yüksek)
todo list                     # tümünü listele
todo list active              # sadece aktifler
todo list done                # sadece bitenler
todo done 2                   # 2 numaralı görevi bitir
todo done 1 3                 # birden fazlasını bitir
todo undone 2                 # bitmişi geri al
todo edit 2 "Yeni metin"      # görevi düzenle
todo rm 2                     # görevi sil
todo clear-done               # bitmişlerin hepsini temizle
```

Numaralar `todo list` çıktısındaki sıradır.

```text
$ todo list
1. [ ] * Neovim kısayollarını dene: j / k / gg / G
2. [✓]   Süt al
```

## TUI kısayolları

| Tuş | İşlev |
|---|---|
| `j` / `↓`, `k` / `↑` | aşağı / yukarı |
| `gg`, `G` (`$`) | en üste / en alta |
| `H` `M` `L` | üst / orta / alt görev |
| `3j`, `12k` | sayı önekiyle tekrarla (vim'deki gibi) |
| `Ctrl-D` / `Ctrl-U` | yarım sayfa aşağı / yukarı |
| `Space` / `x` / `l` | tamamla / geri al |
| `i`, `a`, `o` | altına yeni görev |
| `O` | üstüne yeni görev |
| `e` / `Enter` | düzenle |
| `dd` | sil |
| `u` | geri al |
| `p` | öncelik: yok → ↓ düşük → `*` orta → `!` yüksek |
| `J` / `K` | görevi aşağı / yukarı taşı |
| `Tab` / `h` | filtre: Tümü → Aktif → Bitti |
| `/` | ara (`n`/`N` sonraki/önceki, `Esc` temizle) |
| `?` | yardım |
| `q` / `Ctrl-C` | çıkış |

Düzenleme modunda: `Enter` kaydeder, `Esc` iptal eder.
`Ctrl-U` satırı, `Ctrl-W` önceki kelimeyi siler; `Ctrl-A/E` satır başı/sonu.

Veriler `~/.local/share/todo-terminal/todos.json` dosyasına kaydedilir.
Başka dosya için `TODO_FILE=... todo` kullanabilirsin.

## Geliştirme

Tek dosyalık uygulama (`todo.py`), Python standart kütüphanesi dışında bağımlılık yok.
`todo` başlatıcısı ve `install.sh` sadece bu dosyayı PATH'e bağlar.

```sh
python3 -m unittest -v   # testler (geliştirme için)
```

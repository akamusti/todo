# todo-terminal

Neovim tarzı kısayollara sahip, hafif ve temiz bir terminal todo listesi.
Python standart kütüphanesi dışında bağımlılık yok — tek dosya: `todo.py`.

## Çalıştırma

```sh
./todo.py           # TUI'yi aç
python3 todo.py     # aynı şey
python3 todo.py --list          # düz metin listele
python3 todo.py --add "süt al"  # TUI açmadan ekle
```

Veriler `~/.local/share/todo-terminal/todos.json` dosyasına kaydedilir.
Başka bir dosya için: `TODO_FILE=./todos.json ./todo.py` veya `--file`.

## Kısayollar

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

## Test

```sh
python3 -m unittest -v
```

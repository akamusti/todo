#!/usr/bin/env python3
"""Neovim tarzı kısayollara sahip, hafif terminal todo listesi.

Python standart kütüphanesi dışında bağımlılık yok (sadece curses).
Veriler: ~/.local/share/todo-terminal/todos.json
         (TODO_FILE ortam değişkeniyle değiştirilebilir)
"""
import argparse
import copy
import curses
import json
import os
import sys
from dataclasses import dataclass, field
from datetime import datetime
from pathlib import Path

# --------------------------------------------------------------------------
# Veri katmanı (curses'tan bağımsız, test edilebilir)
# --------------------------------------------------------------------------
PRIORITIES = ["", "↓", "*", "!"]  # 0 yok, 1 düşük, 2 orta, 3 yüksek
PRIORITY_NAMES = ["yok", "düşük", "orta", "yüksek"]


@dataclass
class Task:
    text: str
    done: bool = False
    priority: int = 0
    created: str = field(default_factory=lambda: datetime.now().isoformat(timespec="seconds"))

    def to_dict(self):
        return {"text": self.text, "done": self.done,
                "priority": self.priority, "created": self.created}

    @classmethod
    def from_dict(cls, d):
        return cls(text=str(d.get("text", "")),
                   done=bool(d.get("done", False)),
                   priority=int(d.get("priority", 0)) or 0,
                   created=str(d.get("created", "")))


def default_data_path() -> Path:
    env = os.environ.get("TODO_FILE")
    if env:
        return Path(env).expanduser()
    base = os.environ.get("XDG_DATA_HOME") or str(Path.home() / ".local" / "share")
    return Path(base) / "todo-terminal" / "todos.json"


def seed_tasks() -> list[Task]:
    return [
        Task("Neovim kısayollarını dene: j / k / gg / G", priority=2),
        Task("Space ile görevi tamamla", priority=1),
        Task("`?` tuşuyla tüm kısayolları gör", priority=0),
        Task("dd ile sil, u ile geri al", done=True, priority=0),
    ]


class Store:
    def __init__(self, path: Path | None = None):
        self.path = path or default_data_path()
        self.tasks: list[Task] = []
        self.load()

    def load(self):
        if not self.path.exists():
            self.tasks = seed_tasks()
            self.save()
            return
        try:
            data = json.loads(self.path.read_text(encoding="utf-8"))
            self.tasks = [Task.from_dict(d) for d in data if str(d.get("text", "")).strip()]
        except (ValueError, OSError, AttributeError):
            self.tasks = []

    def save(self):
        self.path.parent.mkdir(parents=True, exist_ok=True)
        tmp = self.path.with_suffix(".tmp")
        tmp.write_text(json.dumps([t.to_dict() for t in self.tasks],
                                  ensure_ascii=False, indent=2), encoding="utf-8")
        tmp.replace(self.path)


def visible_tasks(tasks: list[Task], mode: int, query: str = "") -> list[tuple[int, Task]]:
    """mode: 0=tümü, 1=aktif, 2=bitti. Döndürür: [(gerçek_index, task), ...]"""
    q = query.lower()
    out = []
    for i, t in enumerate(tasks):
        if mode == 1 and t.done:
            continue
        if mode == 2 and not t.done:
            continue
        if q and q not in t.text.lower():
            continue
        out.append((i, t))
    return out


# --------------------------------------------------------------------------
# Arayüz durumu
# --------------------------------------------------------------------------
MODE_NAMES = ["Tümü", "Aktif", "Bitti"]
PAIR = {}  # renk çifti numaraları (init'te dolar)


class App:
    def __init__(self, store: Store):
        self.store = store
        self.cursor = 0          # görünen listedeki index
        self.offset = 0          # kaydırma
        self.filter_mode = 0
        self.query = ""
        self.count = ""          # vim sayı öneki, örn "12j"
        self.pending = ""        # bekleyen tuş: "g" veya "d"
        self.input_mode = None   # None | "add" | "edit" | "search"
        self.input_text = ""
        self.input_pos = 0
        self.add_below_index = None  # add modunda nereye ekleneceği (gerçek index)
        self.message = ""
        self.show_help = False
        self.undo_stack: list[list[Task]] = []
        self.quit = False

    # -- yardımcılar -------------------------------------------------------
    def visible(self):
        return visible_tasks(self.store.tasks, self.filter_mode, self.query)

    def clamp_cursor(self):
        n = len(self.visible())
        if n == 0:
            self.cursor = 0
        else:
            self.cursor = max(0, min(self.cursor, n - 1))

    def current(self) -> tuple[int, Task] | None:
        vis = self.visible()
        self.clamp_cursor()
        return vis[self.cursor] if vis else None

    def snapshot(self):
        self.undo_stack.append(copy.deepcopy(self.store.tasks))
        if len(self.undo_stack) > 50:
            self.undo_stack.pop(0)

    def say(self, msg: str):
        self.message = msg

    def save(self):
        self.store.save()

    def take_count(self, default=1) -> int:
        n = int(self.count) if self.count else default
        self.count = ""
        return n

    # -- işlemler ----------------------------------------------------------
    def move_cursor(self, delta: int):
        self.clamp_cursor()
        self.cursor += delta
        self.clamp_cursor()

    def toggle_current(self):
        cur = self.current()
        if not cur:
            return
        self.snapshot()
        cur[1].done = not cur[1].done
        self.save()
        self.say("Tamamlandı ✓" if cur[1].done else "Geri alındı")

    def delete_current(self):
        vis = self.visible()
        if not vis:
            return
        self.snapshot()
        idx, task = vis[self.cursor]
        del self.store.tasks[idx]
        self.save()
        self.clamp_cursor()
        self.say(f"Silindi: {task.text}  (u = geri al)")

    def move_task(self, delta: int):
        """J/K: görevi yukarı/aşağı taşı."""
        vis = self.visible()
        if not vis:
            return
        idx, task = vis[self.cursor]
        target = idx + delta
        if target < 0 or target >= len(self.store.tasks):
            return
        self.snapshot()
        self.store.tasks.pop(idx)
        self.store.tasks.insert(target, task)
        self.save()
        # imleç görevle birlikte gitsin
        vis2 = self.visible()
        for pos, (i, t) in enumerate(vis2):
            if t is task:
                self.cursor = pos
                break

    def cycle_priority(self):
        cur = self.current()
        if not cur:
            return
        self.snapshot()
        cur[1].priority = (cur[1].priority + 1) % 4
        self.save()
        self.say(f"Öncelik: {PRIORITY_NAMES[cur[1].priority]}")

    def undo(self):
        if not self.undo_stack:
            self.say("Geri alınacak işlem yok")
            return
        self.store.tasks = self.undo_stack.pop()
        self.save()
        self.clamp_cursor()
        self.say("Geri alındı (u)")

    def cycle_filter(self):
        self.filter_mode = (self.filter_mode + 1) % 3
        self.cursor = 0
        self.offset = 0
        labels = ["Tüm görevler", "Sadece aktif", "Sadece bitenler"]
        self.say(labels[self.filter_mode])

    def start_input(self, mode: str, initial: str = ""):
        self.input_mode = mode
        self.input_text = initial
        self.input_pos = len(initial)
        cur = self.current()
        if mode == "add":
            # o = altına ekle, O = üstüne ekle -> bkz. clarify: below_index ayarlanır
            self.add_below_index = cur[0] if cur else None
        self.say("")

    def submit_input(self):
        text = self.input_text.strip()
        mode = self.input_mode
        self.input_mode = None
        if mode == "search":
            if text:
                self.query = text
                self.cursor = 0
                self.say(f"Arama: /{text}  (Esc ile temizle)")
            return
        if not text:
            self.say("Boş görev eklenmedi")
            return
        if mode == "add":
            self.snapshot()
            task = Task(text)
            if self.add_below_index is None:
                self.store.tasks.append(task)
            else:
                self.store.tasks.insert(self.add_below_index + 1, task)
            self.save()
            self.filter_mode = 0 if self.filter_mode == 2 else self.filter_mode
            self.cursor = len(self.visible()) - 1 if self.visible() else 0
            # imleci yeni göreve taşı
            for pos, (_, t) in enumerate(self.visible()):
                if t.text == text:
                    self.cursor = pos
            self.say("Eklendi")
        elif mode == "edit":
            cur = self.current()
            if cur:
                self.snapshot()
                cur[1].text = text
                self.save()
                self.say("Güncellendi")

    def handle_input_key(self, key):
        """key: get_wch çıktısı (int veya str). True = işlendi."""
        if isinstance(key, str):
            ch = key
            code = ord(ch) if len(ch) == 1 else 0
        else:
            ch, code = "", key

        # Enter
        if code in (curses.KEY_ENTER, 10, 13):
            self.submit_input()
            return True
        # Esc
        if code == 27:
            if self.input_mode == "search":
                self.query = ""
                self.cursor = 0
            self.input_mode = None
            self.say("")
            return True
        if code == 21:  # Ctrl-U
            self.input_text, self.input_pos = "", 0
        elif code == 23:  # Ctrl-W: önceki kelimeyi sil
            before = self.input_text[:self.input_pos].rstrip()
            cut = before.rfind(" ") + 1
            self.input_text = before[:cut] + self.input_text[self.input_pos:]
            self.input_pos = cut
        elif code == 1:  # Ctrl-A
            self.input_pos = 0
        elif code == 5:  # Ctrl-E
            self.input_pos = len(self.input_text)
        elif code == 11:  # Ctrl-K
            self.input_text = self.input_text[:self.input_pos]
        elif code in (curses.KEY_BACKSPACE, 127, 8):
            if self.input_pos > 0:
                self.input_text = (self.input_text[:self.input_pos - 1] +
                                   self.input_text[self.input_pos:])
                self.input_pos -= 1
        elif code == curses.KEY_DC:  # Delete
            if self.input_pos < len(self.input_text):
                self.input_text = (self.input_text[:self.input_pos] +
                                   self.input_text[self.input_pos + 1:])
        elif code == curses.KEY_LEFT:
            self.input_pos = max(0, self.input_pos - 1)
        elif code == curses.KEY_RIGHT:
            self.input_pos = min(len(self.input_text), self.input_pos + 1)
        elif code == curses.KEY_HOME:
            self.input_pos = 0
        elif code == curses.KEY_END:
            self.input_pos = len(self.input_text)
        elif ch and ch.isprintable():
            self.input_text = (self.input_text[:self.input_pos] + ch +
                               self.input_text[self.input_pos:])
            self.input_pos += 1
        if self.input_mode == "search":
            self.query = self.input_text
            self.cursor = 0
        return True

    def handle_key(self, key):
        if self.show_help:
            self.show_help = False
            return
        if self.input_mode:
            self.handle_input_key(key)
            return

        if isinstance(key, str):
            ch = key
            code = ord(ch) if len(ch) == 1 else 0
        else:
            ch, code = "", key

        # Ctrl-C
        if code == 3:
            self.quit = True
            return

        # Bekleyen tuşlar: gg / dd
        if self.pending:
            p, self.pending = self.pending, ""
            if p == "g" and ch == "g":
                self.cursor = 0
                return
            if p == "d" and ch == "d":
                for _ in range(self.take_count()):
                    self.delete_current()
                return
            # uyumsuzsa aşağıdaki normal işleme düş

        # Sayı öneki (3j, 12k ...)
        if (ch.isdigit() and ch != "0") or (ch == "0" and self.count):
            self.count += ch
            return

        vis_len = len(self.visible())
        page = max(1, getattr(curses, "LINES", 24) - 8)  # yaklaşık sayfa boyu

        if ch == "j" or code == curses.KEY_DOWN:
            self.move_cursor(self.take_count())
        elif ch == "k" or code == curses.KEY_UP:
            self.move_cursor(-self.take_count())
        elif ch == "g":
            self.pending = "g"
        elif ch == "G" or ch == "$":
            n = self.take_count(default=0)
            self.cursor = (n - 1) if n else vis_len - 1
            self.clamp_cursor()
        elif ch == "0":
            n = self.take_count(default=0)
            self.cursor = (n - 1) if n else 0
            self.clamp_cursor()
        elif ch == "H":
            self.cursor = 0
            self.take_count()
        elif ch == "M":
            self.cursor = vis_len // 2
            self.clamp_cursor()
            self.take_count()
        elif ch == "L":
            self.cursor = vis_len - 1
            self.clamp_cursor()
            self.take_count()
        elif code == 4:      # Ctrl-D yarım sayfa aşağı
            self.move_cursor(page // 2)
            self.take_count()
        elif code == 21:     # Ctrl-U yarım sayfa yukarı
            self.move_cursor(-(page // 2))
            self.take_count()
        elif code == curses.KEY_NPAGE:   # PgDn
            self.move_cursor(page)
        elif code == curses.KEY_PPAGE:   # PgUp
            self.move_cursor(-page)
        elif ch in " \t" or code == curses.KEY_RIGHT or ch == "x":
            self.take_count()
            self.toggle_current()
        elif ch == "l" or code == curses.KEY_RIGHT:
            self.take_count()
            self.toggle_current()
        elif ch == "h" or code == curses.KEY_LEFT:
            self.take_count()
            self.cycle_filter()
        elif ch == "J":
            self.move_task(self.take_count())
        elif ch == "K":
            self.move_task(-self.take_count())
        elif ch == "d":
            self.pending = "d"
        elif ch in "iaoO" or ch == "\n" or code == curses.KEY_ENTER:
            self.take_count()
            if ch == "O":
                cur = self.current()
                self.start_input("add")
                self.add_below_index = (cur[0] - 1) if cur else None
            elif ch in "e" or ch == "\n" or code == curses.KEY_ENTER:
                cur = self.current()
                if cur:
                    self.start_input("edit", cur[1].text)
                else:
                    self.start_input("add")
            else:  # i, a, o -> altına ekle
                self.start_input("add")
        elif ch == "e":
            self.take_count()
            cur = self.current()
            if cur:
                self.start_input("edit", cur[1].text)
        elif ch == "p":
            self.take_count()
            self.cycle_priority()
        elif ch == "u":
            self.take_count()
            self.undo()
        elif ch == "/":
            self.take_count()
            self.start_input("search", self.query)
        elif ch == "n":
            self.take_count()
            self.move_cursor(1)
        elif ch == "N":
            self.take_count()
            self.move_cursor(-1)
        elif code == 9 or code == curses.KEY_BTAB:  # Tab / Shift-Tab
            self.cycle_filter()
        elif ch == "?":
            self.show_help = True
            self.take_count()
        elif code == 27:  # Esc: aramayı / sayacı temizle
            self.query = ""
            self.count = ""
            self.cursor = 0
            self.say("")
        elif ch == "q":
            self.quit = True
        else:
            self.take_count()


# --------------------------------------------------------------------------
# Çizim
# --------------------------------------------------------------------------
HELP_LINES = [
    ("HAREKET", None),
    ("j / ↓ ,  k / ↑           aşağı / yukarı", None),
    ("gg ,  G / $              en üst / en alt", None),
    ("H  M  L                  üst / orta / alt", None),
    ("Ctrl-D / Ctrl-U , PgUp/Dn  yarım / tam sayfa", None),
    ("5j , 12k                 sayı ile tekrarla", None),
    ("", None),
    ("GÖREV", None),
    ("Space / x / l            tamamla / geri al", None),
    ("i / a / o ,  O           altına / üstüne ekle", None),
    ("e / Enter                düzenle", None),
    ("dd ,  u                  sil , geri al", None),
    ("p                        öncelik: yok ↓ * !", None),
    ("J / K                    görevi aşağı / yukarı taşı", None),
    ("Tab / h                  filtre: Tümü Aktif Bitti", None),
    ("/ , n / N , Esc          ara, sonraki/önceki, temizle", None),
    ("", None),
    ("?  yardım     ·     q / Ctrl-C  çıkış", None),
    ("Düzenleme: Enter kaydet · Esc iptal · Ctrl-U/W sil", "muted"),
]


def safe_add(stdscr, y, x, text, attr=0):
    h, w = stdscr.getmaxyx()
    if y < 0 or y >= h or x >= w:
        return
    maxlen = w - x
    if maxlen <= 0:
        return
    try:
        stdscr.addstr(y, x, text[:maxlen], attr)
    except curses.error:
        pass


def draw(stdscr, app: App):
    h, w = stdscr.getmaxyx()
    stdscr.erase()
    if h < 8 or w < 24:
        safe_add(stdscr, 0, 0, "Terminal çok küçük", curses.A_DIM)
        stdscr.refresh()
        return

    box_w = min(80, w - 2)
    box_x = (w - box_w) // 2
    box_y = 1
    box_h = h - 4  # alt bilgi satırına yer bırak
    if box_h < 5:
        box_h = h - 2
    inner_w = box_w - 2

    border = curses.color_pair(PAIR["border"])
    # Çerçeve
    safe_add(stdscr, box_y, box_x, "╭" + "─" * inner_w + "╮", border)
    for y in range(box_y + 1, box_y + box_h - 1):
        safe_add(stdscr, y, box_x, "│", border)
        safe_add(stdscr, y, box_x + box_w - 1, "│", border)
    safe_add(stdscr, box_y + box_h - 1, box_x, "╰" + "─" * inner_w + "╯", border)

    tasks = app.store.tasks
    total, done_n = len(tasks), sum(t.done for t in tasks)
    active_n = total - done_n

    # Başlık
    title = " ◈ TODO"
    safe_add(stdscr, box_y + 1, box_x + 1, title, curses.color_pair(PAIR["accent"]) | curses.A_BOLD)
    counts = f" {active_n} aktif · {done_n} bitti "
    safe_add(stdscr, box_y + 1, box_x + box_w - 1 - len(counts), counts,
             curses.color_pair(PAIR["muted"]))

    # Filtre sekmeleri
    tabs = ""
    for i, name in enumerate(MODE_NAMES):
        tabs += f" [{name}] " if i == app.filter_mode else f"  {name}  "
    search_info = f"  /{app.query}" if app.query else ""
    safe_add(stdscr, box_y + 2, box_x + 2, tabs + search_info,
             curses.color_pair(PAIR["accent"]) if app.filter_mode == 0 else curses.color_pair(PAIR["muted"]) | curses.A_BOLD)

    # İlerleme çubuğu
    bar_max = min(inner_w - 4, 40)
    filled = int(bar_max * done_n / total) if total else 0
    bar = "▓" * filled + "░" * (bar_max - filled)
    pct = f"{(100 * done_n // total) if total else 0}%"
    safe_add(stdscr, box_y + 3, box_x + 2, f" {bar} {pct}",
             curses.color_pair(PAIR["green"]))

    list_y0 = box_y + 5
    list_y1 = box_y + box_h - 3  # dahil değil, input/alt çizgi için yer
    page = max(1, list_y1 - list_y0)
    app.clamp_cursor()
    if app.cursor < app.offset:
        app.offset = app.cursor
    if app.cursor >= app.offset + page:
        app.offset = app.cursor - page + 1

    vis = app.visible()
    if not vis:
        empty = ("○  Henüz görev yok" if total == 0 else "∅  Bu filtrede görev yok")
        hint = "i / o ile ekle   ·   ? yardım   ·   Tab filtre değiştir"
        safe_add(stdscr, list_y0 + 2, box_x + 4, empty, curses.color_pair(PAIR["muted"]) | curses.A_BOLD)
        safe_add(stdscr, list_y0 + 3, box_x + 4, hint, curses.color_pair(PAIR["muted"]))
    else:
        for row in range(page):
            pos = app.offset + row
            if pos >= len(vis):
                break
            real_idx, t = vis[pos]
            y = list_y0 + row
            selected = pos == app.cursor
            checkbox = "[✓]" if t.done else "[ ]"
            prio = PRIORITIES[t.priority] if t.priority else " "
            line = f" {checkbox} {prio} {t.text} "
            if selected:
                attr_fill = curses.color_pair(PAIR["selected"])
                safe_add(stdscr, y, box_x + 1, " " * inner_w, attr_fill)
                safe_add(stdscr, y, box_x + 1, line, attr_fill | curses.A_BOLD)
            else:
                if t.done:
                    attr = curses.color_pair(PAIR["done"])
                    try:
                        attr |= curses.A_STRIKETHROUGH
                    except AttributeError:
                        pass
                    safe_add(stdscr, y, box_x + 1, line, attr)
                else:
                    safe_add(stdscr, y, box_x + 1, f" {checkbox} ",
                             curses.color_pair(PAIR["green"]) | curses.A_BOLD)
                    prio_attr = (curses.color_pair(PAIR["high"]) if t.priority == 3 else
                                 curses.color_pair(PAIR["med"]) if t.priority == 2 else
                                 curses.color_pair(PAIR["low"]) if t.priority == 1 else 0)
                    safe_add(stdscr, y, box_x + 6, f"{prio} ", prio_attr | curses.A_BOLD)
                    safe_add(stdscr, y, box_x + 8, t.text, curses.color_pair(PAIR["text"]))

    # Kaydırma bilgisi
    if vis:
        info = f" {app.cursor + 1}/{len(vis)} "
        safe_add(stdscr, box_y + box_h - 2, box_x + box_w - 1 - len(info), info,
                 curses.color_pair(PAIR["muted"]))

    # Durum / input satırı (çerçevenin altı)
    status_y = box_y + box_h - 2
    if app.input_mode:
        label = {"add": " + ", "edit": " ✎ ", "search": " / "}[app.input_mode]
        mode_label = "INSERT" if app.input_mode != "search" else "ARA"
        safe_add(stdscr, status_y, box_x + 2, label + app.input_text,
                 curses.color_pair(PAIR["accent"]) | curses.A_BOLD)
        safe_add(stdscr, status_y, box_x + box_w - 10, f"[{mode_label}]",
                 curses.color_pair(PAIR["high"]) | curses.A_BOLD)
        curses.curs_set(1)
        try:
            stdscr.move(status_y, box_x + 2 + len(label) + app.input_pos)
        except curses.error:
            pass
    else:
        curses.curs_set(0)
        msg = app.message
        pending_info = ""
        if app.pending == "g":
            pending_info = " g"
        elif app.pending == "d":
            pending_info = " d"
        prefix = (app.count + pending_info).strip()
        text = f" {msg}" if msg else ""
        if prefix:
            text += f"    [{prefix}…]"
        safe_add(stdscr, status_y, box_x + 2, text, curses.color_pair(PAIR["muted"]))

    # Alt bilgi (kısayol ipuçları)
    footer_y = min(h - 1, box_y + box_h)  # çerçevenin bir altı yoksa son satır
    footer = "j/k hareket · gg/G baş/son · Space ✓ · i ekle · e düzenle · dd sil · p öncelik · ? yardım · q çıkış"
    if footer_y == box_y + box_h - 1:
        footer_y = box_y + box_h - 2
        safe_add(stdscr, footer_y, box_x + 2, footer[:inner_w], curses.color_pair(PAIR["muted"]))
    else:
        safe_add(stdscr, footer_y, box_x + 1, footer[:box_w], curses.color_pair(PAIR["muted"]))

    if app.show_help:
        draw_help(stdscr, box_x, box_y, box_w, box_h)

    stdscr.refresh()


def draw_help(stdscr, bx, by, bw, bh):
    h, w = stdscr.getmaxyx()
    lines = HELP_LINES
    hw = min(66, w - 6)
    hh = min(len(lines) + 4, h - 4)
    hx = (w - hw) // 2
    hy = (h - hh) // 2
    # gölge
    for y in range(hy, hy + hh):
        safe_add(stdscr, y, hx + 1, " " * hw, curses.color_pair(PAIR["shadow"]))
    safe_add(stdscr, hy, hx, "╭" + "─" * (hw - 2) + "╮", curses.color_pair(PAIR["accent"]) | curses.A_BOLD)
    for y in range(hy + 1, hy + hh - 1):
        safe_add(stdscr, y, hx, "│" + " " * (hw - 2) + "│", curses.color_pair(PAIR["text"]))
    safe_add(stdscr, hy + hh - 1, hx, "╰" + "─" * (hw - 2) + "╯", curses.color_pair(PAIR["accent"]) | curses.A_BOLD)
    safe_add(stdscr, hy + 1, hx + 3, "Kısayollar", curses.color_pair(PAIR["accent"]) | curses.A_BOLD)
    y = hy + 3
    for text, kind in lines:
        if text.isupper() and len(text) > 2 and kind is None:
            safe_add(stdscr, y, hx + 3, text, curses.color_pair(PAIR["green"]) | curses.A_BOLD)
        else:
            attr = curses.color_pair(PAIR["muted"]) if kind == "muted" else curses.color_pair(PAIR["text"])
            safe_add(stdscr, y, hx + 3, text, attr)
        y += 1
        if y >= hy + hh - 2:
            break
    safe_add(stdscr, hy + hh - 2, hx + 3, "Kapatmak için herhangi bir tuş",
             curses.color_pair(PAIR["muted"]) | curses.A_DIM)


def init_colors():
    curses.start_color()
    try:
        curses.use_default_colors()
        bg = -1
    except curses.error:
        bg = curses.COLOR_BLACK
    defs = {
        "border": (8, bg), "accent": (curses.COLOR_CYAN, bg),
        "green": (curses.COLOR_GREEN, bg), "high": (curses.COLOR_RED, bg),
        "med": (curses.COLOR_YELLOW, bg), "low": (curses.COLOR_BLUE, bg),
        "muted": (8, bg), "text": (curses.COLOR_WHITE, bg),
        "selected": (curses.COLOR_BLACK, curses.COLOR_WHITE),
        "done": (8, bg), "shadow": (8, bg),
    }
    if os.environ.get("NO_COLOR"):
        for k in defs:
            defs[k] = (curses.COLOR_WHITE, bg)
    for i, (name, (fg, b)) in enumerate(defs.items(), start=1):
        curses.init_pair(i, fg, b)
        PAIR[name] = i


def run_tui(stdscr, store: Store):
    try:
        curses.curs_set(0)
    except curses.error:
        pass
    stdscr.keypad(True)
    init_colors()
    app = App(store)
    while not app.quit:
        draw(stdscr, app)
        try:
            key = stdscr.get_wch()
        except curses.error:
            continue
        except KeyboardInterrupt:
            break
        app.handle_key(key)


# --------------------------------------------------------------------------
# CLI:  todo add / list / done / rm ...   (argümansız: TUI)
# Numaralar `todo list` çıktısındaki 1-tabanlı sıradır.
# --------------------------------------------------------------------------
def cli_list(store: Store, mode: int = 0):
    if not store.tasks:
        print("Görev yok. Eklemek için:  todo add \"ilk görev\"")
        return
    width = len(str(len(store.tasks)))
    shown = 0
    for i, t in enumerate(store.tasks, start=1):
        if mode == 1 and t.done:
            continue
        if mode == 2 and not t.done:
            continue
        shown += 1
        mark = "✓" if t.done else " "
        prio = PRIORITIES[t.priority]
        print(f"{i:>{width}}. [{mark}] {prio} {t.text}".rstrip())
    if shown == 0:
        print("Bu filtrede görev yok.")


def cli_add(store: Store, text: str, priority: int = 0):
    store.tasks.append(Task(text, priority=max(0, min(3, priority))))
    store.save()
    print(f"Eklendi [{len(store.tasks)}]: {text}")


def _check_numbers(store: Store, numbers: list[int]) -> bool:
    bad = [n for n in numbers if n < 1 or n > len(store.tasks)]
    if bad:
        print(f"Hata: geçersiz numara: {', '.join(map(str, bad))} "
              f"(1-{len(store.tasks)} arası olmalı, bkz. `todo list`)", file=sys.stderr)
        return False
    return True


def cli_set_done(store: Store, numbers: list[int], done: bool):
    if not _check_numbers(store, numbers):
        return 2
    for n in numbers:
        t = store.tasks[n - 1]
        t.done = done
        verb = "Bitti" if done else "Geri alındı"
        print(f"{verb} [{n}]: {t.text}")
    store.save()
    return 0


def cli_remove(store: Store, numbers: list[int]):
    if not _check_numbers(store, numbers):
        return 2
    for n in sorted(numbers, reverse=True):
        t = store.tasks.pop(n - 1)
        print(f"Silindi [{n}]: {t.text}")
    store.save()
    return 0


def cli_edit(store: Store, number: int, text: str):
    if not _check_numbers(store, [number]):
        return 2
    store.tasks[number - 1].text = text
    store.save()
    print(f"Güncellendi [{number}]: {text}")
    return 0


def cli_clear_done(store: Store):
    n = sum(t.done for t in store.tasks)
    store.tasks = [t for t in store.tasks if not t.done]
    store.save()
    print(f"{n} bitmiş görev temizlendi.")
    return 0


def main(argv=None):
    parent = argparse.ArgumentParser(add_help=False)
    parent.add_argument("--file", metavar="DOSYA", default=argparse.SUPPRESS,
                        help="veri dosyası (varsayılan: ~/.local/share/todo-terminal/todos.json)")

    p = argparse.ArgumentParser(prog="todo",
                                description="Neovim tarzı terminal todo listesi")
    p.add_argument("--file", metavar="DOSYA", help=argparse.SUPPRESS)
    p.add_argument("--list", action="store_true", help="eski kullanım: todo --list")
    p.add_argument("--add", metavar="METIN", help="eski kullanım: todo --add \"metin\"")
    sub = p.add_subparsers(dest="command")

    sp = sub.add_parser("add", parents=[parent], help="yeni görev ekle")
    sp.add_argument("text", nargs="+", help="görev metni (tırnaksız da yazılabilir)")
    sp.add_argument("-p", "--priority", type=int, choices=[0, 1, 2, 3], default=0,
                    help="öncelik: 1 düşük, 2 orta, 3 yüksek")

    sp = sub.add_parser("list", parents=[parent], aliases=["ls"], help="görevleri listele")
    sp.add_argument("filter", nargs="?", choices=["all", "active", "done"], default="all",
                    help="filtre: all (tümü), active (aktif), done (biten)")

    for name, help_text in [("done", "görevi/leri bitir (numara: todo list)"),
                            ("undone", "bitmiş görevi/leri geri al")]:
        sp = sub.add_parser(name, parents=[parent], help=help_text)
        sp.add_argument("numbers", nargs="+", type=int, metavar="NO")

    sp = sub.add_parser("rm", parents=[parent], aliases=["del", "delete", "remove"],
                        help="görevi/leri sil")
    sp.add_argument("numbers", nargs="+", type=int, metavar="NO")

    sp = sub.add_parser("edit", parents=[parent], help="görevi düzenle")
    sp.add_argument("number", type=int, metavar="NO")
    sp.add_argument("text", nargs="+")

    sub.add_parser("clear-done", parents=[parent], help="bitmiş tüm görevleri temizle")

    args = p.parse_args(argv)
    store = Store(Path(args.file).expanduser() if args.file else None)

    # Eski bayraklar (geriye dönük uyumluluk)
    if args.list:
        cli_list(store)
        return 0
    if args.add:
        cli_add(store, args.add)
        return 0

    if args.command is None:
        if not sys.stdout.isatty():
            cli_list(store)
            return 0
        curses.wrapper(run_tui, store)
        return 0
    if args.command == "add":
        cli_add(store, " ".join(args.text), args.priority)
        return 0
    if args.command in ("list", "ls"):
        cli_list(store, {"all": 0, "active": 1, "done": 2}[args.filter])
        return 0
    if args.command == "done":
        return cli_set_done(store, args.numbers, True)
    if args.command == "undone":
        return cli_set_done(store, args.numbers, False)
    if args.command in ("rm", "del", "delete", "remove"):
        return cli_remove(store, args.numbers)
    if args.command == "edit":
        return cli_edit(store, args.number, " ".join(args.text))
    if args.command == "clear-done":
        return cli_clear_done(store)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

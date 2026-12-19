# todo — Neovim-style terminal todo list

![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-green)
![Platform](https://img.shields.io/badge/Platform-Linux%20%7C%20macOS-lightgrey)

A lightweight, keyboard-driven todo manager for the terminal — written in Go, with **zero
third-party dependencies**. After installation it is a single static binary (~2.5 MB):
no Python, Node or other runtime required.

The interface is inspired by [LazyVim](https://www.lazyvim.org/): a dashboard start screen,
an editor with bufferline-style tabs, a Neo-tree-like sidebar and a lualine-style statusline,
Tokyonight colours, and floating popups for input, confirmation, help, which-key and settings.
Everything is operated from the keyboard with Neovim-style motions (`j/k`, `gg/G`, `5j`, `dd`, `u`…).

```text
   ████████╗ ██████╗ ██████╗  ██████╗
   ╚══██╔══╝██╔══██╗██╔══██╗██╔═══╝
      ██║   ██████╔╝██████╔╝██║
      ██║   ██╔══██╗██╔══██╗██║
      ██║   ██████╔╝██████╔╝╚██████╗
      ╚═╝   ╚═════╝ ╚═════╝  ╚═════╝

      Neovim-style terminal task manager
      ✓ 3 active   ■ 1 done   ● 4 total

  › Open tasks                                  Enter
    Add new task                                    i
    Command palette                                 :
    Search                                          /
    Which-key shortcuts                             w
    Help                                          ?
    Settings                                      ,
    Quit                                          q
```

```text
 ● Tümü 4 ×   ○ Aktif 3 ×   ✓ Bitti 1 ×   ◉ Bugün 2 ×   ◐ Yarın 1 ×   ! Gecikmiş 0 ×
Tasks        │ ✓ Tasks  todos.json
FİLTRE       │  1 ☐ * Neovim kısayollarını dene: j / k / gg / G · bugün
 ● Tümü    4 │  2 ☐ ↓ Space ile görevi tamamla · yarın
 ○ Aktif   3 │  3 ☐   `?` tuşuyla tüm kısayolları gör
 ✓ Bitti   1 │  4 ☑   dd ile sil, u ile geri al
             │
 NORMAL  ◈ todo todos.json                 Tümü  25%  Ln 1  14:32  UTF-8
```

## Contents

- [Features](#features)
- [Requirements](#requirements)
- [Installation](#installation)
  - [Verify the installation](#verify-the-installation)
  - [Updating](#updating)
  - [Uninstalling](#uninstalling)
- [Usage](#usage)
  - [Command-line reference](#command-line-reference)
  - [Due dates](#due-dates)
- [Interface (TUI)](#interface-tui)
  - [Dashboard](#dashboard)
  - [Editor layout](#editor-layout)
  - [Keyboard shortcuts](#keyboard-shortcuts)
  - [The due-date picker](#the-due-date-picker)
  - [Popups](#popups)
  - [Mouse support](#mouse-support)
- [Language and settings](#language-and-settings)
- [Data storage and privacy](#data-storage-and-privacy)
- [Project structure](#project-structure)
- [Development](#development)
- [Troubleshooting](#troubleshooting)
- [License](#license)

## Features

- **LazyVim-style interface** — dashboard start screen, bufferline tabs, Neo-tree-like sidebar
  (toggle with `\`), winbar, lualine-style statusline, command line
- **Neovim-style motions** — `j/k`, `gg/G`, `H/M/L`, count prefixes (`5j`, `12k`), `dd`, `u`,
  `/` search with wrap-around, `:` command palette, which-key popup (`w`)
- **Floating popups everywhere** — add/edit task, delete confirmation, help, settings,
  command palette — plus auto-dismissing toast notifications (3 seconds)
- **Trouble list (`X`):** grouped overdue / high-priority / undated tasks; `Enter` jumps to a task
- **Visual selection (`V`):** select a range and toggle or delete it in bulk
- **Command palette (`:`)** searches actions *and* tasks, with a details preview pane
- **Due dates** — `today / tomorrow / in a week / custom date`, with Today, Tomorrow and
  Overdue views; colour-coded labels (overdue in red)
- **Deadline countdown** — the dashboard shows the nearest due date ("3 days left"; overdue in red)
- **Calendar tab** — month view as a regular editor tab (`c`): navigate days/weeks/months, `Enter` opens that day's tasks
- **Priorities** — none → `↓` low → `*` medium → `!` high
- **Bilingual UI** — Turkish and English, switchable in the Settings menu (`,`) and remembered
- **Two themes** — Tokyonight Night and Day, with truecolor or 256-color fallback
- **Safe data handling** — atomic saves, session lock against concurrent instances,
  external-change detection, `.bak` backup of corrupted files, symlink preservation
- **Single static binary** — no runtime dependencies; tasks stored in a plain JSON file
- **Dock launcher** — a taskbar/dock icon that opens the TUI in whichever terminal you use (auto-detected)

## Requirements

- **Linux or macOS** with a terminal emulator
- **Go 1.22+** — needed *only to build* the binary. Running `todo` afterwards requires nothing.

Check for Go:

```bash
go version    # e.g. go version go1.26.11 linux/amd64
```

If Go is missing:

```bash
# Fedora / RHEL
sudo dnf install golang
# Debian / Ubuntu
sudo apt install golang-go
# macOS (Homebrew)
brew install go
```

Alternatively download it from <https://go.dev/dl>.

## Installation

```bash
git clone https://github.com/akamusti/todo.git
cd todo
./install.sh
```

`install.sh` checks for Go, builds the project (`go build ./cmd/todo`) and installs the
resulting binary as `~/.local/bin/todo`. It also warns you if `~/.local/bin` is not on your `PATH`.

### Verify the installation

Open a new terminal and run:

```bash
which todo        # → /home/you/.local/bin/todo
todo --help       # command reference
todo list         # first run seeds a few example tasks
todo              # open the interface
```

### Desktop launcher (dock/taskbar icon)

`install.sh` also installs a desktop launcher (`todo-launch` + icon + `.desktop` entry).
It picks your terminal automatically — `$TERMINAL` if set, otherwise the first of
kitty, alacritty, wezterm, gnome-terminal, kgx, konsole, xfce4-terminal, mate-terminal,
foot, st, xterm that is installed — so the icon works regardless of your terminal Setup:

- **GNOME:** open Activities, search "todo", right-click the icon → *Add to Favorites*
- **KDE Plasma:** right-click the desktop launcher result → *Pin to Task Manager*
- **Xfce/Cinnamon:** add it as a panel launcher pointing at `~/.local/bin/todo-launch`

Clicking the icon opens `todo` in a new terminal window. If `todo` is already running,
the session lock makes the new instance exit with a message — close the first window first.

### Manual installation (without the script)

```bash
go build -o todo ./cmd/todo
mkdir -p ~/.local/bin
cp ./todo ~/.local/bin/todo
chmod +x ~/.local/bin/todo
```

### Try without installing

```bash
go build -o todo ./cmd/todo
./todo            # run the locally built binary
```

### Updating

```bash
cd todo
git pull
./install.sh
```

### Uninstalling

```bash
rm ~/.local/bin/todo                 # the command
rm ~/.local/bin/todo-launch          # the launcher script
rm ~/.local/share/applications/todo.desktop
rm ~/.local/share/icons/hicolor/scalable/apps/todo.svg
rm -rf ~/.local/share/todo-terminal  # your tasks (optional)
rm -rf ~/.config/todo-terminal       # your settings (optional)
rm -rf todo                          # the cloned folder (optional)
```

## Usage

### Command-line reference

| Command | Description |
|---|---|
| `todo` | Open the interface (TUI). When stdout is piped, prints the task list instead. |
| `todo add [-p 0-3] [--due DATE] TEXT...` | Add a task; quotes optional (`todo add Buy milk`). `-p`: `1` low, `2` medium, `3` high. |
| `todo list [FILTER]` | List tasks. Filters: `all` · `active` · `done` · `today` · `tomorrow` · `overdue` (Turkish aliases `tümü`, `aktif`, `bitti`, `bugün`, `yarın`, `gecikmiş` also work). |
| `todo done NO...` | Mark task(s) done |
| `todo undone NO...` | Reopen task(s) |
| `todo edit NO [--due DATE\|none] TEXT...` | Edit text and/or due date (`none` clears it) |
| `todo rm NO...` | Delete task(s) (aliases: `del`, `delete`, `remove`) |
| `todo clear-done` | Remove all completed tasks |
| `todo --help` | Show help (also works after any subcommand: `todo list --help`) |

Notes:

- Numbers (`NO`) refer to the order shown by `todo list`; they stay stable across filters.
- `--file PATH` selects an alternative data file; it is honoured before the command or
  immediately after it (`todo --file x.json list`, `todo list --file x.json`).
- A standalone `--` ends flag parsing: `todo add -- -p3 groceries` adds a task literally
  named `-p3 groceries`, and `todo done -- 1` works too.
- Legacy flags `--list` and `--add "text"` are still accepted.

Examples:

```bash
todo add --due tomorrow "Prepare the slides"
todo add -p 3 -d 2026-12-25 "Book the venue"
todo list today
todo done 2 3
todo rm 4
```

### Due dates

Every task may carry an optional due date, stored as `"due": "YYYY-MM-DD"` in JSON:

```json
[
  { "text": "Prepare the slides", "done": false, "priority": 3, "created": "2026-12-17T09:31:00", "due": "2026-12-18" }
]
```

Accepted inputs (CLI `--due`, editor `@tag`, and the custom-date field):

- `today` / `bugün` / `bugun`, `tomorrow` / `yarın` / `yarin`
- `YYYY-MM-DD` — single-digit months/days (`2027-1-5`) are accepted and normalized
- `none` / `yok` — clears the date (CLI `edit`, editor `@yok` tag)

Views:

- **Today** — due today *or earlier* (overdue tasks are never hidden)
- **Tomorrow** — due tomorrow
- **Overdue** — due before today

Date views only show unfinished tasks. The dashboard also shows a live countdown to the nearest due date (or the most overdue task) under the statistics line. In task lists the due date appears at the end of the
line: `· bugün` / `· today` in yellow, `· yarın` / `· tomorrow` in cyan, overdue in red with a
`!` prefix; completed tasks never show the `!`.

## Interface (TUI)

### Dashboard

Typing `todo` opens a LazyVim-style dashboard: logo, task statistics, progress bar and a menu.
Navigate with `j/k` or the arrow keys (wrapping around), jump with `g`/`G`, and open items with
`Enter` — or simply click them with the mouse. `i` jumps straight to adding a task.

### Editor layout

After opening a task view the screen looks like a Neovim window:

- **Tabline (top):** one tab per filter (`All`, `Active`, `Done`, `Today`, `Tomorrow`,
  `Overdue`) with counts; the active tab is highlighted. Change with `Tab` or by clicking.
- **Left sidebar:** filter list with counts, progress bar, priority legend and statistics.
  Toggle it with `\` — the choice is remembered across restarts.
- **Winbar:** the open file name (`todos.json`) and active search query.
- **Task list:** line numbers, checkboxes, priority marks and due labels. The selected row
  has a bright accent bar and a selection background, like the cursor line in Neovim.
- **Command line:** the latest message (or pending keys like `5j`, `d`) above the statusline.
- **Statusline:** mode block (NORMAL / INSERT / SEARCH / COMMAND), file name, current filter,
  percentage, line number, clock and encoding.

The layout adapts to the terminal size: below 72×18 (or a short dashboard) a compact
centered layout is used, and the interface redraws live when the terminal is resized
(e.g. after `Ctrl++` font zoom).

### Keyboard shortcuts

| Key | Action |
|---|---|
| `j` / `↓`, `k` / `↑` | Down / up |
| `gg`, `G` (`$`), `0` | First / last / line-number jump (`5gg` goes to line 5) |
| `H` / `M` / `L` | Top / middle / bottom of the screen |
| `3j`, `12k` | Count prefix — repeat a motion N times |
| `Ctrl-D` / `Ctrl-U`, `PgUp` / `PgDn` | Half-page / page up and down |
| `Space` / `x` / `l` / `→` | Toggle done |
| `i`, `a`, `o` | New task below |
| `O` | New task above |
| `e` / `Enter` | Edit task |
| `dd` | Delete (confirmation popup: `y` yes, `n`/`Esc` no) |
| `u` | Undo last change |
| `p` | Cycle priority |
| `J` / `K` | Move task down / up (within the visible filter) |
| `Tab` / `h` / `←` | Cycle filter |
| `c` | Calendar tab (month view; `←`/`→` day, `j`/`k` week, `h`/`l` month, `Enter` that day's tasks) |
| `/` | Search (live filtering; `n`/`N` jump with wrap-around; `Esc` cancels back to the previous query) |
| `:` / `Ctrl-P` | Command palette |
| `w` | Which-key popup |
| `X` | Trouble list (overdue / high-priority / undated) |
| `V` | Visual range selection (`Space` toggles range, `d` deletes range with confirmation, `V`/`Esc` exits) |
| `,` | Settings |
| `\` | Toggle left sidebar |
| `?` | Help popup |
| `q` / `Ctrl-C` | Quit |

In text inputs (add/edit/search/custom date):

| Key | Action |
|---|---|
| `Enter` | Confirm / save |
| `Esc` / `Ctrl-C` | Cancel |
| `Tab` / `Shift-Tab` | Cycle the due-date picker (add/edit only) |
| `Ctrl-U` | Clear the line |
| `Ctrl-W` | Delete previous word |
| `Ctrl-K` | Delete to end of line |
| `Ctrl-A` / `Ctrl-E`, `Home` / `End` | Start / end of line |
| `←` / `→` | Move cursor |

### The due-date picker

The add/edit popup always shows a due-date selector above the text field:

```text
╭─ + New task ───────────────────────────────────╮
│ Son tarih:  Yok   Bugün   Yarın   Haftaya   Tarih yaz… │
│ › raporu bitir█                                │
│ Enter kaydet · Esc iptal · Tab son tarih · …   │
╰────────────────────────────────────────────────╯
```

- `Tab` / `Shift-Tab` cycles `None → Today → Tomorrow → In a week → Custom date…`
- Choosing **Custom date…** and pressing `Enter` switches the popup to a small date field
  (`Date (2026-12-31):`). Type any accepted form (`2027-1-5`, `tomorrow`, …) and confirm;
  invalid dates are rejected inline, `Esc` returns to the task text with the previous
  picker selection restored. Once entered, the chosen date is shown in the picker.
- When editing, the current due date is pre-selected (a non-preset date appears as its own
  first option) and is preserved unless you change it. Leaving it untouched keeps it.
- Alternatively, end the task text with `@today`, `@tomorrow`, `@2026-12-20`, `@bugün`,
  `@yarın` or `@yok` (clear) — the tag is stripped from the text and wins over the picker.
  Unrecognized tags stay literal text.

### Calendar tab

Press `c` (or cycle tabs with `Tab` until you reach it) to switch the editor's main pane
to a month calendar — there is no calendar on the dashboard/start screen.

- The selected day is highlighted; days with unfinished tasks carry a `•` marker
  (cyan for upcoming, red for overdue), and today is highlighted in blue.
- `←`/`→` move by day, `j`/`k` by week, `h`/`l` by month, `g`/`G` jump to the month's
  first/last day. Clicking a day cell with the mouse selects it.
- Below the grid, the selected day's tasks are listed.
- `Enter` switches to the **Selected day** filter showing exactly that day's tasks;
  `Esc` returns to the All view, `Tab` continues cycling through the other tabs.

### Popups

- **Input** (add/edit): centered floating window; long text scrolls horizontally.
- **Search** (`/`): small floating field with live filtering.
- **Delete confirmation:** `dd` asks `[y] Yes · [n] No` instead of deleting instantly;
  `u` still undoes afterwards.
- **Help** (`?`): full shortcut list; switches to two columns on short terminals.
- **Which-key** (`w`): grouped shortcuts, like LazyVim's which-key popup.
- **Trouble** (`X`): grouped problem list (overdue / high priority / undated); `j/k` move, `Enter` jumps to the task, `Esc` closes.
- **Command palette** (`:` / `Ctrl-P`): fuzzy finder over actions *and tasks* — exact substring
  matches rank first, then fuzzy ones; navigate with arrows or `Ctrl-N`/`Ctrl-P`, run with `Enter`.
  The right-hand preview pane shows details (status, priority, due date, created) for the selected item.
- **Settings** (`,`): language and theme, saved immediately (see below).
- **Notifications:** messages such as "Added" or "Only active" appear as toast boxes at the
  bottom right and disappear automatically after 3 seconds.

### Mouse support

- **Click** a task row to select it; click a sidebar filter row or a tabline tab to switch filter
- **Dashboard:** clicking a menu item runs it immediately
- **Wheel:** scrolls the list (3 lines per notch); in the command palette it moves the selection;
  while typing text it is ignored so it cannot corrupt your input

## Language and settings

The UI is available in **Turkish and English**:

- Press `,` anywhere (or pick **Settings** in the dashboard/palette) to switch
  **Language** (Türkçe ⇄ English) and **Theme** (Tokyonight Night ⇄ Day).
  Changes apply immediately and are saved to `~/.config/todo-terminal/config.json`.
- `TODO_LANG=en` (or `tr`) overrides the display language for one run without changing the saved preference.
- Themes use truecolor when your terminal supports it (`COLORTERM=truecolor/24bit`),
  otherwise a 256-color palette. With `NO_COLOR` set, colors are disabled;
  the settings row then shows a `(NO_COLOR)` marker.
- The sidebar visibility (`\`) is likewise remembered in the same config file.
- **Terminal** — choose which terminal the dock/taskbar icon launches (Auto-detect, or a specific
  installed terminal such as kitty/alacritty/wezterm). Saved as `"terminal"` in the config;
  the launcher prefers this choice over `$TERMINAL`, then falls back to auto-detection.

## Data storage and privacy

| What | Default location |
|---|---|
| Tasks | `~/.local/share/todo-terminal/todos.json` |
| Settings | `~/.config/todo-terminal/config.json` |

Overrides: `TODO_FILE` / `--file` for tasks, `TODO_CONFIG_FILE` for settings,
`XDG_DATA_HOME` / `XDG_CONFIG_HOME` for the base directories.

Safety properties designed to avoid losing your tasks:

- **Atomic saves** — data is written to a temp file and renamed over the original.
- **Session lock** — a running TUI (or a mutating CLI command) holds an exclusive file lock;
  a second instance refuses to start instead of overwriting your work (`list` stays readable).
- **External changes are detected** — if the file was edited by another program while
  `todo` is open, the next save reloads the disk version and reports the conflict
  instead of silently overwriting it.
- **Corrupted files are preserved** — unparseable JSON loads as an empty list without touching
  the file, and a `.bak` backup is made before it can ever be overwritten.
  Invalid priorities/due dates in hand-edited files are clamped/cleared instead of crashing.
- **Symlinks are preserved** — saving through a symlinked data/config file writes to its
  target, so dotfiles setups keep working.
- Control/escape characters in task text are stripped on load and on CLI add.

## Project structure

Standard Go layout — every concern lives in its own package:

```text
.
├── cmd/
│   └── todo/
│       └── main.go              # entry point only
├── internal/
│   ├── cli/                     # command-line interface (add/list/done/rm/edit…)
│   ├── app/                     # application state & key handling
│   │   ├── app.go               # core state, shortcuts, undo, input handling
│   │   ├── dashboard.go         # start-screen logic
│   │   ├── palette.go           # command palette logic
│   │   └── settings.go          # settings menu logic
│   ├── tui/                     # terminal rendering
│   │   ├── term.go              # raw mode, key/mouse reading, main loop (resize redraw)
│   │   ├── render.go            # dashboard / editor / sidebar / statusline drawing
│   │   └── popups.go            # floating windows (input, confirm, palette, settings…)
│   ├── store/                   # task model & JSON persistence (due dates, lock, backup)
│   ├── i18n/                    # Turkish/English string tables
│   ├── config/                  # persistent user settings (language/theme/sidebar)
│   └── theme/                   # Tokyonight Night/Day palettes (truecolor & 256-color)
├── go.mod
├── install.sh                   # build + install to ~/.local/bin/todo
└── README.md
```

## Development

```bash
go test ./...        # unit tests (store, app, CLI, rendering, mouse, resize…)
go vet ./...         # static checks
gofmt -w .           # formatting
go build -o todo ./cmd/todo   # local build
```

There are no third-party dependencies: everything is Go standard library, including the
terminal raw-mode handling and ANSI rendering.

## Troubleshooting

**`todo: command not found`**
`~/.local/bin` is not on your `PATH`. Add it in your shell profile and reopen the terminal:

```bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc   # bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc    # zsh
```

**`go: command not found` during installation**
Install Go (see [Requirements](#requirements)). Go is only needed to build;
the installed binary runs standalone afterwards.

**"todo is locked by another terminal…"**
Another `todo` instance (TUI or a mutating command) currently holds the data file.
Close it first, or use `todo list` which is read-only and always works.

**My data file looks corrupted**
Your tasks should be recoverable: the original file is left untouched on load and a copy is
kept next to it as `todos.json.bak`. Fix or restore the JSON manually, or simply continue —
the next save will write a fresh, valid file (the backup remains).

**The interface looks broken after zooming (`Ctrl++`)**
The UI redraws live on resize; extremely small terminals switch to a compact layout
automatically. If something looks off, press any key to force a redraw.

**Colors look wrong**
Make sure your terminal advertises truecolor support (`COLORTERM=truecolor`), or unset
`NO_COLOR`. The Day theme can be selected in Settings (`,`).

## License

MIT — see the repository for details. Influenced by LazyVim's design and the Tokyonight palette.

# todo — Terminal Todo List

A lightweight, clean terminal todo app with Neovim-style keyboard shortcuts.
Written in **Go** with no external dependencies; after installation `todo` is a single standalone binary.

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
    Settings                                        ,
    Help                                          ?
    Quit                                          q
```

## Features

- **Neovim-style shortcuts:** `j/k`, `gg/G`, count prefixes like `5j`, `dd`, `u`, `/` search…
- **Command line:** `todo add`, `todo list`, `todo done`, `todo rm`…
- **Priorities:** none → `↓` low → `*` medium → `!` high
- **Filters:** All / Active / Done / Today / Tomorrow / Overdue
- **Due dates:** `todo add --due tomorrow`, `@bugün`/`@today` tags in the editor, colored due labels (overdue in red)
- **LazyVim-style interface:** Tokyonight theme, dashboard start screen, left sidebar (Neo-tree-like),
  bufferline-style tabs, lualine-style statusline
- **Popups:** new/edit task, delete confirmation, help, which-key, and a Telescope-style command palette (`:`)
- **Notifications:** action results appear as little toast boxes (snacks-notifier style) and auto-dismiss after 3 seconds
- **Languages:** Turkish / English UI — switch any time in Settings (`,`) or with `TODO_LANG`
- **Single binary:** no Python/Node/runtime needed. Data is stored locally as JSON.
  Truecolor terminals get 24-bit colors; others fall back to a 256-color palette.

## Requirements

- **Linux or macOS terminal**
- **Go — needed only to build.** The finished `todo` binary runs standalone;
  no Go (and nothing else) is required afterwards.

Check for Go:

```sh
go version    # e.g. go version go1.26.11 linux/amd64
```

If Go is missing, install it with your package manager:

```sh
# Fedora/RHEL
sudo dnf install golang
# Debian/Ubuntu
sudo apt install golang-go
# macOS (Homebrew)
brew install go
```

or download it from <https://go.dev/dl>.

## Installation

### 1. Clone the repository

```sh
git clone https://github.com/akamusti/todo.git
cd todo
```

### 2. Run the installer

```sh
./install.sh
```

The script:

- checks that Go is installed (and tells you how to install it if not),
- builds the project (`go build ./cmd/todo`, a ~2–3 MB single binary),
- installs it as `~/.local/bin/todo`,
- verifies that `~/.local/bin` is in your `PATH`.

Expected output:

```text
Go: go version go1.26.11 linux/amd64
Building...
Binary: ./todo (2.2M)
Installed: ~/.local/bin/todo

Ready. You can now run it from anywhere:
  todo            (interface)
  todo list
  todo add "Buy milk"
```

### 3. Verify the installation

Open a new terminal and run:

```sh
which todo        # should print /home/you/.local/bin/todo
todo --help       # shows the command list
todo list         # first run comes with example tasks
```

### 4. Start using it

```sh
todo add "Buy milk"   # add your first task
todo list
todo                  # open the interface
```

Done — from now on just type `todo` from any directory.

### Manual build & install (without install.sh)

```sh
go build -o todo ./cmd/todo          # build ./todo binary
mkdir -p ~/.local/bin
cp ./todo ~/.local/bin/todo          # install onto PATH
chmod +x ~/.local/bin/todo
```

### Try without installing

From the cloned folder, run the built binary directly:

```sh
go build -o todo ./cmd/todo
./todo                # interface
./todo list
./todo add "Buy milk"
```

## Commands

| Command | Description |
|---|---|
| `todo` | Open the interface (TUI) |
| `todo add "text"` | Add a task. Quotes optional: `todo add Buy milk` |
| `todo add -p 3 "text"` | Add with priority: `1` low · `2` medium · `3` high |
| `todo add --due tomorrow "text"` | Add with due date: `today` · `tomorrow` · `YYYY-MM-DD` (also `-d`) |
| `todo list` | List all tasks |
| `todo list active` | Active tasks only |
| `todo list done` | Completed tasks only |
| `todo list today` | Due today or earlier (incl. overdue), not done |
| `todo list tomorrow` | Due tomorrow, not done |
| `todo list overdue` | Overdue and not done |
| `todo done 2` | Mark task done (number from `todo list`) |
| `todo done 1 3` | Mark several tasks done |
| `todo undone 2` | Reopen a completed task |
| `todo edit 2 "New text"` | Edit a task |
| `todo rm 2` | Delete a task |
| `todo clear-done` | Remove all completed tasks |
| `todo --help` | Help |

Numbers refer to `todo list` output order:

```text
$ todo list
1. [ ] * Try the Neovim shortcuts: j / k / gg / G
2. [✓]   Buy milk
$ todo done 1
Done [1]: Try the Neovim shortcuts: j / k / gg / G
```

## Interface (TUI) — LazyVim Style

Typing `todo` (like typing `nvim`) opens a full-screen editor:

- **Dashboard:** logo, task stats and a menu at startup. Select with `j/k`, open with `Enter`.
  `i` adds a task, `:` opens the command palette, `q` quits. To return later, run
  **"Start screen (dashboard)"** from the palette.
- **Bufferline tabs (top):** filters appear as `All / Active / Done / Today / Tomorrow / Overdue` tabs; cycle with `Tab`.
- **Due labels:** tasks show their due date at the end of the line — today in yellow, tomorrow in cyan, overdue in red with `!`.
- **Left sidebar (Neo-tree-like):** filters with counts, progress bar, priority legend, stats. Press `\` to hide/show it (the choice is remembered across restarts).
- **Winbar:** the open file name (`todos.json`) and search state.
- **Statusline (bottom, lualine-style):** mode block (NORMAL blue / INSERT green /
  COMMAND & SEARCH yellow), file name, filter, percentage, `Ln` line number and clock.
- **Command line:** last message / pending keys (`d`, `5j`…) above the statusline.
- **Floating popups (snacks-style):** new/edit task, delete confirmation (`dd` → `[y] Yes / [n] No`),
  help (`?`) and search are all popups.
- **Which-key (`w`):** shows shortcuts grouped in columns, like LazyVim's which-key.
- **Command palette (`:` or `Ctrl-P`, Telescope-style):** type to search commands,
  move with arrows / `Ctrl-N` / `Ctrl-P`, run with `Enter`.
- **Notifications:** "Added", "Deleted" etc. appear as small toast boxes at the bottom right and disappear automatically after 3 seconds.

No mouse needed — everything is keyboard-driven:

| Key | Action |
|---|---|
| `j` / `↓`, `k` / `↑` | Down / up |
| `gg`, `G` (`$`) | Top / bottom |
| `H` `M` `L` | Top / middle / bottom task |
| `3j`, `12k` | Count prefix (repeat, like Vim) |
| `Ctrl-D` / `Ctrl-U` | Half page down / up |
| `Space` / `x` / `l` | Toggle done |
| `i`, `a`, `o` | New task below |
| `O` | New task above |
| `e` / `Enter` | Edit |
| `dd` | Delete (confirmation popup: `y` yes, `n`/`Esc` no) |
| `u` | Undo |
| `p` | Cycle priority: none → `↓` → `*` → `!` |
| `J` / `K` | Move task down / up |
| `Tab` / `h` | Cycle filter |
| `\` | Toggle left sidebar |
| `\` (in dashboard) | Click a menu item with the mouse to run it |
| `/` | Search (`n`/`N` next/previous — wraps around, `Esc` restores previous query) |
| `:` / `Ctrl-P` | Command palette |
| `w` | Which-key popup |
| `,` | Settings (language / theme) |
| `?` | Help popup |
| `q` / `Ctrl-C` | Quit (in input mode: cancel input) |

No syntax knowledge needed: the add/edit popup shows a due-date picker
(`None · Today · Tomorrow · In a week · Custom date…`) — press `Tab` / `Shift-Tab` to choose (the current due date is pre-selected when editing).
Choosing **Custom date…** and pressing `Enter` opens a small date field where you can type any date (`2027-01-05`, `tomorrow`, …);
invalid dates are rejected inline, `Esc` cancels back to the task text.
The palette action **Set due date…** opens the same picker for the selected task.
As an alternative, end the task text with `@today`, `@tomorrow` or `@2026-12-20` (Turkish: `@bugün`, `@yarın`, `@yok` to clear);
the tag is stripped from the text and takes precedence over the picker. Invalid tags stay as literal text. Pasting text (bracketed paste) inserts it into the input/search/palette fields as plain text — it never triggers shortcuts outside text entry.

In input mode: `Enter` saves, `Esc`/`Ctrl-C` cancels.
`Ctrl-U` clears the line, `Ctrl-W` deletes the previous word; `Ctrl-A`/`Ctrl-E` jump to line start/end.

The UI redraws automatically when the terminal is resized (e.g. `Ctrl++` font zoom),
and instance sizes down to tiny terminals are handled with a compact layout.

## Language & Settings

The interface is available in **Turkish** and **English**:

- Press `,` (comma) anywhere, or pick **Settings** from the dashboard/palette,
  to switch language (Türkçe ⇄ English) and theme (Tokyonight Night ⇄ Day).
  Choices are saved immediately and remembered across runs.
- Overrides: `TODO_LANG=en todo` (or `tr`) forces a language without saving it.

Settings are stored in `~/.config/todo-terminal/config.json`
(`{"lang": "...", "theme": "..."}`),
overridable with `TODO_CONFIG_FILE=/path/to/config.json`.

## Where Are My Tasks Stored?

Default: `~/.local/share/todo-terminal/todos.json`

To use a different file:

```sh
TODO_FILE=/tmp/my-tasks.json todo     # one-off
# or
todo --file /tmp/my-tasks.json list
```

> Note: tasks are plain JSON. An existing `todos.json` from older versions
> keeps working as-is; a corrupted data file is preserved (see Troubleshooting).

## Updating

```sh
cd todo          # the folder you cloned into
git pull
./install.sh     # rebuild & reinstall
```

## Uninstalling

```sh
rm ~/.local/bin/todo                                    # remove the command
rm -rf ~/.local/share/todo-terminal                     # also remove tasks (optional)
rm -rf ~/.config/todo-terminal                          # also remove settings (optional)
rm -rf todo                                             # remove the cloned folder (optional)
```

## Troubleshooting

**`todo: command not found`**
→ `~/.local/bin` is not in your `PATH`. Check with `echo $PATH`; if missing, add:

```sh
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc   # bash
# or
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc    # zsh
```

Then reopen the terminal (or `source ~/.bashrc`).

**`go: command not found` (during installation)**
→ Install Go (see Requirements). Go is only needed to build;
once installed, `todo` keeps working even if Go is removed later.

**My data file is corrupted / hand-edited**
→ Tasks with out-of-range priorities are clamped automatically instead of crashing.
If the JSON cannot be parsed at all, the app starts with an empty list **without**
touching your file, and the original content is backed up to `todos.json.bak`
on first load. Your data is never silently overwritten.

**Interface looks broken after zooming (`Ctrl++`)**
→ The UI redraws on resize; just wait a moment or press any key.
Very small terminals automatically switch to a compact layout.

## Project Structure

Standard Go project layout — every concern has its own package/file:

```text
.
├── cmd/
│   └── todo/
│       └── main.go          # entry point only (calls internal/cli)
├── internal/
│   ├── cli/                 # command-line interface (add/list/done/rm…)
│   │   ├── cli.go
│   │   └── cli_test.go
│   ├── app/                 # application state & key handling
│   │   ├── app.go           # core state, shortcuts, undo
│   │   ├── dashboard.go     # start-screen logic
│   │   ├── palette.go       # command palette logic
│   │   ├── settings.go      # settings menu logic
│   │   └── app_test.go
│   ├── tui/                 # terminal rendering
│   │   ├── term.go          # raw mode, key reading, main loop (SIGWINCH redraw)
│   │   ├── render.go        # dashboard / editor / sidebar / statusline drawing
│   │   ├── popups.go        # floating windows (input, confirm, which-key, palette, settings)
│   │   └── render_test.go
│   ├── store/               # task model & JSON persistence
│   │   ├── store.go
│   │   └── store_test.go
│   ├── i18n/                # Turkish/English string tables
│   │   └── i18n.go
│   ├── config/              # user settings file (language/theme)
│   │   └── config.go
│   └── theme/               # Tokyonight Night/Day palettes (truecolor & 256-color)
│       └── theme.go
├── go.mod
├── install.sh               # build + install to ~/.local/bin/todo
└── README.md
```

Development checks:

```sh
go test ./...     # unit tests
go vet ./...      # static analysis
gofmt -w .        # formatting
```

Trying a build locally:

```sh
go build -o todo ./cmd/todo && ./todo list
```

## License

MIT

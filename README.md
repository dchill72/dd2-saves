# dd2-saves

A terminal UI for managing Dragon's Dogma 2 save backups on Linux.

## Features

- Browse, create, restore, and delete save backups
- Backs up the current save automatically before any restore
- Reads your Steam display name from `localconfig.vdf`
- Supports multiple Steam accounts on the same machine

## Requirements

- Go 1.21+
- Steam with Dragon's Dogma 2 installed (App ID 2054970)
- A save directory at `~/.local/share/Steam/userdata/<id>/2054970/remote/win64_save`

## Installation

```sh
git clone https://github.com/dchill72/dd2-saves
cd dd2-saves
go build -o dd2-saves .
```

Optionally move the binary somewhere on your `$PATH`:

```sh
mv dd2-saves ~/.local/bin/
```

## Usage

```sh
./dd2-saves
```

If more than one Steam account is found under `~/.local/share/Steam/userdata`, you will be prompted to choose one before the backup list is shown.

### Key bindings

| Key | Action |
|-----|--------|
| `↑` / `↓` | Navigate the backup list |
| `n` | Create a new backup (prompts for a character name) |
| `enter` | Restore the selected backup |
| `d` | Delete the selected backup |
| `q` / `Ctrl+C` | Quit |

Inside a confirmation dialog:

| Key | Action |
|-----|--------|
| `y` / `Y` | Confirm |
| `n` / `N` / `Esc` | Cancel |

Inside the name prompt:

| Key | Action |
|-----|--------|
| `Enter` | Confirm |
| `Esc` | Cancel |

## Backup storage

Backups are stored in `~/.config/dd2-saves/`. Each backup consists of two files:

```
~/.config/dd2-saves/
├── 20260312-212200-Arisen.tar.gz   # compressed save files
└── 20260312-212200-Arisen.yaml     # metadata
```

The `tar.gz` contains all files from the `win64_save` directory
(`data000.bin`, `data00-1.bin`, `data001Slot.bin`).

The `yaml` metadata file looks like:

```yaml
timestamp: 2026-03-12T21:22:00Z
character_name: Arisen
filename: 20260312-212200-Arisen.tar.gz
```

## Restore safety

Restoring a backup **always** creates an automatic backup of the current save first,
named `[auto] pre-restore <character name>`. This means you can always undo a restore
by selecting the auto-backup from the list.

## Project structure

```
dd2-saves/
├── main.go                    # entry point
└── internal/
    ├── steam/steam.go         # Steam user discovery and VDF parsing
    ├── backup/backup.go       # backup create / list / restore / delete
    └── ui/ui.go               # bubbletea TUI model and views
```

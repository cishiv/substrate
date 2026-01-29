# substrate

A terminal note-taking app with wiki-link support and graph visualization. Built with Go and [Bubble Tea](https://github.com/charmbracelet/bubbletea).

![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)

## What it does

substrate manages a directory of markdown files. You navigate notes in a tree view, edit them with autocomplete for `[[wiki-links]]`, and visualize connections between notes in a graph.

Notes are plain markdown files on disk. No database, no lock-in.

## Features

**Tree navigation** with expand/collapse folders. Notes are sorted by modification time.

**Wiki-links** using `[[note-name]]` or `[[note-name|display text]]` syntax. Autocomplete suggestions appear as you type. Following a link to a non-existent note creates it.

**Graph view** shows how notes connect through links. Rebuilt automatically and on save.

**Markdown preview** rendered in the terminal via [Glamour](https://github.com/charmbracelet/glamour).

## Install

```sh
go install github.com/cishiv/substrate/cmd/notes@latest
```

Or build from source:

```sh
git clone https://github.com/cishiv/substrate
cd substrate
go build -o notes ./cmd/notes
```

## Usage

```sh
# Default notes directory (~/.notes)
notes

# Custom directory
notes -dir=/path/to/notes
```

## Configuration

The app looks for `config.yaml` in these locations:

1. Current directory
2. `$HOME/.config/substrate/`
3. `$HOME/.substrate/`

Environment variables with `NOTES_` prefix also work.

```yaml
notes_dir: /path/to/notes
```

## Keybindings

### Tree/List View

| Key | Action |
|-----|--------|
| `j` / `k` | Navigate up/down |
| `enter` | Open note or toggle folder |
| `n` | New note |
| `g` | Graph view |
| `/` | Search |
| `q` | Quit |

### Editor

| Key | Action |
|-----|--------|
| `ctrl+s` | Save |
| `ctrl+p` | Preview |
| `ctrl+o` | Follow wiki-link under cursor |
| `tab` / `shift+tab` | Cycle autocomplete |
| `esc` | Back to list |

### Preview

| Key | Action |
|-----|--------|
| `j` / `k` | Scroll |
| `e` | Edit |
| `esc` | Back |

## Project Structure

```
cmd/notes/          Entry point
internal/
  app/              Main model, screen routing
  screen/           Tree list, editor, preview, graph
  note/             Note struct, storage, tree state
  parser/           Wiki-link parsing
  graph/            Link graph and visualization
  config/           Config loading
  ui/               Styles, keybindings
```

## Dependencies

Built on the [Charm](https://charm.sh) stack:

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) for the TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles) for components
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) for styling
- [Glamour](https://github.com/charmbracelet/glamour) for markdown rendering

## License

MIT

# Hetree

**Hetree** is a fast, modern file manager TUI for your editor (Helix, Neovim, Vim, Kakoune) and terminal. It is built with Go and Bubble Tea, focusing on speed, aesthetics, and seamless integration.

![helix_nvim_setup](https://raw.githubusercontent.com/fayaz-modz/hetree/main/docs/images/helix_nvim.png)

## Features

- **Fast & Responsive**: Handles large directories with ease.
- **Editor Integration**: First-class support for Helix, Neovim, Vim, and Zellij.
- **Tmux Popup**: Designed to work perfectly in a floating Tmux popup.
- **Git Awareness**: Shows git status (coming soon) and file icons.
- **Operations**: Create, Rename, Delete (with confirm), Copy/Paste files.
- **Search**: Fuzzy search with `ctrl+n`/`ctrl+p` navigation.
- **Theming**: Fully configurable JSON themes (Catppuccin default).
- **Icons**: Nerd Font icons with file-type specific colors.

## Installation

go install github.com/yourusername/hetree/cmd/hetree@latest
```

### Build from Source

You can build the project manually using `make`.

```bash
# Clone the repository
git clone https://github.com/fayaz-modz/hetree.git
cd hetree

# Build binary
make build

# Install to $GOPATH/bin
make install

# Run in dev mode (go run)
make dev
```

## Usage

```bash
hetree [path]
```

**Flags**:
- `-a`: Show hidden files.
- `-r`: Output relative paths (useful for editor integration).
- `-f <path>`: Focus on a specific file/directory.

**Keybindings**:
- `j`/`k`: Navigate
- `h`/`l`: Collapse/Expand
- `Enter`: Open file (outputs path to stdout)
- `/`: Search
- `c`: Create file/folder
- `r`: Rename
- `d`: Delete (y/n)
- `y`: Yank (Copy)
- `x`: Cut
- `p`: Paste
- `H`: Toggle hidden files
- `g`/`G`: Top/Bottom

## Integration

- [Helix + NVim](docs/helix_integration.md)
- [Zellij](docs/zellij_integration.md)
- [Neovim](docs/neovim_integration.md)
- [Vim](docs/vim_integration.md)

## Configuration

Config file located at `~/.config/hetree/config.json`.

# Helix Editor Integration

To integrate `hetree` with Helix and Tmux, add the following keybindings to your `~/.config/helix/config.toml`.

## Floating Window with "Open on Select"

This command opens `hetree` in a popup. When you select a file and press Enter, it sends the `:e <file>` command back to Helix automatically.

```toml
[keys.normal.space]
e = ":sh tmux display-popup -E -w 80%% -h 80%% -d '#{pane_current_path}' 'tmux send-keys -t \"'$TMUX_PANE'\" \":e \" \"$(hetree)\" Enter'"
```
*(Note: `hetree` prints the selected path to stdout upon exit, which `$()` captures directly, avoiding temporary files.)*

### Key Features
- **H**: Toggle hidden files in `hetree`.
- **d**: Delete selected file (press 'y' to confirm).
- **Navigation**: Use j/k or arrow keys.
- **Search**: Press `/` to search.

## Flags
- `hetree -a`: Launch showing hidden files by default.

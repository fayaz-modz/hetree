# Zellij Integration

You can easily integrate `hetree` with [Zellij](https://zellij.dev/) using a floating pane.

## Configuration

Add the following to your Zellij `config.kdl` to create a keybinding (e.g., `Ctrl+o`) that opens `hetree` in a floating pane.

```kdl
keybinds {
    normal {
        bind "Ctrl o" {
            LaunchOrFocusPlugin "file:~/.config/zellij/plugins/strider.wasm" {
                floating true
                move_to_focused_tab true
            }
            // Better yet, run it as a command if you have hetree installed:
            Run "hetree" {
                args "-a" "-r"
                floating true
                close_on_exit true
                width "80%"
                height "80%"
                x "10%"
                y "10%"
            }
        }
    }
}
```

**Note**: Zellij's `Run` command captures the output, but currently, directly opening the file in the *current* pane from a floating command needs a plugin or specific Zellij action wrapping. 

However, a common workflow is using `hetree` to just browse/manage files. 

For **opening files**, complex interaction is required (like writing to a pipe that your shell reads). One effective method is using a small shell wrapper if you are in a shell session within Zellij:

```bash
# In your .zshrc or .bashrc
function h() {
    FILE=$(hetree -r -a)
    if [ -n "$FILE" ]; then
        ${EDITOR:-vim} "$FILE"
    fi
}
```

Then you can just run `h` to open `hetree`, pick a file, and edit it.

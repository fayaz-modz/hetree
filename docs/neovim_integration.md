# Neovim (Native Floating Window)

You can run `hetree` inside a Neovim floating terminal using `toggleterm.nvim` or native API.

## Using `toggleterm.nvim`

1. Install [toggleterm.nvim](https://github.com/akinsho/toggleterm.nvim).
2. Configure a custom terminal that runs `hetree`.

```lua
local Terminal  = require('toggleterm.terminal').Terminal

local hetree = Terminal:new({ 
    cmd = "hetree -r -a", 
    hidden = true, 
    direction = "float",
    float_opts = {
        border = "curved",
        width = 100,
        height = 30,
    },
    on_close = function(term)
        -- We need to capture the output. 
        -- toggleterm doesn't easily return detailed exit output directly cleanly without wrapper.
        -- A better approach is writing to a temp file or using native jobstart.
    end
})

function _hetree_toggle()
  hetree:toggle()
end

vim.api.nvim_set_keymap("n", "<leader>e", "<cmd>lua _hetree_toggle()<CR>", {noremap = true, silent = true})
```

## Native Lua Solution (Robust)
This solution runs `hetree`, captures the output path, and opens it.

```lua
local function hetree_float()
    local buf = vim.api.nvim_create_buf(false, true)
    local width = math.floor(vim.o.columns * 0.8)
    local height = math.floor(vim.o.lines * 0.8)
    local row = math.floor((vim.o.lines - height) / 2)
    local col = math.floor((vim.o.columns - width) / 2)

    local win = vim.api.nvim_open_win(buf, true, {
        relative = "editor",
        width = width,
        height = height,
        row = row,
        col = col,
        style = "minimal",
        border = "rounded"
    })

    -- Temp file to capture output
    local tmpfile = os.tmpname()

    vim.fn.termopen("hetree -r -a > " .. tmpfile, {
        on_exit = function(_, code, _)
            if code == 0 then
                local f = io.open(tmpfile, "r")
                if f then
                    local path = f:read("*l") -- read line
                    f:close()
                    os.remove(tmpfile)
                    
                    vim.api.nvim_win_close(win, true)
                    if path and path ~= "" then
                        vim.cmd("e " .. path)
                    end
                end
            else
                vim.api.nvim_win_close(win, true)
            end
        end
    })
    
    vim.cmd("startinsert")
end

vim.keymap.set('n', '<space>e', hetree_float, { noremap = true, silent = true })
```

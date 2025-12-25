# Vim Integration

For standard Vim (8.1+ with popup/terminal support), you can use a similar approach using `term_start`.

Add this to your `.vimrc`:

```vim
function! OpenHetree()
    let tmpfile = tempname()
    let cmd = 'hetree -r -a > ' . tmpfile
    
    call term_start(cmd, {
        \ 'hidden': 1,
        \ 'term_finish': 'close',
        \ 'exit_cb': function('s:HetreeCallback', [tmpfile])
        \ })
endfunction

function! s:HetreeCallback(tmpfile, channel, status)
    if filereadable(a:tmpfile)
        let path = readfile(a:tmpfile)
        if len(path) > 0
            execute 'edit ' . path[0]
        endif
        call delete(a:tmpfile)
    endif
endfunction

nnoremap <space>e :call OpenHetree()<CR>
```

*Note: This runs in a split terminal. For a floating window in pure Vim, complex `popup_create` with a terminal buffer is needed, which leverages standard terminal features similarly.*

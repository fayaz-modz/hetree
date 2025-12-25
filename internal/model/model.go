package model

import (
    "fmt"
	"path/filepath"
    "strings"
    "os"

	"hetree/internal/fs"
	"hetree/internal/ui"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
    "github.com/charmbracelet/lipgloss"
)

type Mode int

const (
	ModeNormal Mode = iota
	ModeCreate
    ModeSearch
    ModeRename
    ModeDeleteConfirm
)

type ClipboardOp int
const (
	OpCopy ClipboardOp = iota
	OpCut
)

type Clipboard struct {
	Path string
	Op   ClipboardOp
}

type Model struct {
	Root         *fs.Node
	Cursor       int
    YOffset      int // Scroll offset
	Selected     *fs.Node
	Width        int
	Height       int
	Quitting     bool
	VisibleItems []ui.VisibleItem
    
    Mode      Mode
    TextInput textinput.Model
    Clipboard Clipboard
    StatusMessage string
    
    ShowHidden bool
    IndentSize int
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

    // Handle input in non-normal modes
    if m.Mode != ModeNormal {
        // Special case: DeleteConfirm is effectively a modal, we handle it separate from TextInput modes
        if m.Mode == ModeDeleteConfirm {
             switch msg := msg.(type) {
             case tea.KeyMsg:
                 switch msg.String() {
                 case "y", "Y":
                     // Execute Delete
                     if m.Selected != nil {
                         if err := os.RemoveAll(m.Selected.Path); err != nil {
                             m.StatusMessage = "Error deleting: " + err.Error()
                         } else {
                             m.StatusMessage = "Deleted " + m.Selected.Name
                             // Refresh parent
                             if m.Selected.Parent != nil {
                                 m.Selected.Parent.LoadChildren()
                             }
                             m.Selected = nil // Clear selection reference
                             m.RecomputeVisibleNodes()
                         }
                     }
                     m.Mode = ModeNormal
                 case "n", "N", "esc":
                     m.StatusMessage = "Delete cancelled"
                     m.Mode = ModeNormal
                 }
             }
             return m, nil
        }
        
        // For Search mode, we want to update the tree live
        if m.Mode == ModeSearch {
           // We update textinput first to get new value
           m.TextInput, cmd = m.TextInput.Update(msg)
           
           // Recompute tree visibility
           m.RecomputeVisibleNodes()
           
           // Handle specific keys for navigation during search or exit
           switch msg := msg.(type) {
           case tea.KeyMsg:
               switch msg.String() {
               case "ctrl+n", "down":
                    if m.Cursor < len(m.VisibleItems)-1 {
                        m.Cursor++
                        if m.Cursor >= m.YOffset+m.Height {
                            m.YOffset++
                        }
                    }
               case "ctrl+p", "up":
                    if m.Cursor > 0 {
                        m.Cursor--
                        if m.Cursor < m.YOffset {
                            m.YOffset--
                        }
                    }
               case "esc":
                   // Cancel search
                   m.Mode = ModeNormal
                   m.TextInput.Reset()
                   m.TextInput.Blur()
                   m.RecomputeVisibleNodes() // Restore full view
                   return m, nil
               case "enter":
                   // Confirm search: exit mode, keep selection, jump to file in full tree
                   
                   // 1. Capture current node from filtered view
                   var targetNode *fs.Node
                   if m.Cursor < len(m.VisibleItems) {
                       targetNode = m.VisibleItems[m.Cursor].Node
                   }
                   
                   m.Mode = ModeNormal
                   m.TextInput.Reset()
                   m.TextInput.Blur()
                   
                   // 2. Ensure target's parents are expanded so it shows up in full view
                   if targetNode != nil {
                       p := targetNode.Parent
                       for p != nil {
                           p.Expanded = true
                           p = p.Parent
                       }
                       // Ensure root itself is expanded if it has this flag (usually implies showing children)
                       if m.Root != nil { m.Root.Expanded = true }
                   }

                   // 3. Recompute full view
                   m.RecomputeVisibleNodes()
                   
                   // 4. Find the target node's new index and move cursor there
                   if targetNode != nil {
                       found := false
                       for i, item := range m.VisibleItems {
                           if item.Node == targetNode {
                               m.Cursor = i
                               found = true
                               break
                           }
                       }
                       // If found, ensure visible
                       if found {
                           if m.Cursor < m.YOffset {
                               m.YOffset = m.Cursor
                           } else if m.Cursor >= m.YOffset+m.Height {
                               m.YOffset = m.Cursor - m.Height + 1
                           }
                       }
                   }
                   return m, nil
               }
           }
           
           // Clamp cursor after filtering (in case list shrank)
           if m.Cursor >= len(m.VisibleItems) && len(m.VisibleItems) > 0 {
               m.Cursor = len(m.VisibleItems) - 1
           }
           return m, cmd
        }

        // Generic text input handling for Create/Rename
        switch msg := msg.(type) {
        case tea.KeyMsg:
            switch msg.String() {
            case "esc":
                m.Mode = ModeNormal
                m.TextInput.Blur()
                m.TextInput.Reset()
                return m, nil
            case "enter":
                // Execute action
                value := m.TextInput.Value()
                if m.Mode == ModeCreate {
                    // Logic to create file/folder
                    baseItem := m.VisibleItems[m.Cursor]
                    baseNode := baseItem.Node
                    basePath := baseNode.Path
                    if !baseNode.IsDir {
                         if baseNode.Parent != nil {
                             basePath = baseNode.Parent.Path
                         } else {
                             basePath = filepath.Dir(baseNode.Path)
                         }
                    }
                    
                    if err := fs.CreatePath(basePath, value); err != nil {
                        m.StatusMessage = "Error creating: " + err.Error()
                    } else {
                        m.StatusMessage = "Created " + value
                        // Refresh tree
                         if baseNode.IsDir {
                             baseNode.LoadChildren()
                         } else if baseNode.Parent != nil {
                             baseNode.Parent.LoadChildren()
                         }
                         m.RecomputeVisibleNodes()
                    }
                } else if m.Mode == ModeRename {
                    // Rename logic
                    item := m.VisibleItems[m.Cursor] 
                    node := item.Node
                    
                    dir := filepath.Dir(node.Path)
                    newPath := filepath.Join(dir, value)
                    if err := fs.Move(node.Path, newPath); err == nil {
                        m.StatusMessage = "Renamed " + node.Name + " to " + value
                        // Success
                        // Refresh parent
                         if node.Parent != nil {
                             node.Parent.LoadChildren()
                         }
                         m.RecomputeVisibleNodes()
                    } else {
                        m.StatusMessage = "Error renaming: " + err.Error()
                    }
                }
                
                m.Mode = ModeNormal
                m.TextInput.Reset()
                m.TextInput.Blur()
                return m, nil
            }
        }
        m.TextInput, cmd = m.TextInput.Update(msg)
        return m, cmd
    }

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.Quitting = true
			return m, tea.Quit
        
        case "H": // Toggle hidden files
            m.ShowHidden = !m.ShowHidden
            m.RecomputeVisibleNodes()
            return m, nil

        case "d": // Delete
            if m.Cursor < len(m.VisibleItems) {
                node := m.VisibleItems[m.Cursor].Node
                m.Selected = node // Store for deletion context
                m.Mode = ModeDeleteConfirm
                m.StatusMessage = fmt.Sprintf("Delete %s? (y/n)", node.Name)
            }
            return m, nil

		case "c":
            m.Mode = ModeCreate
            m.TextInput.Focus()
            m.TextInput.Placeholder = ""
            return m, nil
        
        case "r":
            if m.Cursor < len(m.VisibleItems) {
                m.Mode = ModeRename
                m.TextInput.Focus()
                node := m.VisibleItems[m.Cursor].Node
                m.TextInput.SetValue(node.Name)
                m.TextInput.Placeholder = ""
            }
            return m, nil
            
        case "/":
            m.Mode = ModeSearch
            m.TextInput.Focus()
            m.TextInput.Placeholder = ""
            return m, nil

		case "down", "j":
			if m.Cursor < len(m.VisibleItems)-1 {
				m.Cursor++
                if m.Cursor >= m.YOffset+m.Height {
                    m.YOffset++
                }
			}

		case "up", "k":
			if m.Cursor > 0 {
				m.Cursor--
                if m.Cursor < m.YOffset {
                    m.YOffset--
                }
			}
            
        case "g":
             m.Cursor = 0
             m.YOffset = 0
             
        case "G", "end":
             m.Cursor = len(m.VisibleItems) - 1
             if len(m.VisibleItems) > m.Height {
                 m.YOffset = len(m.VisibleItems) - m.Height
             } else {
                 m.YOffset = 0
             }

		case "right", "l":
            if m.Cursor < len(m.VisibleItems) {
                node := m.VisibleItems[m.Cursor].Node
                if node.IsDir && !node.Expanded {
                    node.Expanded = true
                    if len(node.Children) == 0 {
                        node.LoadChildren()
                    }
                    m.RecomputeVisibleNodes()
                }
            }

		case "left", "h":
            if m.Cursor < len(m.VisibleItems) {
                node := m.VisibleItems[m.Cursor].Node
                if node.IsDir && node.Expanded {
                    node.Expanded = false
                    m.RecomputeVisibleNodes()
                } else if node.Parent != nil {
                    // Navigate to parent
                    // Find parent index
                    for i, item := range m.VisibleItems {
                        if item.Node == node.Parent {
                            m.Cursor = i
                            if m.Cursor < m.YOffset {
                                m.YOffset = m.Cursor
                            } else if m.Cursor >= m.YOffset+m.Height {
                                m.YOffset = m.Cursor - m.Height + 1
                            }
                            break
                        }
                    }
                }
            }

        case "y":
            if m.Cursor < len(m.VisibleItems) {
                node := m.VisibleItems[m.Cursor].Node
                m.Clipboard = Clipboard{
                    Path: node.Path,
                    Op:   OpCopy,
                }
                m.StatusMessage = "Yanked " + node.Name
            }
        case "x": // Cut
            if m.Cursor < len(m.VisibleItems) {
                node := m.VisibleItems[m.Cursor].Node
                m.Clipboard = Clipboard{
                    Path: node.Path,
                    Op:   OpCut,
                }
                m.StatusMessage = "Cut " + node.Name
            }
        case "p": // Paste
            if m.Clipboard.Path != "" && m.Cursor < len(m.VisibleItems) {
                 destNode := m.VisibleItems[m.Cursor].Node
                 destPath := destNode.Path
                 if !destNode.IsDir {
                     destPath = filepath.Dir(destPath)
                 }
                 
                 targetName := filepath.Base(m.Clipboard.Path)
                 targetPath := filepath.Join(destPath, targetName)
                 
                 var err error
                 if m.Clipboard.Op == OpCopy {
                     err = fs.Copy(m.Clipboard.Path, targetPath)
                 } else {
                     err = fs.Move(m.Clipboard.Path, targetPath)
                 }
                 
                 if err == nil {
                     if destNode.IsDir {
                         destNode.LoadChildren()
                     } else if destNode.Parent != nil {
                         destNode.Parent.LoadChildren()
                     }
                     m.RecomputeVisibleNodes()
                     
                     if m.Clipboard.Op == OpCut {
                         m.Clipboard = Clipboard{} // Clear after move
                         m.StatusMessage = "Moved " + targetName
                     } else {
                         m.StatusMessage = "Pasted " + targetName
                     }
                 }
            }

		case "enter":
            if m.Cursor < len(m.VisibleItems) {
                item := m.VisibleItems[m.Cursor]
			    m.Selected = item.Node
                if !m.Selected.IsDir {
			        return m, tea.Quit
                }
                // Toggle expand if dir
                if m.Selected.IsDir {
                   m.Selected.Expanded = !m.Selected.Expanded
                   if m.Selected.Expanded && len(m.Selected.Children) == 0 {
                       m.Selected.LoadChildren()
                   }
                   m.RecomputeVisibleNodes()
                }
            }
		}
	}
	return m, nil
}

func (m Model) View() string {
    // Offset calculation for scrolling
    // This is a simple scrolling logic
    // We need to keep this stateful, but Model is a value receiver in View?
    // Wait, Model is passed by value to View/Update. 
    // We need to store Offset in the model struct.
    // I missed adding Offset to the struct. I will add it now.
    
    // For now let's just use a calculated offset based on cursor to keep selected in middle or visible.
    // But better to store it.
    
	if m.Quitting {
		return ""
	}
    
    // Pass to UI
    // Pass to UI
    treeView := ui.RenderVisibleItems(m.VisibleItems, m.Cursor, m.Width, m.Height, m.YOffset)
    
    var view strings.Builder
    
    // Search/Input Bar on top if active
    // Search/Input Bar on top if active
    if m.Mode == ModeSearch || m.Mode == ModeCreate || m.Mode == ModeRename {
         var title string
         var borderColor string
         
         switch m.Mode {
         case ModeSearch:
             title = "SEARCH"
             borderColor = "#fab387" // Peach
         case ModeCreate:
             title = "CREATE"
             borderColor = "#a6e3a1" // Green
         case ModeRename:
             title = "RENAME"
             borderColor = "#f9e2af" // Yellow
         }
         
         // Style for the container
         boxStyle := lipgloss.NewStyle().
             Border(lipgloss.RoundedBorder()).
             BorderForeground(lipgloss.Color(borderColor)).
             Padding(0, 1).
             Width(m.Width - 2)
         
         titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(borderColor)).Bold(true)
         
         inputView := fmt.Sprintf("%s %s", titleStyle.Render(title), m.TextInput.View())
         view.WriteString(boxStyle.Render(inputView))
         view.WriteString("\n")
    } else if m.Mode == ModeDeleteConfirm {
        // Confirmation Box
        style := lipgloss.NewStyle().
             Border(lipgloss.RoundedBorder()).
             BorderForeground(lipgloss.Color("#f38ba8")). // Red
             Padding(0, 1).
             Align(lipgloss.Center).
             Width(m.Width - 2)
        
        view.WriteString(style.Render(m.StatusMessage))
        view.WriteString("\n")
    }
    
    view.WriteString(treeView)
    
    if m.StatusMessage != "" && m.Mode == ModeNormal {
         view.WriteString("\n")
         view.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#a6adc8")).Render(m.StatusMessage))
    }
    
    return view.String()
}

// RecomputeVisibleNodes flattens the tree based on Expanded state and optional filter
func (m *Model) RecomputeVisibleNodes() {
    m.VisibleItems = make([]ui.VisibleItem, 0)
    filter := ""
    if m.Mode == ModeSearch {
        filter = strings.ToLower(m.TextInput.Value())
    }
    
    if m.Root != nil {
        // Root has no prefix
        m.addNodeToVisible(m.Root, filter, "", "")
    }
}

func (m *Model) addNodeToVisible(node *fs.Node, filter string, currentPrefix string, nextLevelPrefix string) {
    // Hidden file check
    if !m.ShowHidden && strings.HasPrefix(node.Name, ".") && node != m.Root {
        // Skip unless it matches filter explicitly? 
        // Typically if hidden is off, we don't show result even if matches.
        return
    }

    // CurrentPrefix: The prefix for THIS node's line (e.g. "│   ├── ")
    // NextLevelPrefix: The prefix for this node's CHILDREN (e.g. "│   │   ")
    
    match := true
    if filter != "" {
        match = matchesFilter(node, filter)
    }
    
    if match || (filter != "" && hasMatchingChildren(node, filter)) {
        item := ui.VisibleItem{
            Node: node,
            Prefix: currentPrefix,
        }
        m.VisibleItems = append(m.VisibleItems, item)
        
        isExpanded := node.Expanded
        if filter != "" {
            isExpanded = true 
            if node.IsDir && len(node.Children) == 0 {
                node.LoadChildren()
            }
        }
        
        if node.IsDir && isExpanded {
            var childrenToProcess []*fs.Node
            if filter == "" {
                childrenToProcess = node.Children
            } else {
                 for _, child := range node.Children {
                     if matchesFilter(child, filter) || hasMatchingChildren(child, filter) {
                         childrenToProcess = append(childrenToProcess, child)
                     }
                 }
            }
            
            for i, child := range childrenToProcess {
                isLast := i == len(childrenToProcess)-1
                
                // Dynamic connector generation based on IndentSize
                // IndentSize should be at least 2.
                indent := m.IndentSize
                if indent < 2 {
                    indent = 2
                }
                
                // Construct standard parts
                // "├── " is 4 chars. "│   " is 4 chars.
                // If indent is 2: "├─" and "│ "
                // Logic: 
                // Connector: "├" + "─" * (indent-1) + " " if we want space? 
                // Actually standard is "├── " (3 chars + space?) No, "├── " is used.
                // Let's replicate standard "tree" command behavior but scaled.
                // Standard (4 spaces): "|   ", "|-- ", "`-- "
                // Modern fonts use: "│   ", "├── ", "└── "
                //
                // If indent=2: "│ ", "├─", "└─"
                
                var connector, childNextPrefix string
                
                // Construct logic:
                // Indent 2: └─ 
                // Indent 4: └── 
                
                numDashes := indent - 2
                if numDashes < 0 { numDashes = 0 }
                dashesStr := strings.Repeat("─", numDashes)
                
                 if isLast {
                    connector = "└" + dashesStr + "─ "
                    childNextPrefix = strings.Repeat(" ", indent)
                } else {
                    connector = "├" + dashesStr + "─ "
                    childNextPrefix = "│" + strings.Repeat(" ", indent-1)
                }

                m.addNodeToVisible(child, filter, nextLevelPrefix + connector, nextLevelPrefix + childNextPrefix)
            }
        }
    }
}

func matchesFilter(node *fs.Node, filter string) bool {
    return strings.Contains(strings.ToLower(node.Name), filter)
}

func hasMatchingChildren(node *fs.Node, filter string) bool {
    // Optimization: if we already loaded children, check them.
    // If NOT loaded, we might need to load them to search? 
    // "ripgrep style" implies searching content, but "show folders" implies tree search.
    // Deep search is expensive. For now, we only search LOADED children or load if we want deep search.
    // Given the request "uses ripgrep or something... should show folders", 
    // let's stick to simple loaded tree search for performance first.
    // If the user wants a find command, that's different.
    // Assuming "filter" means filtering the current tree context.
    
    if !node.IsDir {
        return false
    }
    
    // We must load children to check them for filtering if we want a true filter experience
    if len(node.Children) == 0 {
        // If we want deep filter, we'd load here. 
        // Let's avoid auto-loading everything for now unless the user has expanded it?
        // Actually, "auto-showing" folders implies we should check. 
        // But doing this recursively could be huge.
        // Let's rely on standard traversal: Only check if Node itself matches or if we are already traversing.
        return false 
    }
    
    for _, child := range node.Children {
        if matchesFilter(child, filter) || hasMatchingChildren(child, filter) {
            return true
        }
    }
    return false
}

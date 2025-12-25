package ui

import (
	"fmt"
	"strings"

	"hetree/internal/config"
	"hetree/internal/fs"
	"hetree/internal/icons"

	"github.com/charmbracelet/lipgloss"
)

var (
	SelectedStyle  lipgloss.Style
	DirectoryStyle lipgloss.Style
	FileStyle      lipgloss.Style
	IconStyle      lipgloss.Style
    TreeTreeStyle  lipgloss.Style
    CurrentConfig  config.Config
)

type VisibleItem struct {
    Node   *fs.Node
    Prefix string
}

func InitStyles(cfg config.Config) {
    CurrentConfig = cfg
	SelectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(cfg.Theme.SelectedColor)).
            Background(lipgloss.Color(cfg.Theme.SelectedBackground)).
			Bold(true)

	DirectoryStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(cfg.Theme.DirectoryColor)).
			Bold(true)

	FileStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(cfg.Theme.FileColor))

	IconStyle = lipgloss.NewStyle()

    // Fallback if not in config (for old configs)
    treeColor := cfg.Theme.TreeTreeColor
    if treeColor == "" {
        treeColor = "#585b70"
    }

    TreeTreeStyle = lipgloss.NewStyle().
            Foreground(lipgloss.Color(treeColor))
}

// RenderTree returns the string representation of the tree
func RenderTree(root *fs.Node, cursor int, offset int, height int) string {
	var sb strings.Builder

	// Flatten the visible tree first (this should probably be done in Update, but for now...)
	// Actually, the model should pass us the visible nodes.
	// But let's assume we get a slice of visible nodes for simplicity in the View.

	// Wait, to render correctly with cursor, we need the flat list.
	// Let's assume the Model does the flattening.
	// We'll change the signature to take a list of visible nodes.
	return sb.String()
}

func RenderVisibleItems(items []VisibleItem, cursor int, width int, height int, yOffset int) string {
	var sb strings.Builder

	end := yOffset + height
	if end > len(items) {
		end = len(items)
	}
	
    // Simple verification check
	if yOffset >= len(items) {
		yOffset = 0 // Reset if out of bounds (shouldn't happen with correct logic)
	}

    // Safety check if empty
    if len(items) == 0 {
        return ""
    }

	visibleSlice := items[yOffset:end]

	for i, item := range visibleSlice {
		rowIndex := yOffset + i
		isCursor := rowIndex == cursor

		line := renderItem(item, isCursor, width)

		if isCursor {
            // Apply full width background
			line = SelectedStyle.Width(width).Render(" " + line)
		} else {
			line = " " + line
		}

		sb.WriteString(line + "\n")
	}

	return sb.String()
}

func renderItem(item VisibleItem, selected bool, maxWidth int) string {
    // Determine icon
	iconStr, iconColor := icons.GetIcon(item.Node.Name, item.Node.IsDir, item.Node.Expanded)
    
	style := FileStyle
	if item.Node.IsDir {
		style = DirectoryStyle
	}

	// Uses prefix (ASCII guides) from item
    prefixStr := item.Prefix
    nameStr := item.Node.Name
    
    // Apply styling
    tStyle := TreeTreeStyle
    
    // Create new style for this icon using its color
    iStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(iconColor))
    
    nStyle := style
    
    if selected {
        selBg := lipgloss.Color(CurrentConfig.Theme.SelectedBackground)
        tStyle = tStyle.Copy().Background(selBg)
        iStyle = iStyle.Copy().Background(selBg) // Keep fg color, add bg
        nStyle = nStyle.Copy().Background(selBg)
    }

    gap := " "
    if selected {
        gap = lipgloss.NewStyle().Background(lipgloss.Color(CurrentConfig.Theme.SelectedBackground)).Render(" ")
    }
    
    // --- Ellipsis Calculation ---
    // 1. Render static parts to know their width
    // Note: Render() adds ANSI codes, we need Visual Width.
    // We can measure base strings since styling usually doesn't increase width (unless bold sometimes? usually fine in monospace)
    // Safest is to measure the content strings via lipgloss.Width which strips ANSI.
    
    pWidth := lipgloss.Width(prefixStr)
    iWidth := lipgloss.Width(iconStr)
    gWidth := lipgloss.Width(gap)
    
    // Extra padding often added by lipgloss styling or the leading space in RenderVisibleItems?
    // In RenderVisibleItems: line = " " + line (or styled space) -> +1
    // So available for Name is: maxWidth - 1 - pWidth - iWidth - gWidth
    
    availableWidth := maxWidth - 1 - pWidth - iWidth - gWidth
    
    if availableWidth > 0 && lipgloss.Width(nameStr) > availableWidth {
        // Truncate
        if availableWidth > 3 {
             // Try to be smart? Just simple cut
             // Handling multi-byte chars properly requires runewidth or similar, lipgloss handles this?
             // Using simple string slicing on runewidth logic is tedious without helper.
             // Assume typical english/code for now or simple Rune slice.
             runes := []rune(nameStr)
             // This is a rough approx, doesn't account for double-wide chars perfectly, but often sufficient.
             // Better: Iterate and sum widths.
             
             // Efficient truncation loop:
             w := 0
             truncIndex := 0
             for i, r := range runes {
                 rw := lipgloss.Width(string(r))
                 if w + rw > availableWidth - 1 { // -1 for ellipsis char "…" (1 char width usually)
                     break
                 }
                 w += rw
                 truncIndex = i + 1
             }
             nameStr = string(runes[:truncIndex]) + "…"
        }
    }
    // ----------------------------

	return fmt.Sprintf("%s%s%s%s", tStyle.Render(prefixStr), iStyle.Render(iconStr), gap, nStyle.Render(nameStr))
}


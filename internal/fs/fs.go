package fs

import (
	"os"
	"path/filepath"
	"sort"
    "strings"
)

// Node represents a file or directory in the tree
type Node struct {
	Name     string
	Path     string
	IsDir    bool
	Children []*Node
	Parent   *Node
	Expanded bool
	// Meta info for icons/theming later
	Ext string
}

// LoadTree loads the file tree from the given path.
// deep: if true, recursively loads all children (careful with large dirs)
// For now, we'll implement lazy loading logic where we only load immediate children
// unless specified otherwise, but for the basic requirement, let's load what's needed.
func LoadTree(path string) (*Node, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return nil, err
	}

	root := &Node{
		Name:     info.Name(),
		Path:     absPath,
		IsDir:    info.IsDir(),
		Expanded: true, // Root is always expanded
	}

	if root.IsDir {
		if err := root.LoadChildren(); err != nil {
			return nil, err
		}
	}

	return root, nil
}

// LoadChildren populates the Children slice of a directory node
func (n *Node) LoadChildren() error {
	entries, err := os.ReadDir(n.Path)
	if err != nil {
		return err
	}

	n.Children = make([]*Node, 0, len(entries))

	for _, entry := range entries {
		childPath := filepath.Join(n.Path, entry.Name())
		child := &Node{
			Name:   entry.Name(),
			Path:   childPath,
			IsDir:  entry.IsDir(),
			Parent: n,
			Ext:    filepath.Ext(entry.Name()),
		}
		n.Children = append(n.Children, child)
	}

	// Sort children: directories first, then files
	sort.Slice(n.Children, func(i, j int) bool {
		if n.Children[i].IsDir != n.Children[j].IsDir {
			return n.Children[i].IsDir
		}
		return n.Children[i].Name < n.Children[j].Name
	})

	return nil
}

// FindNode finds a node by path recursively
func (n *Node) FindNode(path string) *Node {
	if n.Path == path {
		return n
	}
	for _, child := range n.Children {
		if found := child.FindNode(path); found != nil {
			return found
		}
	}
	return nil
}

// RestoreState expands nodes based on the persisted state
func (n *Node) RestoreState(expandedPaths map[string]bool) {
    if expandedPaths[n.Path] {
        n.Expanded = true
        if n.IsDir && len(n.Children) == 0 {
            n.LoadChildren()
        }
    }
    
    // If expanded, recurse into children
    if n.Expanded {
        // We need to load children first if we want to restore their state
        // But LoadChildren is already called above if expanded.
        // However, if we just set Expanded=true, we need to make sure children are loaded so we can traverse them.
        // If they were already loaded (e.g. root), this is fine.
        
        for _, child := range n.Children {
            if child.IsDir {
                child.RestoreState(expandedPaths)
            }
        }
    }
}

// ExpandToPath expands the tree to reveal the given path
// Returns true if found, and updates the Expanded state of parents
func (n *Node) ExpandToPath(targetPath string) bool {
    // Exact match
    if n.Path == targetPath {
        return true
    }
    
    // If directory, check children
    if n.IsDir {
        // Optimistic check: is targetPath inside n.Path?
        if !strings.HasPrefix(targetPath, n.Path) {
             return false
        }
        
        // Ensure children are loaded
        if len(n.Children) == 0 {
            n.LoadChildren() // ignore error, best effort
        }
        
        for _, child := range n.Children {
            if child.ExpandToPath(targetPath) {
                n.Expanded = true
                return true
            }
        }
    }
    
    return false
}

// CollectExpandedPaths traverses the tree and returns a map of expanded directory paths
func (n *Node) CollectExpandedPaths(expanded map[string]bool) {
    if n.IsDir && n.Expanded {
        expanded[n.Path] = true
        for _, child := range n.Children {
            child.CollectExpandedPaths(expanded)
        }
    }
}

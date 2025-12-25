package fs

import (
	"os"
	"path/filepath"
	"strings"
)

// CreatePath creates a file or directory at baseDir/inputPath
// inputPath ending in / means directory
func CreatePath(baseDir string, inputPath string) error {
    fullPath := filepath.Join(baseDir, inputPath)
    
    if strings.HasSuffix(inputPath, "/") {
        // Create directory
        return os.MkdirAll(fullPath, 0755)
    }
    
    // Create file
    // First ensure parent dir exists
    parent := filepath.Dir(fullPath)
    if err := os.MkdirAll(parent, 0755); err != nil {
        return err
    }
    
    f, err := os.Create(fullPath)
    if err != nil {
        return err
    }
    return f.Close()
}

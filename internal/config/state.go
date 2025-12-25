package config

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// State represents the persisted state for a directory
type State struct {
	ExpandedPaths map[string]bool `json:"expanded_paths"`
}

// GetStatePath returns the path to the state file for a given root directory
func GetStatePath(rootDir string) string {
	hash := md5.Sum([]byte(rootDir))
	filename := fmt.Sprintf("hetree_state_%x.json", hash)
	return filepath.Join(os.TempDir(), filename)
}

// LoadState loads the state for the given root directory
func LoadState(rootDir string) (State, error) {
	path := GetStatePath(rootDir)
	file, err := os.Open(path)
	if err != nil {
		return State{ExpandedPaths: make(map[string]bool)}, err
	}
	defer file.Close()

	var state State
	if err := json.NewDecoder(file).Decode(&state); err != nil {
		return State{ExpandedPaths: make(map[string]bool)}, err
	}
    // ensure map is not nil
    if state.ExpandedPaths == nil {
        state.ExpandedPaths = make(map[string]bool)
    }
	return state, nil
}

// SaveState saves the state for the given root directory
func SaveState(rootDir string, expandedPaths map[string]bool) error {
	path := GetStatePath(rootDir)
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	state := State{ExpandedPaths: expandedPaths}
	return json.NewEncoder(file).Encode(state)
}

package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	Theme   Theme   `json:"theme"`
	Icons   Icons   `json:"icons"`
    IndentSize int  `json:"indent_size"`
}

type Theme struct {
	SelectedColor       string `json:"selected_color"`        // Foreground for selected item
    SelectedBackground  string `json:"selected_background"`   // Background for selected item
    Background          string `json:"background"`            // Global background
	DirectoryColor      string `json:"directory_color"`       // Directory icon/text
	FileColor           string `json:"file_color"`            // File icon/text
    TreeTreeColor       string `json:"tree_tree_color"`       // Tree guides color
}

type Icons struct {
    // Basic mapping for now
	DefaultFile string `json:"default_file"`
	Directory   string `json:"directory"`
    OpenedDir   string `json:"opened_dir"`
}

func DefaultConfig() Config {
	return Config{
		Theme: Theme{
            SelectedColor:      "#cdd6f4", // Text (on selection)
            SelectedBackground: "#313244", // Surface0
            Background:         "#1e1e2e", // Base
			DirectoryColor:     "#89b4fa", // Blue
			FileColor:          "#cdd6f4", // Text
            TreeTreeColor:      "#585b70", // Surface2 or Overlay0 (dimmed)
		},
		Icons: Icons{
			DefaultFile: " ",
			Directory:   " ",
            OpenedDir:   " ",
		},
        IndentSize: 2,
	}
}

func LoadConfig() (Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return DefaultConfig(), err
	}
    
    configPath := filepath.Join(home, ".config", "hetree", "config.json")
    
    file, err := os.Open(configPath)
    if err != nil {
        if os.IsNotExist(err) {
            return DefaultConfig(), nil
        }
        return DefaultConfig(), err
    }
    defer file.Close()
    
    var config Config
    if err := json.NewDecoder(file).Decode(&config); err != nil {
        return DefaultConfig(), err
    }
    
    return config, nil
}

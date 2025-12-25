package icons

import (
	"path/filepath"
	"strings"
)

type IconInfo struct {
	Glyph string
	Color string
}

// Default colors
const (
    clrBlue       = "#61afef"
    clrGreen      = "#98c379"
    clrYellow     = "#e5c07b"
    clrOrange     = "#d19a66"
    clrRed        = "#e06c75"
    clrPurple     = "#c678dd"
    clrCyan       = "#56b6c2"
    clrWhite      = "#abb2bf"
    clrGray       = "#5c6370"
    clrPink       = "#f92672"
)

var iconExts = map[string]IconInfo{
    // Programming Languages & Frameworks
	"go":         {Glyph: "", Color: clrCyan},
	"py":         {Glyph: "", Color: clrYellow},
	"js":         {Glyph: "", Color: clrYellow},
	"ts":         {Glyph: "", Color: clrBlue},
	"tsx":        {Glyph: "", Color: clrBlue},
	"jsx":        {Glyph: "", Color: clrYellow},
	"html":       {Glyph: "", Color: clrOrange},
	"css":        {Glyph: "", Color: clrBlue},
	"scss":       {Glyph: "", Color: clrPink},
	"sass":       {Glyph: "", Color: clrPink},
	"less":       {Glyph: "", Color: clrPink},
	"json":       {Glyph: "", Color: clrYellow},
	"xml":        {Glyph: "", Color: clrGreen},
	"yaml":       {Glyph: "", Color: clrRed},
	"yml":        {Glyph: "", Color: clrRed},
	"toml":       {Glyph: "", Color: clrGray},
	"ini":        {Glyph: "", Color: clrGray},
	"conf":       {Glyph: "", Color: clrGray},
	"c":          {Glyph: "", Color: clrBlue},
	"cpp":        {Glyph: "", Color: clrBlue},
	"h":          {Glyph: "", Color: clrPurple},
	"hpp":        {Glyph: "", Color: clrPurple},
	"rs":         {Glyph: "", Color: clrOrange},
	"java":       {Glyph: "", Color: clrRed},
	"kt":         {Glyph: "", Color: clrPurple},
	"kts":        {Glyph: "", Color: clrPurple},
	"scala":      {Glyph: "", Color: clrRed},
	"php":        {Glyph: "", Color: clrPurple},
	"rb":         {Glyph: "", Color: clrRed},
	"erb":        {Glyph: "", Color: clrRed},
	"gem":        {Glyph: "", Color: clrRed},
	"lua":        {Glyph: "", Color: clrBlue},
	"pl":         {Glyph: "", Color: clrBlue},
    "pm":         {Glyph: "", Color: clrBlue},
	"sh":         {Glyph: "", Color: clrGreen},
	"bash":       {Glyph: "", Color: clrGreen},
	"zsh":        {Glyph: "", Color: clrGreen},
    "fish":       {Glyph: "", Color: clrGreen},
	"vim":        {Glyph: "", Color: clrGreen},
    "nvim":       {Glyph: "", Color: clrGreen},
	"cs":         {Glyph: "", Color: clrBlue},
	"fs":         {Glyph: "", Color: clrBlue},
	"fsx":        {Glyph: "", Color: clrBlue},
    "vb":         {Glyph: "", Color: clrBlue},
	"swift":      {Glyph: "", Color: clrOrange},
	"dart":       {Glyph: "", Color: clrBlue},
	"el":         {Glyph: "", Color: clrPurple},
	"clj":        {Glyph: "", Color: clrGreen},
	"cljs":       {Glyph: "", Color: clrGreen},
    "edn":        {Glyph: "", Color: clrGreen},
	"hs":         {Glyph: "", Color: clrPurple},
	"erl":        {Glyph: "", Color: clrRed},
    "hrl":        {Glyph: "", Color: clrRed},
	"ex":         {Glyph: "", Color: clrPurple},
	"exs":        {Glyph: "", Color: clrPurple},
    "eex":        {Glyph: "", Color: clrPurple},
	"elm":        {Glyph: "", Color: clrBlue},
    "groovy":     {Glyph: "", Color: clrBlue},
    "gradle":     {Glyph: "", Color: clrBlue},
    "sol":        {Glyph: "ﲹ", Color: clrGray},
    
    // Web & Assets
    "vue":        {Glyph: "﵂", Color: clrGreen},
    "svelte":     {Glyph: "", Color: clrOrange},
    "astro":      {Glyph: "🚀", Color: clrOrange},
    "graphql":    {Glyph: "", Color: clrPink},
    "gql":        {Glyph: "", Color: clrPink},
    "prisma":     {Glyph: "", Color: clrWhite},
    "sql":        {Glyph: "", Color: clrYellow},
    "db":         {Glyph: "", Color: clrYellow},
    "sqlite":     {Glyph: "", Color: clrYellow},

    // Documents
	"md":         {Glyph: "", Color: clrWhite},
    "markdown":   {Glyph: "", Color: clrWhite},
	"txt":        {Glyph: "", Color: clrGray},
	"pdf":        {Glyph: "", Color: clrRed},
    "doc":        {Glyph: "", Color: clrBlue},
    "docx":       {Glyph: "", Color: clrBlue},
    "xls":        {Glyph: "", Color: clrGreen},
    "xlsx":       {Glyph: "", Color: clrGreen},
    "ppt":        {Glyph: "", Color: clrOrange},
    "pptx":       {Glyph: "", Color: clrOrange},
    "csv":        {Glyph: "", Color: clrGreen},
    "odt":        {Glyph: "", Color: clrBlue},
    "epub":       {Glyph: "", Color: clrGray},

    // Archives
	"zip":        {Glyph: "", Color: clrYellow},
	"tar":        {Glyph: "", Color: clrYellow},
	"gz":         {Glyph: "", Color: clrYellow},
    "xz":         {Glyph: "", Color: clrYellow},
    "bz2":        {Glyph: "", Color: clrYellow},
    "7z":         {Glyph: "", Color: clrYellow},
    "rar":        {Glyph: "", Color: clrYellow},
    "jar":        {Glyph: "", Color: clrRed},
    "war":        {Glyph: "", Color: clrRed},

    // Media
	"jpg":        {Glyph: "", Color: clrPurple},
	"jpeg":       {Glyph: "", Color: clrPurple},
	"png":        {Glyph: "", Color: clrPurple},
	"gif":        {Glyph: "", Color: clrPurple},
	"bmp":        {Glyph: "", Color: clrPurple},
	"tiff":       {Glyph: "", Color: clrPurple},
	"ico":        {Glyph: "", Color: clrYellow},
	"svg":        {Glyph: "", Color: clrOrange},
    "webp":       {Glyph: "", Color: clrPurple},
	"mp3":        {Glyph: "", Color: clrCyan},
	"wav":        {Glyph: "", Color: clrCyan},
    "flac":       {Glyph: "", Color: clrCyan},
    "ogg":        {Glyph: "", Color: clrCyan},
    "m4a":        {Glyph: "", Color: clrCyan},
	"mp4":        {Glyph: "", Color: clrPurple},
	"mkv":        {Glyph: "", Color: clrPurple},
    "mov":        {Glyph: "", Color: clrPurple},
    "avi":        {Glyph: "", Color: clrPurple},
    "webm":       {Glyph: "", Color: clrPurple},

    // Config & System
	"dockerfile": {Glyph: "", Color: clrBlue},
	"gitignore":  {Glyph: "", Color: clrOrange},
	"makefile":   {Glyph: "", Color: clrGray},
    "cmake":      {Glyph: "", Color: clrGray},
    "mod":        {Glyph: "", Color: clrCyan},
    "sum":        {Glyph: "", Color: clrCyan},
    "log":        {Glyph: "", Color: clrGray},
    "lock":       {Glyph: "", Color: clrRed},
}

var iconNames = map[string]IconInfo{
	"dockerfile":       {Glyph: "", Color: clrBlue},
	"makefile":         {Glyph: "", Color: clrGray},
    "gnumakefile":      {Glyph: "", Color: clrGray},
	"license":          {Glyph: "", Color: clrYellow},
	"license.md":       {Glyph: "", Color: clrYellow},
	"license.txt":      {Glyph: "", Color: clrYellow},
	"readme":           {Glyph: "", Color: clrWhite},
	"readme.md":        {Glyph: "", Color: clrWhite},
    "changelog":        {Glyph: "", Color: clrRed},
    "changelog.md":     {Glyph: "", Color: clrRed},
    ".gitignore":       {Glyph: "", Color: clrOrange},
    ".gitattributes":   {Glyph: "", Color: clrOrange},
    ".gitmodules":      {Glyph: "", Color: clrOrange},
    ".gitkeep":         {Glyph: "", Color: clrOrange},
    ".ds_store":        {Glyph: "", Color: clrGray},
    "go.mod":           {Glyph: "", Color: clrCyan},
    "go.sum":           {Glyph: "", Color: clrCyan},
    "package.json":     {Glyph: "", Color: clrGreen},
    "package-lock.json": {Glyph: "", Color: clrRed},
    "yarn.lock":        {Glyph: "", Color: clrBlue},
    "node_modules":     {Glyph: "", Color: clrGreen},
    "favicon.ico":      {Glyph: "", Color: clrYellow},
    "robots.txt":       {Glyph: "ﳣ", Color: clrGray},
    ".env":             {Glyph: "", Color: clrYellow},
    ".editorconfig":    {Glyph: "", Color: clrGray},
    ".bashrc":          {Glyph: "", Color: clrGreen},
    ".zshrc":           {Glyph: "", Color: clrGreen},
    ".vimrc":           {Glyph: "", Color: clrGreen},
    "config":           {Glyph: "", Color: clrGray},
}

// GetIcon returns the icon and color for a given filename/extension
func GetIcon(filename string, isDir bool, expanded bool) (string, string) {
	if isDir {
		if expanded {
			return "", clrBlue
		}
		return "", clrBlue
	}

    lowerName := strings.ToLower(filename)
    
    // Check exact filename match
    if icon, ok := iconNames[lowerName]; ok {
        return icon.Glyph, icon.Color
    }

	ext := filepath.Ext(filename)
	if len(ext) > 0 {
		ext = strings.ToLower(ext[1:]) // remove dot
        if icon, ok := iconExts[ext]; ok {
            return icon.Glyph, icon.Color
        }
	}

	return "", clrGray
}

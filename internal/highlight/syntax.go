// Package highlight provides syntax highlighting using Chroma and truecolor
// theme palettes for the OpenTUI rendering engine.
package highlight

import (
	"path/filepath"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/charmbracelet/lipgloss"
)

// Theme names.
const (
	ThemeDark            = "dark"
	ThemeLight           = "light"
	ThemeMonokai         = "monokai"
	ThemeDracula         = "dracula"
	ThemeSolarizedDark   = "solarized-dark"
	ThemeTokyoNight      = "tokyo-night"
	ThemeCatppuccinMocha = "catppuccin-mocha"
)

// AvailableThemes defines the ordered cycle of built-in themes.
var AvailableThemes = []string{
	ThemeDark,
	ThemeTokyoNight,
	ThemeCatppuccinMocha,
	ThemeDracula,
	ThemeMonokai,
	ThemeSolarizedDark,
	ThemeLight,
}

// ThemePalette defines truecolor RGB values for the entire OpenTUI UI chrome.
type ThemePalette struct {
	Name            string
	BG              [3]uint8
	FG              [3]uint8
	Surface         [3]uint8
	Overlay         [3]uint8
	Border          [3]uint8
	BorderActive    [3]uint8
	TextMuted       [3]uint8
	Accent          [3]uint8
	AccentFG        [3]uint8
	SelectionBG     [3]uint8
	CurrentLineBG   [3]uint8
	GutterFG        [3]uint8
	GutterActiveFG  [3]uint8
	SearchBG        [3]uint8
	SearchFG        [3]uint8
	SearchCurrentBG [3]uint8
	SearchCurrentFG [3]uint8
	StatusBG        [3]uint8
	StatusFG        [3]uint8
	TabActiveBG     [3]uint8
	TabActiveFG     [3]uint8
	TabInactiveBG   [3]uint8
	TabInactiveFG   [3]uint8
	Error           [3]uint8
	Warning         [3]uint8
	Success         [3]uint8
	IndentGuide     [3]uint8
	BracketMatchBG  [3]uint8
	BracketMatchFG  [3]uint8
}

// GetPalette returns the truecolor UI palette for the named theme.
func GetPalette(name string) ThemePalette {
	switch name {
	case ThemeLight:
		return ThemePalette{
			Name:            ThemeLight,
			BG:              [3]uint8{250, 250, 252},
			FG:              [3]uint8{36, 41, 47},
			Surface:         [3]uint8{240, 242, 245},
			Overlay:         [3]uint8{255, 255, 255},
			Border:          [3]uint8{208, 215, 222},
			BorderActive:    [3]uint8{9, 105, 218},
			TextMuted:       [3]uint8{101, 109, 118},
			Accent:          [3]uint8{9, 105, 218},
			AccentFG:        [3]uint8{255, 255, 255},
			SelectionBG:     [3]uint8{180, 213, 254},
			CurrentLineBG:   [3]uint8{238, 242, 248},
			GutterFG:        [3]uint8{140, 149, 159},
			GutterActiveFG:  [3]uint8{36, 41, 47},
			SearchBG:        [3]uint8{255, 242, 168},
			SearchFG:        [3]uint8{36, 41, 47},
			SearchCurrentBG: [3]uint8{255, 191, 71},
			SearchCurrentFG: [3]uint8{0, 0, 0},
			StatusBG:        [3]uint8{229, 233, 240},
			StatusFG:        [3]uint8{36, 41, 47},
			TabActiveBG:     [3]uint8{255, 255, 255},
			TabActiveFG:     [3]uint8{9, 105, 218},
			TabInactiveBG:   [3]uint8{234, 238, 242},
			TabInactiveFG:   [3]uint8{101, 109, 118},
			Error:           [3]uint8{207, 34, 46},
			Warning:         [3]uint8{154, 103, 0},
			Success:         [3]uint8{26, 127, 55},
			IndentGuide:     [3]uint8{222, 226, 230},
			BracketMatchBG:  [3]uint8{209, 225, 249},
			BracketMatchFG:  [3]uint8{9, 105, 218},
		}
	case ThemeDracula:
		return ThemePalette{
			Name:            ThemeDracula,
			BG:              [3]uint8{40, 42, 54},
			FG:              [3]uint8{248, 248, 242},
			Surface:         [3]uint8{33, 34, 44},
			Overlay:         [3]uint8{48, 51, 65},
			Border:          [3]uint8{68, 71, 90},
			BorderActive:    [3]uint8{189, 147, 249},
			TextMuted:       [3]uint8{98, 114, 164},
			Accent:          [3]uint8{189, 147, 249},
			AccentFG:        [3]uint8{24, 25, 32},
			SelectionBG:     [3]uint8{68, 71, 90},
			CurrentLineBG:   [3]uint8{49, 52, 66},
			GutterFG:        [3]uint8{98, 114, 164},
			GutterActiveFG:  [3]uint8{248, 248, 242},
			SearchBG:        [3]uint8{98, 114, 164},
			SearchFG:        [3]uint8{248, 248, 242},
			SearchCurrentBG: [3]uint8{255, 184, 108},
			SearchCurrentFG: [3]uint8{24, 25, 32},
			StatusBG:        [3]uint8{25, 26, 33},
			StatusFG:        [3]uint8{248, 248, 242},
			TabActiveBG:     [3]uint8{40, 42, 54},
			TabActiveFG:     [3]uint8{255, 121, 198},
			TabInactiveBG:   [3]uint8{33, 34, 44},
			TabInactiveFG:   [3]uint8{98, 114, 164},
			Error:           [3]uint8{255, 85, 85},
			Warning:         [3]uint8{241, 250, 140},
			Success:         [3]uint8{80, 250, 123},
			IndentGuide:     [3]uint8{58, 61, 77},
			BracketMatchBG:  [3]uint8{68, 71, 90},
			BracketMatchFG:  [3]uint8{139, 233, 253},
		}
	case ThemeSolarizedDark:
		return ThemePalette{
			Name:            ThemeSolarizedDark,
			BG:              [3]uint8{0, 43, 54},
			FG:              [3]uint8{131, 148, 150},
			Surface:         [3]uint8{7, 54, 66},
			Overlay:         [3]uint8{0, 35, 44},
			Border:          [3]uint8{28, 75, 87},
			BorderActive:    [3]uint8{38, 139, 210},
			TextMuted:       [3]uint8{88, 110, 117},
			Accent:          [3]uint8{38, 139, 210},
			AccentFG:        [3]uint8{253, 246, 227},
			SelectionBG:     [3]uint8{7, 54, 66},
			CurrentLineBG:   [3]uint8{7, 54, 66},
			GutterFG:        [3]uint8{88, 110, 117},
			GutterActiveFG:  [3]uint8{147, 161, 161},
			SearchBG:        [3]uint8{88, 110, 117},
			SearchFG:        [3]uint8{253, 246, 227},
			SearchCurrentBG: [3]uint8{181, 137, 0},
			SearchCurrentFG: [3]uint8{0, 43, 54},
			StatusBG:        [3]uint8{7, 54, 66},
			StatusFG:        [3]uint8{147, 161, 161},
			TabActiveBG:     [3]uint8{0, 43, 54},
			TabActiveFG:     [3]uint8{42, 161, 152},
			TabInactiveBG:   [3]uint8{7, 54, 66},
			TabInactiveFG:   [3]uint8{88, 110, 117},
			Error:           [3]uint8{220, 50, 47},
			Warning:         [3]uint8{181, 137, 0},
			Success:         [3]uint8{133, 153, 0},
			IndentGuide:     [3]uint8{16, 62, 74},
			BracketMatchBG:  [3]uint8{28, 75, 87},
			BracketMatchFG:  [3]uint8{42, 161, 152},
		}
	case ThemeMonokai:
		return ThemePalette{
			Name:            ThemeMonokai,
			BG:              [3]uint8{39, 40, 34},
			FG:              [3]uint8{248, 248, 242},
			Surface:         [3]uint8{30, 31, 26},
			Overlay:         [3]uint8{46, 47, 40},
			Border:          [3]uint8{73, 72, 62},
			BorderActive:    [3]uint8{166, 226, 46},
			TextMuted:       [3]uint8{117, 113, 94},
			Accent:          [3]uint8{249, 38, 114},
			AccentFG:        [3]uint8{255, 255, 255},
			SelectionBG:     [3]uint8{73, 72, 62},
			CurrentLineBG:   [3]uint8{48, 49, 42},
			GutterFG:        [3]uint8{117, 113, 94},
			GutterActiveFG:  [3]uint8{248, 248, 242},
			SearchBG:        [3]uint8{96, 94, 78},
			SearchFG:        [3]uint8{248, 248, 242},
			SearchCurrentBG: [3]uint8{230, 219, 116},
			SearchCurrentFG: [3]uint8{30, 31, 26},
			StatusBG:        [3]uint8{25, 26, 22},
			StatusFG:        [3]uint8{248, 248, 242},
			TabActiveBG:     [3]uint8{39, 40, 34},
			TabActiveFG:     [3]uint8{166, 226, 46},
			TabInactiveBG:   [3]uint8{30, 31, 26},
			TabInactiveFG:   [3]uint8{117, 113, 94},
			Error:           [3]uint8{249, 38, 114},
			Warning:         [3]uint8{230, 219, 116},
			Success:         [3]uint8{166, 226, 46},
			IndentGuide:     [3]uint8{58, 59, 50},
			BracketMatchBG:  [3]uint8{73, 72, 62},
			BracketMatchFG:  [3]uint8{102, 217, 239},
		}
	case ThemeTokyoNight:
		return ThemePalette{
			Name:            ThemeTokyoNight,
			BG:              [3]uint8{26, 27, 38},
			FG:              [3]uint8{192, 202, 245},
			Surface:         [3]uint8{22, 22, 30},
			Overlay:         [3]uint8{36, 40, 59},
			Border:          [3]uint8{59, 66, 97},
			BorderActive:    [3]uint8{122, 162, 247},
			TextMuted:       [3]uint8{86, 95, 137},
			Accent:          [3]uint8{122, 162, 247},
			AccentFG:        [3]uint8{21, 22, 30},
			SelectionBG:     [3]uint8{51, 70, 124},
			CurrentLineBG:   [3]uint8{36, 40, 59},
			GutterFG:        [3]uint8{59, 66, 97},
			GutterActiveFG:  [3]uint8{122, 162, 247},
			SearchBG:        [3]uint8{61, 89, 161},
			SearchFG:        [3]uint8{192, 202, 245},
			SearchCurrentBG: [3]uint8{255, 158, 100},
			SearchCurrentFG: [3]uint8{21, 22, 30},
			StatusBG:        [3]uint8{22, 22, 30},
			StatusFG:        [3]uint8{169, 177, 214},
			TabActiveBG:     [3]uint8{26, 27, 38},
			TabActiveFG:     [3]uint8{122, 162, 247},
			TabInactiveBG:   [3]uint8{22, 22, 30},
			TabInactiveFG:   [3]uint8{86, 95, 137},
			Error:           [3]uint8{247, 118, 142},
			Warning:         [3]uint8{224, 175, 104},
			Success:         [3]uint8{158, 206, 106},
			IndentGuide:     [3]uint8{41, 46, 66},
			BracketMatchBG:  [3]uint8{59, 66, 97},
			BracketMatchFG:  [3]uint8{125, 207, 255},
		}
	case ThemeCatppuccinMocha:
		return ThemePalette{
			Name:            ThemeCatppuccinMocha,
			BG:              [3]uint8{30, 30, 46},
			FG:              [3]uint8{205, 214, 244},
			Surface:         [3]uint8{24, 24, 37},
			Overlay:         [3]uint8{49, 50, 68},
			Border:          [3]uint8{69, 71, 90},
			BorderActive:    [3]uint8{137, 180, 250},
			TextMuted:       [3]uint8{108, 112, 134},
			Accent:          [3]uint8{203, 166, 247},
			AccentFG:        [3]uint8{17, 17, 27},
			SelectionBG:     [3]uint8{69, 71, 90},
			CurrentLineBG:   [3]uint8{42, 43, 60},
			GutterFG:        [3]uint8{108, 112, 134},
			GutterActiveFG:  [3]uint8{180, 190, 254},
			SearchBG:        [3]uint8{88, 91, 112},
			SearchFG:        [3]uint8{205, 214, 244},
			SearchCurrentBG: [3]uint8{250, 179, 135},
			SearchCurrentFG: [3]uint8{17, 17, 27},
			StatusBG:        [3]uint8{17, 17, 27},
			StatusFG:        [3]uint8{205, 214, 244},
			TabActiveBG:     [3]uint8{30, 30, 46},
			TabActiveFG:     [3]uint8{203, 166, 247},
			TabInactiveBG:   [3]uint8{24, 24, 37},
			TabInactiveFG:   [3]uint8{108, 112, 134},
			Error:           [3]uint8{243, 139, 168},
			Warning:         [3]uint8{249, 226, 175},
			Success:         [3]uint8{166, 227, 161},
			IndentGuide:     [3]uint8{49, 50, 68},
			BracketMatchBG:  [3]uint8{69, 71, 90},
			BracketMatchFG:  [3]uint8{148, 226, 213},
		}
	default: // ThemeDark
		return ThemePalette{
			Name:            ThemeDark,
			BG:              [3]uint8{22, 24, 29},
			FG:              [3]uint8{224, 228, 236},
			Surface:         [3]uint8{17, 19, 23},
			Overlay:         [3]uint8{32, 35, 43},
			Border:          [3]uint8{58, 63, 75},
			BorderActive:    [3]uint8{245, 169, 79},
			TextMuted:       [3]uint8{115, 122, 138},
			Accent:          [3]uint8{245, 169, 79},
			AccentFG:        [3]uint8{18, 20, 24},
			SelectionBG:     [3]uint8{56, 72, 102},
			CurrentLineBG:   [3]uint8{30, 33, 41},
			GutterFG:        [3]uint8{96, 103, 118},
			GutterActiveFG:  [3]uint8{245, 169, 79},
			SearchBG:        [3]uint8{84, 72, 32},
			SearchFG:        [3]uint8{245, 240, 220},
			SearchCurrentBG: [3]uint8{245, 169, 79},
			SearchCurrentFG: [3]uint8{18, 20, 24},
			StatusBG:        [3]uint8{14, 16, 20},
			StatusFG:        [3]uint8{212, 217, 227},
			TabActiveBG:     [3]uint8{22, 24, 29},
			TabActiveFG:     [3]uint8{245, 169, 79},
			TabInactiveBG:   [3]uint8{17, 19, 23},
			TabInactiveFG:   [3]uint8{115, 122, 138},
			Error:           [3]uint8{239, 95, 107},
			Warning:         [3]uint8{245, 194, 107},
			Success:         [3]uint8{115, 201, 145},
			IndentGuide:     [3]uint8{44, 48, 58},
			BracketMatchBG:  [3]uint8{62, 68, 84},
			BracketMatchFG:  [3]uint8{245, 194, 107},
		}
	}
}

// TokenSpan is a renderer-agnostic truecolor styled token span used natively by OpenTUI.
type TokenSpan struct {
	Text      string
	FG        [3]uint8
	HasFG     bool
	BG        [3]uint8
	HasBG     bool
	Bold      bool
	Italic    bool
	Underline bool
}

// Highlighter tokenizes text and applies a color theme.
type Highlighter struct {
	themeName string
	style     *chroma.Style
}

// NewHighlighter creates a highlighter with the given theme name.
func NewHighlighter(themeName string) *Highlighter {
	h := &Highlighter{themeName: themeName}
	h.loadStyle()
	return h
}

func (h *Highlighter) loadStyle() {
	switch h.themeName {
	case ThemeDark:
		h.style = styles.Get("onedark")
		if h.style == nil {
			h.style = styles.Get("monokai")
		}
	case ThemeLight:
		h.style = styles.Get("github")
	case ThemeMonokai:
		h.style = styles.Get("monokai")
	case ThemeDracula:
		h.style = styles.Get("dracula")
	case ThemeSolarizedDark:
		h.style = styles.Get("solarized-dark")
	case ThemeTokyoNight:
		h.style = styles.Get("tokyonight-night")
		if h.style == nil {
			h.style = styles.Get("dracula")
		}
	case ThemeCatppuccinMocha:
		h.style = styles.Get("catppuccin-mocha")
		if h.style == nil {
			h.style = styles.Get("dracula")
		}
	default:
		h.style = styles.Get("onedark")
	}
	if h.style == nil {
		h.style = styles.Fallback
	}
}

// SetTheme changes the highlighting theme.
func (h *Highlighter) SetTheme(themeName string) {
	h.themeName = themeName
	h.loadStyle()
}

// Theme returns the current theme name.
func (h *Highlighter) Theme() string {
	return h.themeName
}

// Palette returns the truecolor UI palette for the active theme.
func (h *Highlighter) Palette() ThemePalette {
	return GetPalette(h.themeName)
}

// DetectLanguage guesses the language based on filename.
func DetectLanguage(filename string) string {
	if filename == "" {
		return ""
	}
	base := strings.ToLower(filepath.Base(filename))
	switch base {
	case "makefile", "gnumakefile":
		return "Makefile"
	case "dockerfile":
		return "Docker"
	case "cmakelists.txt":
		return "CMake"
	case ".gitignore", ".dockerignore":
		return "plaintext"
	case ".env", ".env.local", ".env.example":
		return "Bash"
	}

	lexer := lexers.Match(filename)
	if lexer != nil {
		return lexer.Config().Name
	}

	lower := strings.ToLower(filename)
	switch {
	case strings.HasSuffix(lower, ".go"):
		return "Go"
	case strings.HasSuffix(lower, ".py"), strings.HasSuffix(lower, ".pyw"):
		return "Python"
	case strings.HasSuffix(lower, ".js"), strings.HasSuffix(lower, ".mjs"), strings.HasSuffix(lower, ".cjs"):
		return "JavaScript"
	case strings.HasSuffix(lower, ".jsx"):
		return "JSX"
	case strings.HasSuffix(lower, ".ts"), strings.HasSuffix(lower, ".mts"), strings.HasSuffix(lower, ".cts"):
		return "TypeScript"
	case strings.HasSuffix(lower, ".tsx"):
		return "TSX"
	case strings.HasSuffix(lower, ".html"), strings.HasSuffix(lower, ".htm"):
		return "HTML"
	case strings.HasSuffix(lower, ".css"), strings.HasSuffix(lower, ".scss"):
		return "CSS"
	case strings.HasSuffix(lower, ".json"), strings.HasSuffix(lower, ".jsonc"):
		return "JSON"
	case strings.HasSuffix(lower, ".md"), strings.HasSuffix(lower, ".markdown"):
		return "Markdown"
	case strings.HasSuffix(lower, ".yaml"), strings.HasSuffix(lower, ".yml"):
		return "YAML"
	case strings.HasSuffix(lower, ".toml"):
		return "TOML"
	case strings.HasSuffix(lower, ".xml"), strings.HasSuffix(lower, ".svg"):
		return "XML"
	case strings.HasSuffix(lower, ".sql"):
		return "SQL"
	case strings.HasSuffix(lower, ".rs"):
		return "Rust"
	case strings.HasSuffix(lower, ".java"):
		return "Java"
	case strings.HasSuffix(lower, ".kt"), strings.HasSuffix(lower, ".kts"):
		return "Kotlin"
	case strings.HasSuffix(lower, ".cs"):
		return "C#"
	case strings.HasSuffix(lower, ".swift"):
		return "Swift"
	case strings.HasSuffix(lower, ".rb"):
		return "Ruby"
	case strings.HasSuffix(lower, ".php"):
		return "PHP"
	case strings.HasSuffix(lower, ".lua"):
		return "Lua"
	case strings.HasSuffix(lower, ".zig"):
		return "Zig"
	case strings.HasSuffix(lower, ".c"), strings.HasSuffix(lower, ".h"):
		return "C"
	case strings.HasSuffix(lower, ".cpp"), strings.HasSuffix(lower, ".hpp"), strings.HasSuffix(lower, ".cc"):
		return "C++"
	case strings.HasSuffix(lower, ".sh"), strings.HasSuffix(lower, ".bash"), strings.HasSuffix(lower, ".zsh"):
		return "Bash"
	case strings.HasSuffix(lower, ".ps1"), strings.HasSuffix(lower, ".psm1"):
		return "PowerShell"
	case strings.HasSuffix(lower, ".bat"), strings.HasSuffix(lower, ".cmd"):
		return "Batchfile"
	case strings.HasSuffix(lower, ".ini"), strings.HasSuffix(lower, ".cfg"):
		return "INI"
	case strings.HasSuffix(lower, ".txt"), strings.HasSuffix(lower, ".log"):
		return "plaintext"
	}
	return ""
}

// CommentPrefix returns the single-line comment marker for a language.
func CommentPrefix(language string) string {
	switch strings.ToLower(language) {
	case "python", "ruby", "bash", "sh", "shell", "zsh", "yaml", "toml", "ini",
		"makefile", "docker", "powershell", "cmake", "r", "perl", "nix":
		return "# "
	case "sql", "lua", "haskell":
		return "-- "
	case "batchfile", "batch":
		return "REM "
	case "vim":
		return "\" "
	case "lisp", "clojure", "scheme":
		return "; "
	case "html", "xml", "markdown", "json", "plaintext", "":
		return "// "
	default:
		return "// "
	}
}

// HighlightToken converts a Chroma token type to a Lip Gloss style.
func (h *Highlighter) HighlightToken(tt chroma.TokenType) lipgloss.Style {
	entry := h.style.Get(tt)
	style := lipgloss.NewStyle()

	if entry.IsZero() {
		return style
	}

	if entry.Colour.IsSet() {
		style = style.Foreground(lipgloss.Color(entry.Colour.String()))
	}
	if entry.Background.IsSet() {
		style = style.Background(lipgloss.Color(entry.Background.String()))
	}
	if entry.Bold == chroma.Yes {
		style = style.Bold(true)
	}
	if entry.Italic == chroma.Yes {
		style = style.Italic(true)
	}
	if entry.Underline == chroma.Yes {
		style = style.Underline(true)
	}

	return style
}

// Tokenize splits text into Chroma tokens.
func Tokenize(text, language string) ([]chroma.Token, error) {
	if language == "" || language == "plaintext" {
		return []chroma.Token{
			{Type: chroma.Text, Value: text},
		}, nil
	}

	lexer := lexers.Get(language)
	if lexer == nil {
		lexer = lexers.Fallback
	}

	iterator, err := lexer.Tokenise(nil, text)
	if err != nil {
		return nil, err
	}

	return iterator.Tokens(), nil
}

// HighlightLineSpans tokenizes a line into renderer-agnostic truecolor TokenSpans.
// This avoids any ANSI escape roundtrip when rendering directly through OpenTUI.
func (h *Highlighter) HighlightLineSpans(line string, language string) []TokenSpan {
	if line == "" {
		return nil
	}
	if language == "" || language == "plaintext" {
		return []TokenSpan{{Text: line}}
	}

	tokens, err := Tokenize(line, language)
	if err != nil {
		return []TokenSpan{{Text: line}}
	}

	spans := make([]TokenSpan, 0, len(tokens))
	for _, t := range tokens {
		if t.Value == "" {
			continue
		}
		// Strip trailing newline that some Chroma lexers append.
		val := strings.TrimRight(t.Value, "\n")
		if val == "" {
			continue
		}
		entry := h.style.Get(t.Type)
		span := TokenSpan{Text: val}
		if entry.Colour.IsSet() {
			span.HasFG = true
			span.FG = [3]uint8{entry.Colour.Red(), entry.Colour.Green(), entry.Colour.Blue()}
		}
		if entry.Background.IsSet() {
			span.HasBG = true
			span.BG = [3]uint8{entry.Background.Red(), entry.Background.Green(), entry.Background.Blue()}
		}
		span.Bold = entry.Bold == chroma.Yes
		span.Italic = entry.Italic == chroma.Yes
		span.Underline = entry.Underline == chroma.Yes
		spans = append(spans, span)
	}
	if len(spans) == 0 {
		return []TokenSpan{{Text: line}}
	}
	return spans
}

// HighlightLine tokenizes a single line and returns Lip Gloss styled segments.
func (h *Highlighter) HighlightLine(line string, language string) []StyledSegment {
	if language == "" || language == "plaintext" {
		return []StyledSegment{{Text: line, Style: lipgloss.NewStyle()}}
	}

	tokens, err := Tokenize(line, language)
	if err != nil {
		return []StyledSegment{{Text: line, Style: lipgloss.NewStyle()}}
	}

	var segments []StyledSegment
	for _, t := range tokens {
		if t.Value == "" {
			continue
		}
		style := h.HighlightToken(t.Type)
		segments = append(segments, StyledSegment{Text: t.Value, Style: style})
	}
	return segments
}

// StyledSegment is a piece of text with a Lip Gloss style.
type StyledSegment struct {
	Text  string
	Style lipgloss.Style
}

// RenderSegments renders styled segments into a single styled string.
func RenderSegments(segments []StyledSegment) string {
	var result strings.Builder
	for _, seg := range segments {
		result.WriteString(seg.Style.Render(seg.Text))
	}
	return result.String()
}

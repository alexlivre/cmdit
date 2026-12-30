package editor

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config holds all user-configurable settings persisted cross-platform:
//   - Linux:   $XDG_CONFIG_HOME/cmdit/config.json (or ~/.config/cmdit/config.json)
//   - Windows: %APPDATA%\cmdit\config.json
//
// Legacy ~/.cmdit/config.json is still read if the new path does not exist.
type Config struct {
	AutoCloseEnabled     bool              `json:"auto_close_enabled"`
	VimMode              bool              `json:"vim_mode"`
	FormatOnSave         bool              `json:"format_on_save"`
	WordWrap             bool              `json:"word_wrap"`
	AutoSaveEnabled      bool              `json:"auto_save_enabled"`
	Theme                string            `json:"theme"`
	TabWidth             int               `json:"tab_width"`
	UseSpaces            bool              `json:"use_spaces"`
	ShowLineNumbers      bool              `json:"show_line_numbers"`
	RelativeLineNumbers  bool              `json:"relative_line_numbers"`
	ShowIndentGuides     bool              `json:"show_indent_guides"`
	HighlightCurrentLine bool              `json:"highlight_current_line"`
	ShowExplorer         bool              `json:"show_explorer"`
	BracketMatch         bool              `json:"bracket_match"`
	LineEnding           string            `json:"line_ending"`
	Keybindings          map[string]string `json:"keybindings"`
}

// DefaultConfig returns the default configuration.
func DefaultConfig() Config {
	return Config{
		AutoCloseEnabled:     true,
		VimMode:              false,
		FormatOnSave:         false,
		WordWrap:             false,
		AutoSaveEnabled:      true,
		Theme:                "dark",
		TabWidth:             4,
		UseSpaces:            true,
		ShowLineNumbers:      true,
		RelativeLineNumbers:  false,
		ShowIndentGuides:     true,
		HighlightCurrentLine: true,
		ShowExplorer:         false,
		BracketMatch:         true,
		LineEnding:           "auto",
		Keybindings:          map[string]string{},
	}
}

// configPath returns the OS-standard config file path for cmdit.
func configPath() (string, error) {
	if dir, err := os.UserConfigDir(); err == nil && dir != "" {
		return filepath.Join(dir, "cmdit", "config.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".cmdit", "config.json"), nil
}

// legacyConfigPath returns the pre-v0.5.0 config file path (~/.cmdit/config.json).
func legacyConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".cmdit", "config.json"), nil
}

// ConfigFilePath exposes the resolved config file path for CLI/UI display.
func ConfigFilePath() string {
	p, err := configPath()
	if err != nil {
		return ""
	}
	return p
}

// LoadConfig reads config from the OS-standard path, falling back to the legacy
// ~/.cmdit/config.json if present, and returns defaults if neither exists.
func LoadConfig() (Config, error) {
	cfg := DefaultConfig()

	path, err := configPath()
	if err != nil {
		return cfg, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			if legacy, lerr := legacyConfigPath(); lerr == nil && legacy != path {
				if ldata, rerr := os.ReadFile(legacy); rerr == nil {
					data = ldata
					err = nil
				}
			}
		}
		if err != nil {
			if os.IsNotExist(err) {
				return cfg, nil
			}
			return cfg, err
		}
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return DefaultConfig(), err
	}

	if cfg.Keybindings == nil {
		cfg.Keybindings = map[string]string{}
	}
	if cfg.TabWidth <= 0 || cfg.TabWidth > 16 {
		cfg.TabWidth = 4
	}
	if cfg.LineEnding == "" {
		cfg.LineEnding = "auto"
	}

	return cfg, nil
}

// SaveConfig writes config atomically to the OS-standard config path.
func SaveConfig(cfg Config) error {
	path, err := configPath()
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}

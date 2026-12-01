package theme

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"aether/internal/sigmaos"
)

var sigmaosThemeNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)

// ValidSigmaOSThemeName reports whether name is safe as a theme directory and
// command argument.
func ValidSigmaOSThemeName(name string) bool {
	return sigmaosThemeNamePattern.MatchString(name)
}

// SaveAndApplySigmaOSTheme keeps bundle replacement and activation in one transaction.
func (w *Writer) SaveAndApplySigmaOSTheme(state *ThemeState, settings Settings, name string) (*ApplyResult, error) {
	if !ValidSigmaOSThemeName(name) {
		return nil, fmt.Errorf("invalid SigmaOS theme name %q", name)
	}
	target := filepath.Join(sigmaos.UserThemesDir(), name)
	if err := w.generateSigmaOSTheme(state, settings, target, name); err != nil {
		return nil, err
	}
	return &ApplyResult{Success: true, IsSigmaOS: true, ThemePath: target}, nil
}

// InstallSigmaOSTheme generates a new named SigmaOS theme and activates it.
// Existing themes are never overwritten by web imports.
func (w *Writer) InstallSigmaOSTheme(state *ThemeState, settings Settings, name string) error {
	if !ValidSigmaOSThemeName(name) {
		return fmt.Errorf("invalid SigmaOS theme name %q", name)
	}
	name = strings.ToLower(name)
	if !sigmaos.IsInstalled() {
		return fmt.Errorf("sigmaos is not installed")
	}
	if sigmaos.ThemeExists(name) {
		return fmt.Errorf("SigmaOS theme %q already exists", name)
	}

	targetDir := filepath.Join(sigmaos.UserThemesDir(), name)
	if err := w.generateSigmaOSTheme(state, settings, targetDir, name); err != nil {
		return fmt.Errorf("install SigmaOS theme %q: %w", name, err)
	}
	return nil
}

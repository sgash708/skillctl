// Package ui: this file is a thin adapter for interactive input on a real terminal.
// huh.Form.Run() cannot be tested deterministically without a real terminal,
// so it is explicitly excluded from coverage measurement (the CI threshold check).
// Everything around Run() lives in form.go and selection.go and is tested to 100%.
package ui

import (
	"fmt"
	"os"

	"github.com/charmbracelet/x/term"
)

// defaultTermWidth is used when the terminal does not report its size.
const defaultTermWidth = 80

type Picker interface {
	// Pick asks which items to import. It asks for the target only when target is empty.
	Pick(items []Item, target string) (selectedIDs []string, chosenTarget string, err error)
}

type HuhPicker struct{}

func (HuhPicker) Pick(items []Item, target string) ([]string, string, error) {
	var selectedIDs []string

	// huh draws the form on stderr.
	width, _, err := term.GetSize(os.Stderr.Fd())
	if err != nil || width <= 0 {
		width = defaultTermWidth
	}

	if err := newForm(items, width, &selectedIDs, &target).Run(); err != nil {
		return nil, "", fmt.Errorf("ui: picker: %w", err)
	}
	return resolvePick(items, selectedIDs, target)
}

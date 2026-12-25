// Package ui: this file is a thin adapter for interactive input on a real terminal.
// huh.Form.Run() cannot be tested deterministically without a real terminal,
// so it is explicitly excluded from coverage measurement (the CI threshold check).
// Everything around Run() lives in form.go and selection.go and is tested to 100%.
package ui

import "fmt"

type Picker interface {
	Pick(items []Item) (selectedIDs []string, target string, err error)
}

type HuhPicker struct{}

func (HuhPicker) Pick(items []Item) ([]string, string, error) {
	var selectedIDs []string
	var target string

	if err := newForm(items, &selectedIDs, &target).Run(); err != nil {
		return nil, "", fmt.Errorf("ui: picker: %w", err)
	}
	return resolvePick(items, selectedIDs, target)
}

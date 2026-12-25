package ui

import (
	"fmt"

	"github.com/charmbracelet/huh"
)

// newForm builds the picker form. The user's answers are written to selectedIDs and target.
func newForm(items []Item, selectedIDs *[]string, target *string) *huh.Form {
	options := make([]huh.Option[string], 0, len(items))
	for _, it := range items {
		label := fmt.Sprintf("%s — %s", it.ID, truncateRunes(it.Description, maxOptionDescriptionRunes))
		options = append(options, huh.NewOption(label, it.ID))
	}

	// Read before the form is built: huh writes the first option to *target while building it.
	targetDecided := *target != ""
	return huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Select skills to import").
				Options(options...).
				Value(selectedIDs),
		),
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Import target").
				Options(
					huh.NewOption("claude", "claude"),
					huh.NewOption("codex", "codex"),
					huh.NewOption("both", "both"),
				).
				Value(target),
		).WithHide(targetDecided),
	)
}

// resolvePick turns the raw form answers into the result of Picker.Pick:
// known IDs only, sorted by ID, with a valid target.
func resolvePick(items []Item, selectedIDs []string, target string) ([]string, string, error) {
	sel := NewSelection(items)
	for _, id := range selectedIDs {
		sel.Toggle(id)
	}
	if err := sel.SetTarget(target); err != nil {
		return nil, "", err
	}

	selected := sel.SelectedItems()
	ids := make([]string, 0, len(selected))
	for _, it := range selected {
		ids = append(ids, it.ID)
	}
	return ids, target, nil
}

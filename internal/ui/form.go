package ui

import (
	"fmt"

	"github.com/charmbracelet/huh"
)

// optionDecorationWidth is the number of columns huh puts before each option label ("┃ > • ").
const optionDecorationWidth = 6

// optionLabel builds the label of one option so that it fits on one line of a terminal that is
// termWidth columns wide. The description is shortened first; the whole label is then limited too,
// because a long ID can fill the line by itself.
func optionLabel(it Item, termWidth int) string {
	label := fmt.Sprintf("%s — %s", it.ID, truncateRunes(it.Description, maxOptionDescriptionRunes))
	return truncateRunes(label, max(termWidth-optionDecorationWidth-1, 1)) // -1 for the ellipsis
}

// newForm builds the picker form for a terminal that is termWidth columns wide.
// The user's answers are written to selectedIDs and target.
func newForm(items []Item, termWidth int, selectedIDs *[]string, target *string) *huh.Form {
	options := make([]huh.Option[string], 0, len(items))
	for _, it := range items {
		options = append(options, huh.NewOption(optionLabel(it, termWidth), it.ID))
	}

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
		),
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

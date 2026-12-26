package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/x/ansi"
)

// optionDecorationWidth is the number of columns huh puts before each option label ("┃ > • ").
const optionDecorationWidth = 6

// optionLabels builds the label of every option, in the order of items. Each label fits on one
// line of a terminal that is termWidth columns wide, and no two labels are equal: huh tells
// options apart by their label, so marking one of two equal labels would mark both.
func optionLabels(items []Item, termWidth int) []string {
	limit := max(termWidth-optionDecorationWidth, 1)
	labels := make([]string, 0, len(items))
	used := make(map[string]bool, len(items))
	for _, it := range items {
		base := optionLabel(it, limit)
		label := base
		for n := 2; used[label]; n++ {
			suffix := fmt.Sprintf(" (%d)", n)
			head := ansi.Truncate(base, max(limit-len(suffix)-1, 0), "") // -1 for the ellipsis
			label = strings.TrimSuffix(head, "…") + "…" + suffix
		}
		used[label] = true
		labels = append(labels, label)
	}
	return labels
}

// optionLabel builds a label of at most limit columns. The description is shortened first. An ID
// that does not fit by itself is shortened in the middle, because similar names usually share
// their beginning and differ at the end.
func optionLabel(it Item, limit int) string {
	id := strings.Join(strings.Fields(it.ID), " ")
	if width := ansi.StringWidth(id); width > limit {
		tail := []rune(id)
		for ansi.StringWidth(string(tail)) > limit/2 {
			tail = tail[1:]
		}
		return ansi.Truncate(id, limit-limit/2, "…") + string(tail)
	} else if width == limit {
		return id
	}
	label := id + " — " + truncateRunes(it.Description, maxOptionDescriptionRunes)
	return ansi.Truncate(label, limit, "…")
}

// newForm builds the picker form for a terminal that is termWidth columns wide.
// The user's answers are written to selectedIDs and target.
func newForm(items []Item, termWidth int, selectedIDs *[]string, target *string) *huh.Form {
	options := make([]huh.Option[string], 0, len(items))
	for i, label := range optionLabels(items, termWidth) {
		options = append(options, huh.NewOption(label, items[i].ID))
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

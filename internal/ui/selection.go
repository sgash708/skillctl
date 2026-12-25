package ui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

type Item struct {
	ID          string
	Description string
}

// maxOptionDescriptionRunes is the target width, in terminal columns, for a description that fits
// on one option line. Full-width characters such as Japanese take two columns each.
// huh's MultiSelect computes the viewport height assuming "one option = one line"
// (m.viewport.Height = len(options)), so joining the full description wraps it into
// multiple lines, the option count no longer matches the visible range, and scrolling stops working.
// Truncating to a width that fits on one line makes this assumption hold.
const maxOptionDescriptionRunes = 40

// truncateRunes puts s on a single line and truncates it to at most max terminal columns,
// plus an ellipsis when something was cut.
// Runs of whitespace, including line breaks, become one space, because a line break in an
// option breaks the "one option = one line" assumption just like wrapping does.
func truncateRunes(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if ansi.StringWidth(s) <= max {
		return s
	}
	return ansi.Truncate(s, max, "") + "…"
}

type Selection struct {
	items    []Item
	selected map[string]bool
	target   string
}

func NewSelection(items []Item) *Selection {
	return &Selection{items: items, selected: map[string]bool{}}
}

func (s *Selection) Toggle(id string) {
	found := false
	for _, it := range s.items {
		if it.ID == id {
			found = true
			break
		}
	}
	if !found {
		return
	}
	s.selected[id] = !s.selected[id]
}

func (s *Selection) IsSelected(id string) bool {
	return s.selected[id]
}

func (s *Selection) SelectedItems() []Item {
	var out []Item
	for _, it := range s.items {
		if s.selected[it.ID] {
			out = append(out, it)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *Selection) SetTarget(target string) error {
	switch target {
	case "claude", "codex", "both":
		s.target = target
		return nil
	default:
		return fmt.Errorf("ui: invalid target %q (want claude|codex|both)", target)
	}
}

func (s *Selection) Target() string {
	return s.target
}

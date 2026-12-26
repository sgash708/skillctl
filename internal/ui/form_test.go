package ui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
)

var (
	keyDown  = tea.KeyMsg{Type: tea.KeyDown}
	keyEnter = tea.KeyMsg{Type: tea.KeyEnter}
	keyMark  = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")}
)

// send feeds msg to the form and synchronously runs the commands it produces, which is what
// the Bubble Tea event loop does on a real terminal, minus the goroutines and the terminal.
func send(form *huh.Form, msg tea.Msg) {
	if msg == nil {
		return
	}
	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, cmd := range batch {
			run(form, cmd)
		}
		return
	}
	_, cmd := form.Update(msg)
	run(form, cmd)
}

func run(form *huh.Form, cmd tea.Cmd) {
	if cmd != nil {
		send(form, cmd())
	}
}

func TestNewForm_KeyOperations(t *testing.T) {
	// Deliberately not in ID order, to tell display order apart from result order.
	items := []Item{
		{ID: "zeta", Description: "Last by name"},
		{ID: "alpha", Description: "First by name"},
		{ID: "mid", Description: "Middle by name"},
	}
	tests := []struct {
		name       string
		keys       []tea.KeyMsg
		wantIDs    []string
		wantTarget string
	}{
		{
			name:       "marks one skill and accepts the first target",
			keys:       []tea.KeyMsg{keyDown, keyMark, keyEnter, keyEnter},
			wantIDs:    []string{"alpha"},
			wantTarget: "claude",
		},
		{
			name:       "marks several skills and returns them sorted by ID",
			keys:       []tea.KeyMsg{keyMark, keyDown, keyMark, keyEnter, keyDown, keyEnter},
			wantIDs:    []string{"alpha", "zeta"},
			wantTarget: "codex",
		},
		{
			name:       "marking twice clears the mark",
			keys:       []tea.KeyMsg{keyMark, keyMark, keyDown, keyDown, keyMark, keyEnter, keyDown, keyDown, keyEnter},
			wantIDs:    []string{"mid"},
			wantTarget: "both",
		},
		{
			name:       "submitting without a mark selects nothing",
			keys:       []tea.KeyMsg{keyEnter, keyEnter},
			wantIDs:    []string{},
			wantTarget: "claude",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var selectedIDs []string
			var target string
			form := newForm(items, 80, &selectedIDs, &target)
			run(form, form.Init())
			for _, k := range tt.keys {
				send(form, k)
			}
			if form.State != huh.StateCompleted {
				t.Fatalf("form state = %v, want completed", form.State)
			}

			gotIDs, gotTarget, err := resolvePick(items, selectedIDs, target)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !slices.Equal(gotIDs, tt.wantIDs) {
				t.Errorf("ids = %q, want %q", gotIDs, tt.wantIDs)
			}
			if gotTarget != tt.wantTarget {
				t.Errorf("target = %q, want %q", gotTarget, tt.wantTarget)
			}
		})
	}
}

// A wrapped option breaks scrolling in huh (see maxOptionDescriptionRunes), so a long
// description must be shortened before it reaches the screen.
func TestNewForm_LongDescriptionStaysOnOneLine(t *testing.T) {
	items := []Item{
		{ID: "long", Description: strings.Repeat("a", maxOptionDescriptionRunes) + "TAIL"},
		{ID: "short", Description: "Short one"},
	}
	var selectedIDs []string
	var target string
	form := newForm(items, 80, &selectedIDs, &target)
	run(form, form.Init())
	send(form, tea.WindowSizeMsg{Width: 80, Height: 24})

	view := form.View()
	for _, want := range []string{
		"long — " + strings.Repeat("a", maxOptionDescriptionRunes) + "…",
		"short — Short one",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("view does not contain %q on one line:\n%s", want, view)
		}
	}
	if strings.Contains(view, "TAIL") {
		t.Errorf("view contains the truncated part of the description:\n%s", view)
	}
}

// If any option wraps, huh hides the options at the end, and they can still be marked unseen.
func TestNewForm_LongOptionsDoNotHideLaterOnes(t *testing.T) {
	longID := strings.Repeat("n", 64)
	fullWidth := strings.Repeat("\u3042", 60)
	items := []Item{
		{ID: longID + "-1", Description: fullWidth},
		{ID: longID + "-2", Description: strings.Repeat("d", 100)},
		{ID: "a-name-of-more-than-thirty-chars-1", Description: fullWidth},
		{ID: "a-name-of-more-than-thirty-chars-2", Description: fullWidth},
		{ID: "last-skill", Description: "Last"},
	}
	for _, width := range []int{120, 80, 40} {
		t.Run(fmt.Sprintf("%d columns", width), func(t *testing.T) {
			var selectedIDs []string
			var target string
			form := newForm(items, width, &selectedIDs, &target)
			run(form, form.Init())
			send(form, tea.WindowSizeMsg{Width: width, Height: 24})

			view := form.View()
			if got := strings.Count(view, "•"); got < len(items) {
				t.Errorf("%d options visible, want %d:\n%s", got, len(items), view)
			}
			if !strings.Contains(view, "last-skill — Last") {
				t.Errorf("the last option is hidden:\n%s", view)
			}
		})
	}
}

// huh tells options apart by their label, so names that look the same once shortened must still
// get different labels. Otherwise marking one skill also marks, and installs, the others.
func TestNewForm_MarkingOneSkillReturnsOnlyThatSkill(t *testing.T) {
	prefix := strings.Repeat("p", 60)
	suffix := strings.Repeat("s", 60)
	items := []Item{
		{ID: prefix + "-one", Description: "Same description"},
		{ID: prefix + "-two", Description: "Same description"},
		// These differ only in the middle, which is the part that gets shortened.
		{ID: prefix + "-one-" + suffix, Description: "Same description"},
		{ID: prefix + "-two-" + suffix, Description: "Same description"},
		{ID: prefix + "-three-" + suffix, Description: "Same description"},
		{ID: strings.Repeat("\u3042", 40) + "1" + strings.Repeat("\u3044", 40), Description: "Same description"},
		{ID: strings.Repeat("\u3042", 40) + "2" + strings.Repeat("\u3044", 40), Description: "Same description"},
		{ID: "short", Description: "Same description"},
	}
	for _, width := range []int{120, 80, 60, 50, 20, 1} {
		for i, it := range items {
			t.Run(fmt.Sprintf("%d columns, option %d", width, i+1), func(t *testing.T) {
				var selectedIDs []string
				var target string
				form := newForm(items, width, &selectedIDs, &target)
				run(form, form.Init())
				for range i {
					send(form, keyDown)
				}
				for _, k := range []tea.KeyMsg{keyMark, keyEnter, keyEnter} {
					send(form, k)
				}

				if want := []string{it.ID}; !slices.Equal(selectedIDs, want) {
					t.Errorf("selected %q, want %q", selectedIDs, want)
				}
			})
		}
	}
}

func TestOptionLabels(t *testing.T) {
	tests := []struct {
		name      string
		items     []Item
		termWidth int
		want      []string
	}{
		{
			name:      "a label that fits is not changed",
			items:     []Item{{ID: "review", Description: "Review a diff"}},
			termWidth: 80,
			want:      []string{"review — Review a diff"},
		},
		{
			name:      "the description is shortened before the ID",
			items:     []Item{{ID: "review", Description: "Review a diff"}},
			termWidth: 21,
			want:      []string{"review — Revie…"},
		},
		{
			name:      "an ID that fills the line is shown whole without a description",
			items:     []Item{{ID: "0123456789", Description: "Review a diff"}},
			termWidth: 16,
			want:      []string{"0123456789"},
		},
		{
			name:      "an ID that does not fit keeps its end",
			items:     []Item{{ID: "long-prefix-one"}, {ID: "long-prefix-two"}},
			termWidth: 16,
			want:      []string{"long…x-one", "long…x-two"},
		},
		{
			name:      "labels that would still be equal are numbered within the limit",
			items:     []Item{{ID: "same-1-suffix"}, {ID: "same-2-suffix"}, {ID: "same-3-suffix"}},
			termWidth: 16,
			want:      []string{"same…uffix", "same… (2)", "same… (3)"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := optionLabels(tt.items, tt.termWidth); !slices.Equal(got, tt.want) {
				t.Errorf("optionLabels() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResolvePick_InvalidTarget(t *testing.T) {
	ids, target, err := resolvePick(sampleItems(), []string{"example-skill"}, "invalid")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if ids != nil || target != "" {
		t.Errorf("resolvePick() = %q, %q, want no partial result on error", ids, target)
	}
}

func TestNewForm_DoesNotAskForAGivenTarget(t *testing.T) {
	var selectedIDs []string
	target := "codex"
	form := newForm([]Item{{ID: "alpha"}}, 80, &selectedIDs, &target)
	run(form, form.Init())
	for _, k := range []tea.KeyMsg{keyMark, keyEnter} {
		send(form, k)
	}
	if form.State != huh.StateCompleted {
		t.Fatalf("form state = %v, want completed after choosing the skills", form.State)
	}
	if !slices.Equal(selectedIDs, []string{"alpha"}) || target != "codex" {
		t.Errorf("ids = %q, target = %q, want [alpha] and codex", selectedIDs, target)
	}
}

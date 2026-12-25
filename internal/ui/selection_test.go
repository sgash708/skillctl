package ui

import "testing"

func sampleItems() []Item {
	return []Item{
		{ID: "another-skill", Description: "Another skill"},
		{ID: "example-skill", Description: "Sleep prevention"},
	}
}

func TestSelection_ToggleAndSelectedItems(t *testing.T) {
	tests := []struct {
		name                string
		toggleIDs           []string
		expectedSelectedLen int
		expectedID          string
		shouldBeSelected    bool
	}{
		{
			name:                "toggle single item",
			toggleIDs:           []string{"example-skill"},
			expectedSelectedLen: 1,
			expectedID:          "example-skill",
			shouldBeSelected:    true,
		},
		{
			name:                "toggle multiple items",
			toggleIDs:           []string{"example-skill", "another-skill"},
			expectedSelectedLen: 2,
			expectedID:          "example-skill",
			shouldBeSelected:    true,
		},
		{
			name:                "toggle then untoggle",
			toggleIDs:           []string{"example-skill", "example-skill"},
			expectedSelectedLen: 0,
			expectedID:          "example-skill",
			shouldBeSelected:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewSelection(sampleItems())

			// Initial state should be empty
			if got := s.SelectedItems(); len(got) != 0 {
				t.Fatalf("initial SelectedItems() = %v, want empty", got)
			}

			// Toggle the specified items
			for _, id := range tt.toggleIDs {
				s.Toggle(id)
			}

			// Verify final state
			got := s.SelectedItems()
			if len(got) != tt.expectedSelectedLen {
				t.Errorf("SelectedItems() length = %d, want %d", len(got), tt.expectedSelectedLen)
			}

			if s.IsSelected(tt.expectedID) != tt.shouldBeSelected {
				t.Errorf("IsSelected(%q) = %v, want %v", tt.expectedID, s.IsSelected(tt.expectedID), tt.shouldBeSelected)
			}
		})
	}
}

func TestSelection_Toggle_UnknownID(t *testing.T) {
	tests := []struct {
		name      string
		unknownID string
	}{
		{name: "non-existent ID", unknownID: "does-not-exist"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewSelection(sampleItems())
			s.Toggle(tt.unknownID)
			if len(s.SelectedItems()) != 0 {
				t.Error("toggling an unknown id must not select anything")
			}
		})
	}
}

func TestTruncateRunes(t *testing.T) {
	tests := []struct {
		name string
		s    string
		max  int
		want string
	}{
		{name: "empty string is returned as is", s: "", max: 10, want: ""},
		{name: "below max is returned as is", s: "example-skill", max: 40, want: "example-skill"},
		{name: "exactly max is returned as is (no ellipsis)", s: "0123456789", max: 10, want: "0123456789"},
		{name: "one rune over max is truncated with an ellipsis", s: "01234567890", max: 10, want: "0123456789…"},
		{name: "full-width characters count as two columns", s: "\u3042\u3044\u3046\u3048\u304a\u304b", max: 10, want: "\u3042\u3044\u3046\u3048\u304a…"},
		{name: "full-width text of exactly max columns is returned as is", s: "\u3042\u3044\u3046\u3048\u304a", max: 10, want: "\u3042\u3044\u3046\u3048\u304a"},
		{name: "a full-width character that would cross max is dropped whole", s: "a\u3042\u3044\u3046\u3048\u304a", max: 10, want: "a\u3042\u3044\u3046\u3048…"},
		{name: "line breaks become a space", s: "first\nsecond\r\nthird", max: 40, want: "first second third"},
		{name: "blank lines and indentation collapse into one space", s: "first\n\n  second", max: 40, want: "first second"},
		{name: "a trailing line break does not cause an ellipsis", s: "0123456789\n", max: 10, want: "0123456789"},
		{name: "text joined from several lines is truncated", s: "01234\n56789", max: 10, want: "01234 5678…"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := truncateRunes(tt.s, tt.max)
			if got != tt.want {
				t.Errorf("truncateRunes(%q, %d) = %q, want %q", tt.s, tt.max, got, tt.want)
			}
		})
	}
}

func TestSelection_SetTarget(t *testing.T) {
	tests := []struct {
		name    string
		target  string
		wantErr bool
	}{
		{name: "claude", target: "claude"},
		{name: "codex", target: "codex"},
		{name: "both", target: "both"},
		{name: "invalid value", target: "invalid", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewSelection(sampleItems())
			err := s.SetTarget(tt.target)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if s.Target() != tt.target {
				t.Errorf("Target() = %q, want %q", s.Target(), tt.target)
			}
		})
	}
}

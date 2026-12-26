package manifest

import (
	"strings"
	"testing"

	"github.com/sgash708/skillctl/internal/skillsrepo"
)

func TestValidateNames(t *testing.T) {
	tests := []struct {
		name        string
		marketplace string
		skill       string
		wantErr     string
	}{
		{name: "kebab-case", marketplace: "my-skills", skill: "code-review"},
		{name: "other accepted characters", marketplace: "My_Skills.1", skill: "Code_Review.2"},
		{name: "leading underscore, accepted by Codex only", marketplace: "_my-skills", skill: "_code-review"},
		{name: "two dots in the skill name, accepted by Claude Code only", marketplace: "my-skills", skill: "a..b"},
		{name: "two dots in the marketplace name", marketplace: "a..b", skill: "code-review", wantErr: `".."`},
		{name: "space in the skill name", marketplace: "my-skills", skill: "Code Review", wantErr: `dir/SKILL.md: skill name "Code Review"`},
		{name: "non-ASCII skill name", marketplace: "my-skills", skill: "日本語", wantErr: `skill name "日本語"`},
		{name: "leading hyphen", marketplace: "my-skills", skill: "-x", wantErr: `skill name "-x"`},
		{name: "space in the marketplace name", marketplace: "My Skills", skill: "code-review", wantErr: "--name"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateNames(Meta{Name: tt.marketplace}, []skillsrepo.Skill{{Name: tt.skill, Dir: "dir"}})
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("err = %v, want containing %q", err, tt.wantErr)
			}
		})
	}
}

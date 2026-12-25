package manifest

import (
	"fmt"
	"regexp"

	"github.com/sgash708/skillctl/internal/skillsrepo"
)

// installableName is what Claude Code and Codex accept in "<plugin>@<marketplace>".
var installableName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

const nameRule = `use only letters (a-z, A-Z), digits, ".", "_" and "-", starting with a letter or digit`

// ValidateNames rejects names that would generate cleanly but that nobody could install.
func ValidateNames(meta Meta, skills []skillsrepo.Skill) error {
	if !installableName.MatchString(meta.Name) {
		return fmt.Errorf("marketplace name %q cannot be installed from: %s (set it with --name)", meta.Name, nameRule)
	}
	for _, s := range skills {
		if !installableName.MatchString(s.Name) {
			return fmt.Errorf("%s/SKILL.md: skill name %q cannot be installed: %s", s.Dir, s.Name, nameRule)
		}
	}
	return nil
}

package manifest

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/sgash708/skillctl/internal/skillsrepo"
)

// installableName matches the names that at least one of Claude Code and Codex accepts in
// "<plugin>@<marketplace>". For example, only Codex accepts a leading "_". Codex also accepts a leading
// "-", but such a name acts as a flag on the command line, so it is left out.
var installableName = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._-]*$`)

const nameRule = `use only letters (a-z, A-Z), digits, ".", "_" and "-", starting with a letter, digit or "_"`

// ValidateNames rejects names that would generate cleanly but that nobody could install.
func ValidateNames(meta Meta, skills []skillsrepo.Skill) error {
	if !installableName.MatchString(meta.Name) {
		return fmt.Errorf("marketplace name %q cannot be installed from: %s (set it with --name)", meta.Name, nameRule)
	}
	if strings.Contains(meta.Name, "..") { // neither CLI accepts it here, while Claude Code does in a skill name
		return fmt.Errorf("marketplace name %q cannot be installed from: it must not contain \"..\" (set it with --name)", meta.Name)
	}
	for _, s := range skills {
		if !installableName.MatchString(s.Name) {
			return fmt.Errorf("%s/SKILL.md: skill name %q cannot be installed: %s", s.Dir, s.Name, nameRule)
		}
	}
	return nil
}

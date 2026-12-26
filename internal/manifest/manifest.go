package manifest

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/sgash708/skillctl/internal/skillsrepo"
	"gopkg.in/yaml.v3"
)

// Meta represents the marketplace name and owner written to marketplace.json.
type Meta struct {
	Name  string
	Owner string
}

var jsonMarshalIndent = json.MarshalIndent
var yamlMarshal = yaml.Marshal

// Plugin deliberately has no version. Claude Code installs an update only when the version changes,
// so a fixed one would keep users on the first copy they installed. Without it, Claude Code uses the
// git commit of the skill repository.
type Plugin struct {
	Name        string `json:"name"`
	Source      string `json:"source"`
	Description string `json:"description"`
}

type Owner struct {
	Name string `json:"name"`
}

type Marketplace struct {
	Name    string   `json:"name"`
	Owner   Owner    `json:"owner"`
	Plugins []Plugin `json:"plugins"`
}

// PluginManifest has no version for the same reason as Plugin.
type PluginManifest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// OpenAIYAML represents the contents of agents/openai.yaml for Codex.
// Field spec: https://developers.openai.com/codex/skills (agents/openai.yaml)
type OpenAIYAML struct {
	Interface    *OpenAIInterface    `yaml:"interface,omitempty"`
	Dependencies *OpenAIDependencies `yaml:"dependencies,omitempty"`
	Policy       OpenAIPolicy        `yaml:"policy"`
}

type OpenAIInterface struct {
	DisplayName      string `yaml:"display_name,omitempty"`
	ShortDescription string `yaml:"short_description,omitempty"`
	IconSmall        string `yaml:"icon_small,omitempty"`
	IconLarge        string `yaml:"icon_large,omitempty"`
	BrandColor       string `yaml:"brand_color,omitempty"`
	DefaultPrompt    string `yaml:"default_prompt,omitempty"`
}

type OpenAIDependencies struct {
	Tools []OpenAITool `yaml:"tools,omitempty"`
}

type OpenAITool struct {
	Type        string `yaml:"type"`
	Value       string `yaml:"value"`
	Description string `yaml:"description,omitempty"`
	Transport   string `yaml:"transport,omitempty"`
	URL         string `yaml:"url,omitempty"`
}

type OpenAIPolicy struct {
	AllowImplicitInvocation bool `yaml:"allow_implicit_invocation"`
}

// BuildOpenAIYAML builds the contents of agents/openai.yaml from a skill's frontmatter.
// A skill that specifies neither a codex section nor disable-model-invocation is treated as not to be generated (ok=false),
// so as not to mass-produce noise files containing only default values.
func BuildOpenAIYAML(s skillsrepo.Skill) (OpenAIYAML, bool) {
	return buildOpenAIYAML(s, readableText)
}

// readableText drops white space from the start of a multi-line string, and Unicode line breaks
// from its end. yaml.v3 writes such strings in a block form that it reads back differently or not at all.
func readableText(v string) string {
	if !strings.Contains(v, "\n") {
		return v
	}
	return strings.TrimRight(strings.TrimLeftFunc(v, unicode.IsSpace), "\u0085\u2028\u2029")
}

func buildOpenAIYAML(s skillsrepo.Skill, text func(string) string) (OpenAIYAML, bool) {
	if s.Codex == nil && !s.DisableModelInvocation {
		return OpenAIYAML{}, false
	}

	y := OpenAIYAML{
		Policy: OpenAIPolicy{AllowImplicitInvocation: !s.DisableModelInvocation},
	}

	if c := s.Codex; c != nil {
		iface := OpenAIInterface{
			DisplayName:      text(c.DisplayName),
			ShortDescription: text(c.ShortDescription),
			IconSmall:        text(c.IconSmall),
			IconLarge:        text(c.IconLarge),
			BrandColor:       text(c.BrandColor),
			DefaultPrompt:    text(c.DefaultPrompt),
		}
		if iface != (OpenAIInterface{}) {
			y.Interface = &iface
		}
		if len(c.Dependencies) > 0 {
			deps := &OpenAIDependencies{}
			for _, t := range c.Dependencies {
				deps.Tools = append(deps.Tools, OpenAITool{
					Type:        text(t.Type),
					Value:       text(t.Value),
					Description: text(t.Description),
					Transport:   text(t.Transport),
					URL:         text(t.URL),
				})
			}
			y.Dependencies = deps
		}
	}

	return y, true
}

func BuildMarketplace(meta Meta, skills []skillsrepo.Skill) Marketplace {
	plugins := make([]Plugin, 0, len(skills))
	for _, s := range skills {
		plugins = append(plugins, Plugin{
			Name:        s.Name,
			Source:      "./" + s.Dir,
			Description: s.Description,
		})
	}
	return Marketplace{
		Name:    meta.Name,
		Owner:   Owner{Name: meta.Owner},
		Plugins: plugins,
	}
}

func BuildPluginManifest(s skillsrepo.Skill) PluginManifest {
	return PluginManifest{Name: s.Name, Description: s.Description}
}

// isLegacyOpenAIYAML reports whether data is what v0.1.1 and earlier wrote for s, when
// readableText did not exist yet.
func isLegacyOpenAIYAML(data []byte, s skillsrepo.Skill) bool {
	y, ok := buildOpenAIYAML(s, func(v string) string { return v })
	if !ok {
		return false
	}
	out, err := yaml.Marshal(y)
	return err == nil && sameText(data, out)
}

// isGeneratedOpenAIYAML reports whether data is a file that generate itself wrote.
// The generated file has no marker, so this relies on its exact form: reading it and
// writing it again gives the same text. Comments, unknown keys or other formatting mean
// that a person wrote or edited it.
func isGeneratedOpenAIYAML(data []byte) bool {
	var y OpenAIYAML
	if err := yaml.Unmarshal(data, &y); err != nil {
		return false
	}
	out, err := yaml.Marshal(y)
	return err == nil && sameText(data, out)
}

func handWrittenConflictError(s skillsrepo.Skill) error {
	return fmt.Errorf("%s differs from what skillctl generates, so it is not overwritten: write its settings in the frontmatter of %s, then delete it and run `skillctl generate` again "+
		"(the keys under `interface:` go directly under `codex:`, `dependencies:` goes under `codex:`, and `allow_implicit_invocation: false` becomes `disable-model-invocation: true`)",
		filepath.Join(s.Dir, "agents", "openai.yaml"), filepath.Join(s.Dir, "SKILL.md"))
}

// findHandWritten returns the directories of the skills whose agents/openai.yaml was written by hand
// and must be kept. It errors if such a file is also a generation target.
func findHandWritten(root string, skills []skillsrepo.Skill) (map[string]bool, error) {
	keep := map[string]bool{}
	for _, s := range skills {
		data, err := os.ReadFile(openAIYAMLPath(root, s))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if isGeneratedOpenAIYAML(data) || isLegacyOpenAIYAML(data, s) {
			continue
		}
		if _, ok := BuildOpenAIYAML(s); ok {
			return nil, handWrittenConflictError(s)
		}
		keep[s.Dir] = true
	}
	return keep, nil
}

func marketplacePath(root string) string {
	return filepath.Join(root, ".claude-plugin", "marketplace.json")
}

func pluginPath(root string, s skillsrepo.Skill) string {
	return filepath.Join(root, s.Dir, ".claude-plugin", "plugin.json")
}

func openAIYAMLPath(root string, s skillsrepo.Skill) string {
	return filepath.Join(root, s.Dir, "agents", "openai.yaml")
}

// Change is one file that Write wrote or removed.
type Change struct {
	Path    string // relative to the root
	Removed bool
}

func Write(root string, meta Meta, skills []skillsrepo.Skill) ([]Change, error) {
	var changes []Change

	mp := BuildMarketplace(meta, skills)
	mpBytes, err := jsonMarshalIndent(mp, "", "  ")
	if err != nil {
		return nil, err
	}
	// Look for conflicts before writing anything, so that an error leaves every file untouched.
	handWritten, err := findHandWritten(root, skills)
	if err != nil {
		return nil, err
	}

	mpPath := marketplacePath(root)
	if err := os.MkdirAll(filepath.Dir(mpPath), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(mpPath, append(mpBytes, '\n'), 0o644); err != nil {
		return nil, err
	}
	changes = append(changes, Change{Path: filepath.Join(".claude-plugin", "marketplace.json")})

	for _, s := range skills {
		pm := BuildPluginManifest(s)
		pmBytes, err := jsonMarshalIndent(pm, "", "  ")
		if err != nil {
			return nil, err
		}
		p := pluginPath(root, s)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(p, append(pmBytes, '\n'), 0o644); err != nil {
			return nil, err
		}
		changes = append(changes, Change{Path: filepath.Join(s.Dir, ".claude-plugin", "plugin.json")})

		if handWritten[s.Dir] {
			continue
		}
		oaiPath := openAIYAMLPath(root, s)
		if y, ok := BuildOpenAIYAML(s); ok {
			yBytes, err := yamlMarshal(y)
			if err != nil {
				return nil, err
			}
			if err := os.MkdirAll(filepath.Dir(oaiPath), 0o755); err != nil {
				return nil, err
			}
			if err := os.WriteFile(oaiPath, yBytes, 0o644); err != nil {
				return nil, err
			}
			changes = append(changes, Change{Path: filepath.Join(s.Dir, "agents", "openai.yaml")})
		} else if err := os.Remove(oaiPath); err == nil {
			changes = append(changes, Change{Path: filepath.Join(s.Dir, "agents", "openai.yaml"), Removed: true})
		} else if !os.IsNotExist(err) {
			return nil, err
		}
	}

	return changes, nil
}

// sameText compares a file on disk with generated content, ignoring CRLF line endings:
// Git on Windows checks files out with CRLF by default, and that does not make them stale.
func sameText(got, want []byte) bool {
	return strings.ReplaceAll(string(got), "\r\n", "\n") == string(want)
}

func Check(root string, meta Meta, skills []skillsrepo.Skill) ([]string, error) {
	var stale []string

	wantMP := BuildMarketplace(meta, skills)
	wantMPBytes, err := jsonMarshalIndent(wantMP, "", "  ")
	if err != nil {
		return nil, err
	}
	gotMPBytes, err := os.ReadFile(marketplacePath(root))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		stale = append(stale, ".claude-plugin/marketplace.json")
	case err != nil:
		return nil, err
	case !sameText(gotMPBytes, append(wantMPBytes, '\n')):
		stale = append(stale, ".claude-plugin/marketplace.json")
	}

	for _, s := range skills {
		wantPM := BuildPluginManifest(s)
		wantPMBytes, err := jsonMarshalIndent(wantPM, "", "  ")
		if err != nil {
			return nil, err
		}
		gotPMBytes, err := os.ReadFile(pluginPath(root, s))
		switch {
		case errors.Is(err, fs.ErrNotExist):
			stale = append(stale, filepath.Join(s.Dir, ".claude-plugin", "plugin.json"))
		case err != nil:
			return nil, err
		case !sameText(gotPMBytes, append(wantPMBytes, '\n')):
			stale = append(stale, filepath.Join(s.Dir, ".claude-plugin", "plugin.json"))
		}

		oaiPath := openAIYAMLPath(root, s)
		wantY, wantOK := BuildOpenAIYAML(s)
		gotYBytes, err := os.ReadFile(oaiPath)
		switch {
		case !wantOK && errors.Is(err, fs.ErrNotExist):
			// Not a generation target and no actual file exists: up to date
		case !wantOK && err == nil && !isGeneratedOpenAIYAML(gotYBytes):
			// Written by hand: generate leaves it alone
		case !wantOK && err == nil:
			// The codex section etc. was removed but the generated file remains: stale
			stale = append(stale, filepath.Join(s.Dir, "agents", "openai.yaml"))
		case !wantOK:
			return nil, err
		case errors.Is(err, fs.ErrNotExist):
			stale = append(stale, filepath.Join(s.Dir, "agents", "openai.yaml"))
		case err != nil:
			return nil, err
		default:
			wantYBytes, err := yamlMarshal(wantY)
			if err != nil {
				return nil, err
			}
			legacy := isLegacyOpenAIYAML(gotYBytes, s)
			switch {
			case sameText(gotYBytes, wantYBytes):
			case legacy && yaml.Unmarshal(gotYBytes, &OpenAIYAML{}) == nil:
				// Written by an earlier version from the same settings, and readable: up to date
			case legacy || isGeneratedOpenAIYAML(gotYBytes):
				stale = append(stale, filepath.Join(s.Dir, "agents", "openai.yaml"))
			default:
				return nil, handWrittenConflictError(s)
			}
		}
	}

	return stale, nil
}

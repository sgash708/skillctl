package pluginclient

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Tool interface {
	Name() string
	MarketplaceListArgs() []string
	MarketplaceAddArgs(source string) []string
	MarketplaceUpdateArgs(name string) []string
	// UpdateNote returns what the user should know after a successful marketplace update, or "".
	UpdateNote(res Result, marketplaceName string) string
	InstallArgs(pluginID string) []string
	ParseMarketplaceEntries(stdout string) ([]MarketplaceEntry, error)
	ParseInstallResult(res Result) (ok bool, message string, err error)
}

// MarketplaceEntry represents one item of `<tool> plugin marketplace list --json`.
// Source is a best-effort recovery of the source (URL/local path) passed at registration,
// extracted from different JSON fields depending on the tool/kind. If it cannot be recovered it is
// an empty string (in which case the caller skips the source equality comparison).
type MarketplaceEntry struct {
	Name   string
	Source string
}

// --- Claude ---

type ClaudeTool struct{}

func (ClaudeTool) Name() string { return "claude" }

func (ClaudeTool) MarketplaceListArgs() []string {
	return []string{"plugin", "marketplace", "list", "--json"}
}

func (ClaudeTool) MarketplaceAddArgs(source string) []string {
	return []string{"plugin", "marketplace", "add", source}
}

func (ClaudeTool) MarketplaceUpdateArgs(name string) []string {
	return []string{"plugin", "marketplace", "update", name}
}

// UpdateNote is always empty: Claude Code keeps the installed version of the other plugins.
func (ClaudeTool) UpdateNote(Result, string) string { return "" }

func (ClaudeTool) InstallArgs(pluginID string) []string {
	return []string{"plugin", "install", pluginID, "--yes", "--json"}
}

func (ClaudeTool) ParseMarketplaceEntries(stdout string) ([]MarketplaceEntry, error) {
	var raw []struct {
		Name string `json:"name"`
		Repo string `json:"repo"`
		Path string `json:"path"`
		URL  string `json:"url"`
	}
	if err := json.Unmarshal([]byte(stdout), &raw); err != nil {
		return nil, err
	}
	var entries []MarketplaceEntry
	for _, r := range raw {
		source := r.Repo
		if source == "" {
			source = r.Path
		}
		if source == "" {
			source = r.URL
		}
		entries = append(entries, MarketplaceEntry{Name: r.Name, Source: source})
	}
	return entries, nil
}

func (ClaudeTool) ParseInstallResult(res Result) (bool, string, error) {
	var payload struct {
		Outcome string `json:"outcome"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &payload); err != nil {
		// claude does not always answer in JSON (for example, a version without `--json` prints a usage error
		// to stderr), so show what it said instead of only the parse error.
		if res.ExitCode != 0 {
			return false, "", fmt.Errorf("claude: install failed (exit %d): %s", res.ExitCode, res.output())
		}
		return false, "", fmt.Errorf("claude: install did not return the expected JSON (%w): %s", err, res.output())
	}
	return payload.Outcome == "ok", payload.Message, nil
}

// --- Codex ---

type CodexTool struct{}

func (CodexTool) Name() string { return "codex" }

func (CodexTool) MarketplaceListArgs() []string {
	return []string{"plugin", "marketplace", "list", "--json"}
}

func (CodexTool) MarketplaceAddArgs(source string) []string {
	return []string{"plugin", "marketplace", "add", source, "--json"}
}

func (CodexTool) MarketplaceUpdateArgs(name string) []string {
	return []string{"plugin", "marketplace", "upgrade", name, "--json"}
}

// UpdateNote tells the user that Codex also updates every plugin already installed from the marketplace.
// It is empty when the marketplace was already up to date, or when the output cannot be read.
func (CodexTool) UpdateNote(res Result, marketplaceName string) string {
	var payload struct {
		UpgradedRoots []string `json:"upgradedRoots"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &payload); err != nil || len(payload.UpgradedRoots) == 0 {
		return ""
	}
	return fmt.Sprintf("note: codex refreshed marketplace %q, so any other skills installed from it were updated to the latest version too", marketplaceName)
}

func (CodexTool) InstallArgs(pluginID string) []string {
	return []string{"plugin", "add", pluginID, "--json"}
}

func (CodexTool) ParseMarketplaceEntries(stdout string) ([]MarketplaceEntry, error) {
	var payload struct {
		Marketplaces []struct {
			Name              string `json:"name"`
			MarketplaceSource struct {
				Source string `json:"source"`
			} `json:"marketplaceSource"`
		} `json:"marketplaces"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		return nil, err
	}
	var entries []MarketplaceEntry
	for _, m := range payload.Marketplaces {
		entries = append(entries, MarketplaceEntry{Name: m.Name, Source: m.MarketplaceSource.Source})
	}
	return entries, nil
}

func (CodexTool) ParseInstallResult(res Result) (bool, string, error) {
	if res.ExitCode != 0 {
		return false, res.output(), nil
	}
	var payload struct {
		PluginID string `json:"pluginId"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &payload); err != nil || payload.PluginID == "" {
		return true, strings.TrimSpace(res.Stdout), nil // not the expected JSON, so show what codex said
	}
	return true, "Installed plugin: " + payload.PluginID, nil
}

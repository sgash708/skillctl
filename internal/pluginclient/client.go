package pluginclient

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

type Client struct {
	Tool   Tool
	Runner Runner
}

func NewClient(tool Tool, runner Runner) *Client {
	return &Client{Tool: tool, Runner: runner}
}

// githubSource matches the notations for a repository on github.com that claude and codex accept:
// owner/repo, https://, ssh:// and git@github.com:. A bare "a/b" is always a GitHub repository to them, even
// if a directory of that name exists; "." is not allowed in owner, so "./dir" and "../dir" do not match.
// The user part allows only plain characters: "?", "#" or "\\" there would end the host name, so in
// "https://example.com?@github.com/a/b" the host is example.com.
var githubSource = regexp.MustCompile(`^(?:https://(?:[a-z0-9._:-]+@)?github\.com/|ssh://git@github\.com/|git@github\.com:)?([a-z0-9_-]+/[a-z0-9._-]+)$`)

// normalizeMarketplaceSource makes sources comparable while ignoring notation differences: a trailing "/" or
// ".git", the ways to write the same GitHub repository, and relative paths or symlinks to the same directory.
func normalizeMarketplaceSource(s string) string {
	trimmed := strings.TrimSuffix(strings.TrimSuffix(s, "/"), ".git")
	// GitHub ignores case in owner and repository names. Non-ASCII values are left out because ToLower turns
	// some letters into ASCII ones ("İ" into "i"), which would make another host look like github.com.
	isASCII := strings.IndexFunc(trimmed, func(r rune) bool { return r > unicode.MaxASCII }) < 0
	if m := githubSource.FindStringSubmatch(strings.ToLower(trimmed)); m != nil && isASCII {
		return "https://github.com/" + m[1]
	}
	// The CLIs register a local directory by its absolute path.
	abs, _ := filepath.Abs(s) // Abs fails only when the working directory cannot be determined
	if dir, err := filepath.EvalSymlinks(abs); err == nil {
		return dir
	}
	return trimmed
}

func (c *Client) EnsureMarketplace(ctx context.Context, marketplaceName, source string) error {
	listRes, err := c.Runner.Run(ctx, c.Tool.Name(), c.Tool.MarketplaceListArgs()...)
	if err != nil {
		return fmt.Errorf("%s: marketplace list: %w", c.Tool.Name(), err)
	}
	if listRes.ExitCode != 0 {
		return fmt.Errorf("%s: marketplace list failed (exit %d): %s", c.Tool.Name(), listRes.ExitCode, listRes.output())
	}
	entries, err := c.Tool.ParseMarketplaceEntries(listRes.Stdout)
	if err != nil {
		return fmt.Errorf("%s: marketplace list did not return the expected JSON (%w): %s", c.Tool.Name(), err, listRes.output())
	}
	for _, e := range entries {
		if e.Name != marketplaceName {
			continue
		}
		// If e.Source is empty (= the registration source could not be recovered from this tool/entry),
		// there is nothing to base a decision on, so fall back to the existing behavior of "do nothing if already registered".
		if e.Source != "" && normalizeMarketplaceSource(e.Source) != normalizeMarketplaceSource(source) {
			return fmt.Errorf("%s: marketplace %q is already registered from a different source (%s); run `%s plugin marketplace remove %s` first if you want to switch sources", c.Tool.Name(), marketplaceName, e.Source, c.Tool.Name(), marketplaceName)
		}
		return nil
	}
	if err := c.checkMarketplaceName(entries, marketplaceName, source); err != nil {
		return err
	}

	addRes, err := c.Runner.Run(ctx, c.Tool.Name(), c.Tool.MarketplaceAddArgs(source)...)
	if err != nil {
		return fmt.Errorf("%s: marketplace add: %w", c.Tool.Name(), err)
	}
	if addRes.ExitCode != 0 {
		if lacksManifest(addRes.output()) {
			return fmt.Errorf("%s: %s has no .claude-plugin/marketplace.json. Check that the name is right. If it is, the repository is not ready for skillctl: its owner has to run `skillctl generate` (and push the result, if it is on GitHub). Marketplace add failed (exit %d): %s", c.Tool.Name(), source, addRes.ExitCode, addRes.output())
		}
		return fmt.Errorf("%s: marketplace add failed (exit %d): %s", c.Tool.Name(), addRes.ExitCode, addRes.output())
	}

	// The tool registers the marketplace under the name in its marketplace.json, which may not be the
	// expected one. The check is best-effort: if the list cannot be read, the install reports the problem.
	listRes, err = c.Runner.Run(ctx, c.Tool.Name(), c.Tool.MarketplaceListArgs()...)
	if err != nil {
		return nil
	}
	entries, err = c.Tool.ParseMarketplaceEntries(listRes.Stdout)
	if err != nil {
		return nil
	}
	return c.checkMarketplaceName(entries, marketplaceName, source)
}

// lacksManifest reports whether a failed marketplace add says that the source was read but has no
// marketplace.json. If a CLI changes its wording, only the advice is lost.
func lacksManifest(output string) bool {
	return strings.Contains(output, "Marketplace file not found at") || // claude
		strings.Contains(output, "does not contain a supported manifest") // codex
}

// checkMarketplaceName returns an error when source is registered, but only under another name.
func (c *Client) checkMarketplaceName(entries []MarketplaceEntry, marketplaceName, source string) error {
	other := ""
	for _, e := range entries {
		if e.Name == marketplaceName {
			return nil
		}
		if e.Source != "" && normalizeMarketplaceSource(e.Source) == normalizeMarketplaceSource(source) {
			other = e.Name
		}
	}
	if other == "" {
		return nil
	}
	return fmt.Errorf("%s: the marketplace at %s is named %q, not %q; run the command again with --marketplace %s", c.Tool.Name(), source, other, marketplaceName, other)
}

// Install installs pluginID ("<plugin>@<marketplace>"). The CLIs look plugins up in a local copy of
// the marketplace, which does not know skills published after it was registered. So when the install
// is refused, Install refreshes that copy and tries once more.
func (c *Client) Install(ctx context.Context, pluginID string) (bool, string, error) {
	ok, msg, err := c.install(ctx, pluginID)
	if ok || err != nil {
		return ok, msg, err
	}
	marketplaceName := pluginID[strings.LastIndex(pluginID, "@")+1:]
	res, updateErr := c.Runner.Run(ctx, c.Tool.Name(), c.Tool.MarketplaceUpdateArgs(marketplaceName)...)
	if updateErr == nil && res.ExitCode == 0 {
		ok, msg, err = c.install(ctx, pluginID)
		if note := c.Tool.UpdateNote(res, marketplaceName); note != "" && err == nil {
			msg = strings.TrimSpace(msg) + "\n" + note
		}
		return ok, msg, err
	}
	if reason := refreshFailure(res, updateErr); reason != "" {
		msg = fmt.Sprintf("%s\nThe marketplace could not be refreshed either, so the skill list may be out of date: %s", strings.TrimSpace(msg), reason)
	}
	return ok, msg, err
}

// refreshFailure returns why a marketplace could not be refreshed, or "" if that is expected: Codex
// reads a local marketplace in place and refuses to refresh it.
func refreshFailure(res Result, err error) string {
	if err != nil {
		return err.Error()
	}
	reason := strings.TrimSpace(res.Stderr)
	if reason == "" {
		reason = strings.TrimSpace(res.Stdout)
	}
	if strings.Contains(reason, "not configured as a Git marketplace") {
		return ""
	}
	if reason == "" {
		return fmt.Sprintf("exit code %d", res.ExitCode)
	}
	return reason
}

func (c *Client) install(ctx context.Context, pluginID string) (bool, string, error) {
	res, err := c.Runner.Run(ctx, c.Tool.Name(), c.Tool.InstallArgs(pluginID)...)
	if err != nil {
		return false, "", fmt.Errorf("%s: install: %w", c.Tool.Name(), err)
	}
	return c.Tool.ParseInstallResult(res)
}

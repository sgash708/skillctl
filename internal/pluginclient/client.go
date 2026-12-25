package pluginclient

import (
	"context"
	"fmt"
	"strings"
)

type Client struct {
	Tool   Tool
	Runner Runner
}

func NewClient(tool Tool, runner Runner) *Client {
	return &Client{Tool: tool, Runner: runner}
}

// normalizeMarketplaceSource makes sources comparable while ignoring trivial notation differences such as
// a trailing "/" or ".git".
func normalizeMarketplaceSource(s string) string {
	s = strings.TrimSuffix(s, "/")
	s = strings.TrimSuffix(s, ".git")
	return s
}

func (c *Client) EnsureMarketplace(ctx context.Context, marketplaceName, source string) error {
	listRes, err := c.Runner.Run(ctx, c.Tool.Name(), c.Tool.MarketplaceListArgs()...)
	if err != nil {
		return fmt.Errorf("%s: marketplace list: %w", c.Tool.Name(), err)
	}
	entries, err := c.Tool.ParseMarketplaceEntries(listRes.Stdout)
	if err != nil {
		return fmt.Errorf("%s: parse marketplace list: %w", c.Tool.Name(), err)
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

	addRes, err := c.Runner.Run(ctx, c.Tool.Name(), c.Tool.MarketplaceAddArgs(source)...)
	if err != nil {
		return fmt.Errorf("%s: marketplace add: %w", c.Tool.Name(), err)
	}
	if addRes.ExitCode != 0 {
		return fmt.Errorf("%s: marketplace add failed (exit %d): %s", c.Tool.Name(), addRes.ExitCode, addRes.Stderr)
	}
	return nil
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
		return c.install(ctx, pluginID)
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

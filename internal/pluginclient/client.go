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
	if err := c.checkMarketplaceName(entries, marketplaceName, source); err != nil {
		return err
	}

	addRes, err := c.Runner.Run(ctx, c.Tool.Name(), c.Tool.MarketplaceAddArgs(source)...)
	if err != nil {
		return fmt.Errorf("%s: marketplace add: %w", c.Tool.Name(), err)
	}
	if addRes.ExitCode != 0 {
		return fmt.Errorf("%s: marketplace add failed (exit %d): %s", c.Tool.Name(), addRes.ExitCode, addRes.Stderr)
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

func (c *Client) Install(ctx context.Context, pluginID string) (bool, string, error) {
	res, err := c.Runner.Run(ctx, c.Tool.Name(), c.Tool.InstallArgs(pluginID)...)
	if err != nil {
		return false, "", fmt.Errorf("%s: install: %w", c.Tool.Name(), err)
	}
	return c.Tool.ParseInstallResult(res)
}

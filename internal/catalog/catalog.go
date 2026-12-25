package catalog

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/sgash708/skillctl/internal/manifest"
	"github.com/sgash708/skillctl/internal/pluginclient"
)

// ghExitAuthRequired is the exit code gh uses when it has no login (see `gh help exit-codes`).
const ghExitAuthRequired = 4

// WithoutList says how to import without the list, which needs neither gh nor a terminal. It refers to
// the command the user typed, because its other flags (--source, --target) still matter.
const WithoutList = "name the skills instead: run the same command with the skill names after `import`, such as `skillctl import code-review ...`"

func Fetch(ctx context.Context, runner pluginclient.Runner, owner, repo string) ([]manifest.Plugin, error) {
	path := fmt.Sprintf("repos/%s/%s/contents/.claude-plugin/marketplace.json", owner, repo)
	res, err := runner.Run(ctx, "gh", "api", path)
	if errors.Is(err, exec.ErrNotFound) {
		return nil, fmt.Errorf("the GitHub CLI (gh) was not found in PATH, and choosing from a list needs it. Install it from https://cli.github.com and run `gh auth login`, or %s", WithoutList)
	}
	if err != nil {
		return nil, fmt.Errorf("catalog: gh api: %w", err)
	}
	if res.ExitCode == ghExitAuthRequired {
		return nil, fmt.Errorf("the GitHub CLI (gh) is not logged in, and choosing from a list needs it. Run `gh auth login`, or %s", WithoutList)
	}
	if res.ExitCode != 0 && strings.Contains(res.Stderr, "HTTP 404") {
		return nil, fmt.Errorf(".claude-plugin/marketplace.json was not found in %s/%s. Check the repository name, and that your gh account can read it if it is private. If both are right, the repository is not ready for skillctl: its owner has to run `skillctl generate` and push the result", owner, repo)
	}
	if res.ExitCode != 0 {
		return nil, fmt.Errorf("catalog: gh api failed (exit %d): %s", res.ExitCode, res.Stderr)
	}

	var payload struct {
		Content string `json:"content"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &payload); err != nil {
		return nil, fmt.Errorf("catalog: parse gh api response: %w", err)
	}

	decoded, err := base64.StdEncoding.DecodeString(payload.Content)
	if err != nil {
		return nil, fmt.Errorf("catalog: decode content: %w", err)
	}

	var mp manifest.Marketplace
	if err := json.Unmarshal(decoded, &mp); err != nil {
		return nil, fmt.Errorf("catalog: parse marketplace.json: %w", err)
	}

	return mp.Plugins, nil
}

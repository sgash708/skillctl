package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"sort"
	"strings"

	"github.com/sgash708/skillctl/internal/catalog"
	"github.com/sgash708/skillctl/internal/pluginclient"
	"github.com/sgash708/skillctl/internal/ui"
)

// parseRepo splits a GitHub repository spec in "owner/name" form into owner and name.
func parseRepo(repo string) (owner, name string, err error) {
	if repo == "" {
		return "", "", fmt.Errorf("--repo is required: pass the GitHub repository that hosts the skills as --repo owner/name, or set SKILLCTL_REPO")
	}
	parts := strings.Split(repo, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid --repo %q (want owner/name)", repo)
	}
	return parts[0], parts[1], nil
}

type importResult struct {
	Skill   string
	Target  string
	OK      bool
	Message string
}

// runImport imports the given skillIDs into the given targets ("claude", "codex").
// skillIDs is always an explicit list of skill names decided by the caller, with no special
// handling such as "empty means all skills" (an empty list simply yields an empty result). The only
// way to select "all skills" is the interactive picker, which returns the user's choice as an
// explicit list of skill names. Runs using the existing Client for each target.
func runImport(ctx context.Context, clients map[string]*pluginclient.Client, marketplaceName string, skillIDs []string, targets []string) []importResult {
	var results []importResult
	for _, skill := range skillIDs {
		for _, target := range targets {
			client, ok := clients[target]
			if !ok {
				continue
			}
			pluginID := skill + "@" + marketplaceName
			ok2, msg, err := client.Install(ctx, pluginID)
			if err != nil {
				results = append(results, importResult{Skill: skill, Target: target, OK: false, Message: err.Error()})
				continue
			}
			results = append(results, importResult{Skill: skill, Target: target, OK: ok2, Message: msg})
		}
	}
	return results
}

// availableClients returns only the clients whose CLI exists on PATH (`<name> --version`
// succeeds with exit code 0).
func availableClients(ctx context.Context, runner pluginclient.Runner) map[string]*pluginclient.Client {
	clients := map[string]*pluginclient.Client{}
	if res, err := runner.Run(ctx, "claude", "--version"); err == nil && res.ExitCode == 0 {
		clients["claude"] = pluginclient.NewClient(pluginclient.ClaudeTool{}, runner)
	}
	if res, err := runner.Run(ctx, "codex", "--version"); err == nil && res.ExitCode == 0 {
		clients["codex"] = pluginclient.NewClient(pluginclient.CodexTool{}, runner)
	}
	return clients
}

// targetAuto is the default of --target: import into whichever of the two CLIs is available. It is a value of
// its own, so that an empty --target (such as an unset variable in a script) is still rejected.
const targetAuto = "auto"

// targetsFor converts the command-line --target value (or the value chosen in interactive mode)
// into the targets slice passed to runImport. It assumes the caller has already validated it via
// validateTarget (no validation happens here).
func targetsFor(target string) []string {
	switch target {
	case "claude":
		return []string{"claude"}
	case "codex":
		return []string{"codex"}
	default: // "both" or targetAuto
		return []string{"claude", "codex"}
	}
}

// validateTarget validates the --target value (or the target chosen in interactive mode).
// Anything other than "auto"/"claude"/"codex"/"both" is rejected as an error before any client is
// touched (this prevents, for example, a typo like "cluade" from silently importing into
// both).
func validateTarget(target string) error {
	switch target {
	case targetAuto, "claude", "codex", "both":
		return nil
	default:
		return fmt.Errorf("invalid --target %q (want auto|claude|codex|both)", target)
	}
}

// checkMissingTargets handles the targets whose CLI is not available, so that none is skipped silently.
// If the user named the target (including "both"), it is an error, returned before anything is changed.
// With targetAuto the import goes to the CLIs the user has, and the one left out is reported on stderr.
// allClients must not be empty.
func checkMissingTargets(allClients map[string]*pluginclient.Client, target string, stderr io.Writer) error {
	other := map[string]string{"claude": "codex", "codex": "claude"}
	for _, t := range targetsFor(target) {
		if _, ok := allClients[t]; ok {
			continue
		}
		if target != targetAuto {
			return fmt.Errorf("the %s CLI was not found in PATH (or `%s --version` failed); nothing was imported. Install it, or import into %s only with --target %s", t, t, other[t], other[t])
		}
		fmt.Fprintf(stderr, "note: the %s CLI was not found in PATH (or `%s --version` failed); importing into %s only\n", t, t, other[t])
	}
	return nil
}

// targetForPicker returns the target that is already decided, or "" if the picker has to ask.
// There is nothing to ask when the user passed --target, or has only one of the two CLIs.
func targetForPicker(allClients map[string]*pluginclient.Client, target string) string {
	if target != targetAuto {
		return target
	}
	if len(allClients) == 1 {
		for only := range allClients {
			return only
		}
	}
	return ""
}

// filterClients narrows allClients down to only those included in targets.
func filterClients(allClients map[string]*pluginclient.Client, targets []string) map[string]*pluginclient.Client {
	filtered := make(map[string]*pluginclient.Client, len(targets))
	for _, target := range targets {
		if c, ok := allClients[target]; ok {
			filtered[target] = c
		}
	}
	return filtered
}

// ensureMarketplaces tries EnsureMarketplace for each of the clients and excludes any target that
// fails from the returned set (no install is attempted for that target).
// The reason for a failure is printed to stderr.
func ensureMarketplaces(ctx context.Context, clients map[string]*pluginclient.Client, marketplaceName, source string, stderr io.Writer) map[string]*pluginclient.Client {
	active := make(map[string]*pluginclient.Client, len(clients))
	for target, c := range clients {
		if err := c.EnsureMarketplace(ctx, marketplaceName, source); err != nil {
			fmt.Fprintf(stderr, "warning: failed to register the marketplace for %s; skipping this target: %v\n", target, err)
			continue
		}
		active[target] = c
	}
	return active
}

func printResults(w io.Writer, results []importResult) {
	for _, r := range results {
		status := "OK"
		if !r.OK {
			status = "NG"
		}
		fmt.Fprintf(w, "[%s] %s -> %s: %s\n", status, r.Skill, r.Target, r.Message)
	}
}

// runImportCmd is the body logic of the import command. It takes the runner/picker as arguments so
// that it can be tested without depending on the real CLI (exec), the real GitHub API, or a real terminal.
//
// repo is a skill repository in "owner/name" form. If marketplaceName is empty the repository name is used; if source is
// empty `https://github.com/<repo>` is used.
func runImportCmd(ctx context.Context, runner pluginclient.Runner, picker ui.Picker, args []string, target string, yes bool, repo, marketplaceName, source string, stdout, stderr io.Writer) error {
	repoOwner, repoName, err := parseRepo(repo)
	if err != nil {
		return err
	}
	if marketplaceName == "" {
		marketplaceName = repoName
	}
	if source == "" {
		source = "https://github.com/" + repo
	}

	if yes && len(args) == 0 {
		return fmt.Errorf("skillctl import --yes requires at least one skill name")
	}

	interactive := len(args) == 0 && !yes
	if err := validateTarget(target); err != nil {
		return err
	}

	allClients := availableClients(ctx, runner)
	if len(allClients) == 0 {
		return fmt.Errorf("neither the claude nor the codex CLI was found in PATH (or `--version` failed for both); nothing was imported. Install Claude Code (https://code.claude.com/docs/en/setup) or Codex (https://developers.openai.com/codex/cli), then run this again in a new terminal")
	}

	// Checked before the list is shown, so that nobody chooses skills for a CLI they do not have.
	if err := checkMissingTargets(allClients, target, stderr); err != nil {
		return err
	}

	var skillIDs []string
	if interactive {
		plugins, err := catalog.Fetch(ctx, runner, repoOwner, repoName)
		if err != nil {
			return fmt.Errorf("failed to fetch the skill list: %w", err)
		}
		if len(plugins) == 0 {
			return fmt.Errorf("%s has no skills to import: its .claude-plugin/marketplace.json lists none", repo)
		}
		items := make([]ui.Item, 0, len(plugins))
		for _, p := range plugins {
			items = append(items, ui.Item{ID: p.Name, Description: p.Description})
		}
		picked, pickedTarget, err := picker.Pick(items, targetForPicker(allClients, target))
		if err != nil {
			// The picker opens the terminal device by path (/dev/tty, or CONIN$ on Windows).
			var pathErr *fs.PathError
			if errors.As(err, &pathErr) {
				return fmt.Errorf("choosing from a list needs a terminal; %s (%w)", catalog.WithoutList, err)
			}
			return err
		}
		if len(picked) == 0 {
			return fmt.Errorf("no skill was selected, so nothing was imported; press x to select a skill, then enter")
		}
		if err := validateTarget(pickedTarget); err != nil {
			return err
		}
		skillIDs = picked
		target = pickedTarget
		if err := checkMissingTargets(allClients, target, stderr); err != nil {
			return err
		}
	} else {
		skillIDs = args
	}
	targets := targetsFor(target)

	requested := filterClients(allClients, targets)
	clients := ensureMarketplaces(ctx, requested, marketplaceName, source, stderr)
	if len(clients) == 0 {
		return fmt.Errorf("no target could be prepared for install (all marketplace registrations failed)")
	}

	sort.Strings(skillIDs)
	results := runImport(ctx, clients, marketplaceName, skillIDs, targets)
	printResults(stdout, results)

	for _, r := range results {
		if !r.OK {
			return fmt.Errorf("some imports failed")
		}
	}
	if len(clients) < len(requested) {
		return fmt.Errorf("some targets were skipped; see the warnings above")
	}
	return nil
}

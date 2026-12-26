package main

import (
	"fmt"
	"io"
	"path/filepath"

	"github.com/sgash708/skillctl/internal/manifest"
	"github.com/sgash708/skillctl/internal/skillsrepo"
	"github.com/spf13/cobra"
)

// runGenerate generates the manifests from the skills under root (with check, only verifies whether they are stale).
// It lists the changed files on out.
// In strict mode, it errors if a skill directory contains files outside the allowlist (hooks/, .mcp.json, etc.).
func runGenerate(out io.Writer, root string, meta manifest.Meta, check, strict bool) ([]string, error) {
	skills, err := skillsrepo.Scan(root)
	if err != nil {
		return nil, err
	}
	if len(skills) == 0 {
		return nil, fmt.Errorf("no skills found in %q: put each skill in its own directory directly under it, such as my-skill/SKILL.md", root)
	}
	if strict {
		if err := skillsrepo.CheckAllowedContents(root, skills); err != nil {
			return nil, err
		}
	}
	if check {
		return manifest.Check(root, meta, skills)
	}
	changes, err := manifest.Write(root, meta, skills)
	if err != nil {
		return nil, err
	}
	for _, c := range changes {
		verb := "wrote"
		if c.Removed {
			verb = "removed"
		}
		fmt.Fprintln(out, verb, filepath.Join(root, c.Path))
	}
	return nil, nil
}

// defaultMarketplaceName returns the root directory name, used when --name is omitted.
func defaultMarketplaceName(root string) string {
	abs, _ := filepath.Abs(root) // Abs fails only when the working directory cannot be determined
	return filepath.Base(abs)
}

func newGenerateCmd() *cobra.Command {
	var check, strict bool
	var name, owner string
	cmd := &cobra.Command{
		Use:   "generate [root]",
		Short: "Generate plugin.json/marketplace.json from SKILL.md files",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) > 0 {
				root = args[0]
			}
			if owner == "" {
				return fmt.Errorf("--owner is required")
			}
			if name == "" {
				name = defaultMarketplaceName(root)
			}
			stale, err := runGenerate(cmd.OutOrStdout(), root, manifest.Meta{Name: name, Owner: owner}, check, strict)
			if err != nil {
				return err
			}
			if check && len(stale) > 0 {
				for _, f := range stale {
					fmt.Fprintln(cmd.ErrOrStderr(), "stale:", f)
				}
				return fmt.Errorf("generate --check: %d file(s) are stale, run `skillctl generate` to fix", len(stale))
			}
			if check {
				fmt.Fprintln(cmd.OutOrStdout(), "Generated files are up to date.")
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "marketplace name (default: the root directory name)")
	cmd.Flags().StringVar(&owner, "owner", "", "owner name written to marketplace.json (required)")
	cmd.Flags().BoolVar(&strict, "strict", false, "reject skill directories that contain anything other than SKILL.md, README.md, .claude-plugin/, agents/ and assets/ (images only)")
	cmd.Flags().BoolVar(&check, "check", false, "do not write; only check that the generated files are up to date")
	return cmd
}

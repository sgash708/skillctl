package main

import (
	"os"
	"runtime/debug"

	"github.com/spf13/cobra"
)

func newRootCmd() *cobra.Command {
	info, _ := debug.ReadBuildInfo()
	root := &cobra.Command{
		Version:      resolveVersion(version, info),
		SilenceUsage: true,
		Use:          "skillctl",
		Short:        "Import skills from a GitHub repository into Claude Code / Codex, and generate marketplace/plugin manifests",
	}
	root.AddCommand(newGenerateCmd())
	root.AddCommand(newImportCmd())
	return root
}

func main() {
	if err := newRootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}

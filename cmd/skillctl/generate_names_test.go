package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestNewGenerateCmd_RejectsNamesNobodyCanInstall(t *testing.T) {
	root := t.TempDir()
	writeSkillFixture(t, root, "example-skill")

	for _, args := range [][]string{{}, {"--check"}} {
		cmd := newGenerateCmd()
		cmd.SetArgs(append([]string{root, "--owner", "example-org", "--name", "My Skills"}, args...))
		cmd.SetOut(io.Discard)
		cmd.SetErr(io.Discard)
		if err := cmd.Execute(); err == nil {
			t.Errorf("args %v: expected an error, got nil", args)
		}
	}
	if _, err := os.Stat(filepath.Join(root, ".claude-plugin")); !os.IsNotExist(err) {
		t.Errorf("manifests were written despite the error (stat err = %v)", err)
	}
}

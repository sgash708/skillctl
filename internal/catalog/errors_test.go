package catalog

import (
	"context"
	"os/exec"
	"strings"
	"testing"

	"github.com/sgash708/skillctl/internal/pluginclient"
)

func TestFetch_ErrorsSayWhatToDo(t *testing.T) {
	const byName = "skillctl import <skill>... --repo example-org/skills"
	tests := []struct {
		name   string
		runner fakeRunner
		want   []string
	}{
		{
			name:   "gh is not installed",
			runner: fakeRunner{err: &exec.Error{Name: "gh", Err: exec.ErrNotFound}},
			want:   []string{"not found in PATH", "https://cli.github.com", byName},
		},
		{
			name:   "gh is not logged in",
			runner: fakeRunner{res: pluginclient.Result{ExitCode: 4, Stderr: "To get started with GitHub CLI, please run:  gh auth login"}},
			want:   []string{"not logged in", "gh auth login", byName},
		},
		{
			name:   "no repository or no marketplace.json",
			runner: fakeRunner{res: pluginclient.Result{ExitCode: 1, Stderr: "gh: Not Found (HTTP 404)"}},
			want:   []string{"marketplace.json was not found in example-org/skills", "skillctl generate"},
		},
		{
			name:   "anything else shows what gh said",
			runner: fakeRunner{res: pluginclient.Result{ExitCode: 1, Stderr: "gh: rate limited (HTTP 403)"}},
			want:   []string{"rate limited (HTTP 403)"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Fetch(context.Background(), tt.runner, "example-org", "skills")
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			for _, want := range tt.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("err = %q, want containing %q", err, want)
				}
			}
		})
	}
}

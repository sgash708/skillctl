package pluginclient

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

// sequenceRunner returns its steps in order and records the commands.
type sequenceRunner struct {
	steps []sequenceStep
	calls []string
}

type sequenceStep struct {
	res Result
	err error
}

func (r *sequenceRunner) Run(ctx context.Context, name string, args ...string) (Result, error) {
	step := r.steps[len(r.calls)]
	r.calls = append(r.calls, name+" "+joinArgs(args))
	return step.res, step.err
}

func TestClient_Install_RefreshesMarketplace(t *testing.T) {
	const (
		installCmd = "codex plugin add new-skill@skills --json"
		updateCmd  = "codex plugin marketplace upgrade skills"
	)
	notFound := sequenceStep{res: Result{ExitCode: 1, Stderr: "not found"}}
	done := sequenceStep{res: Result{Stdout: "installed"}}

	tests := []struct {
		name      string
		steps     []sequenceStep
		wantOK    bool
		wantMsg   string
		wantCalls []string
	}{
		{
			name:      "no refresh when the install succeeds",
			steps:     []sequenceStep{done},
			wantOK:    true,
			wantMsg:   "installed",
			wantCalls: []string{installCmd},
		},
		{
			name:      "a skill published later is found after a refresh",
			steps:     []sequenceStep{notFound, {}, done},
			wantOK:    true,
			wantMsg:   "installed",
			wantCalls: []string{installCmd, updateCmd, installCmd},
		},
		{
			name:      "tries only once more",
			steps:     []sequenceStep{notFound, {}, notFound},
			wantMsg:   "not found",
			wantCalls: []string{installCmd, updateCmd, installCmd},
		},
		{
			name:      "a local Codex marketplace needs no refresh",
			steps:     []sequenceStep{notFound, {res: Result{ExitCode: 1, Stderr: "Error: marketplace `skills` is not configured as a Git marketplace"}}},
			wantMsg:   "not found",
			wantCalls: []string{installCmd, updateCmd},
		},
		{
			name:      "adds why the refresh failed",
			steps:     []sequenceStep{notFound, {res: Result{ExitCode: 1, Stdout: "Updating...", Stderr: "could not resolve host\n"}}},
			wantMsg:   "not found\nThe marketplace could not be refreshed either, so the skill list may be out of date: could not resolve host",
			wantCalls: []string{installCmd, updateCmd},
		},
		{
			name:      "uses stdout when stderr is empty",
			steps:     []sequenceStep{notFound, {res: Result{ExitCode: 1, Stdout: "timed out"}}},
			wantMsg:   "not found\nThe marketplace could not be refreshed either, so the skill list may be out of date: timed out",
			wantCalls: []string{installCmd, updateCmd},
		},
		{
			name:      "falls back to the exit code",
			steps:     []sequenceStep{notFound, {res: Result{ExitCode: 7}}},
			wantMsg:   "not found\nThe marketplace could not be refreshed either, so the skill list may be out of date: exit code 7",
			wantCalls: []string{installCmd, updateCmd},
		},
		{
			name:      "adds why the refresh could not run",
			steps:     []sequenceStep{notFound, {err: errors.New("exec failed")}},
			wantMsg:   "not found\nThe marketplace could not be refreshed either, so the skill list may be out of date: exec failed",
			wantCalls: []string{installCmd, updateCmd},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runner := &sequenceRunner{steps: tt.steps}
			ok, msg, err := NewClient(CodexTool{}, runner).Install(context.Background(), "new-skill@skills")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if ok != tt.wantOK || msg != tt.wantMsg {
				t.Errorf("Install() = %v, %q, want %v, %q", ok, msg, tt.wantOK, tt.wantMsg)
			}
			if !reflect.DeepEqual(runner.calls, tt.wantCalls) {
				t.Errorf("calls = %v, want %v", runner.calls, tt.wantCalls)
			}
		})
	}
}

func TestClaudeTool_MarketplaceUpdateArgs(t *testing.T) {
	want := []string{"plugin", "marketplace", "update", "skills"}
	if got := (ClaudeTool{}).MarketplaceUpdateArgs("skills"); !reflect.DeepEqual(got, want) {
		t.Errorf("MarketplaceUpdateArgs() = %v, want %v", got, want)
	}
}

package pluginclient

import (
	"context"
	"testing"
)

func TestExecRunner_Run(t *testing.T) {
	tests := []struct {
		name       string
		cmdName    string
		args       []string
		wantStdout string
		wantExit   int
		wantErr    bool
	}{
		{
			name:       "normal exit, captures stdout",
			cmdName:    "sh",
			args:       []string{"-c", "echo hello"},
			wantStdout: "hello\n",
			wantExit:   0,
		},
		{
			name:     "non-zero exit code",
			cmdName:  "sh",
			args:     []string{"-c", "exit 7"},
			wantExit: 7,
		},
		{
			name:    "nonexistent command",
			cmdName: "definitely-not-a-real-binary-xyz",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := ExecRunner{}
			got, err := r.Run(context.Background(), tt.cmdName, tt.args...)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if got.ExitCode != -1 {
					t.Errorf("ExitCode = %d, want -1", got.ExitCode)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Stdout != tt.wantStdout {
				t.Errorf("Stdout = %q, want %q", got.Stdout, tt.wantStdout)
			}
			if got.ExitCode != tt.wantExit {
				t.Errorf("ExitCode = %d, want %d", got.ExitCode, tt.wantExit)
			}
		})
	}
}

func TestResult_output(t *testing.T) {
	tests := []struct {
		name string
		res  Result
		want string
	}{
		{name: "prefers stderr", res: Result{Stdout: "out", Stderr: "err\n"}, want: "err"},
		{name: "falls back to stdout when stderr is blank", res: Result{Stdout: "out\n", Stderr: "\n"}, want: "out"},
		{
			name: "suggests an update when claude does not know a flag",
			res:  Result{ExitCode: 1, Stderr: "error: unknown option '--json'\n"},
			want: "error: unknown option '--json'\nThis CLI may be too old for skillctl. Update it and try again.",
		},
		{
			name: "suggests an update when claude does not know the command",
			res:  Result{ExitCode: 2, Stderr: "error: unknown command 'marketplace'\n"},
			want: "error: unknown command 'marketplace'\nThis CLI may be too old for skillctl. Update it and try again.",
		},
		{
			name: "suggests an update when codex does not know a flag",
			res:  Result{ExitCode: 2, Stderr: "error: unexpected argument '--json' found\n"},
			want: "error: unexpected argument '--json' found\nThis CLI may be too old for skillctl. Update it and try again.",
		},
		{
			name: "suggests an update when codex does not know the command",
			res:  Result{ExitCode: 2, Stderr: "error: unrecognized subcommand 'marketplace'\n"},
			want: "error: unrecognized subcommand 'marketplace'\nThis CLI may be too old for skillctl. Update it and try again.",
		},
		{name: "says so when nothing was printed", res: Result{}, want: "(no output)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.res.output(); got != tt.want {
				t.Errorf("output() = %q, want %q", got, tt.want)
			}
		})
	}
}

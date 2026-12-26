package pluginclient

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type fakeCall struct {
	name string
	args []string
}

type fakeRunner struct {
	calls   []fakeCall
	results map[string]Result // key: strings.Join(args, " ")
	errFor  map[string]error
}

func (f *fakeRunner) Run(ctx context.Context, name string, args ...string) (Result, error) {
	f.calls = append(f.calls, fakeCall{name: name, args: args})
	key := name + " " + joinArgs(args)
	if err, ok := f.errFor[key]; ok {
		return Result{ExitCode: -1}, err
	}
	if res, ok := f.results[key]; ok {
		return res, nil
	}
	return Result{}, nil
}

func joinArgs(args []string) string {
	out := ""
	for i, a := range args {
		if i > 0 {
			out += " "
		}
		out += a
	}
	return out
}

func TestClient_EnsureMarketplace(t *testing.T) {
	tests := []struct {
		name      string
		listRes   Result
		wantAdded bool
		wantErr   bool
		wantErrIs string // substring expected in the error, if wantErr
	}{
		{
			name:      "adds if not registered",
			listRes:   Result{ExitCode: 0, Stdout: `[]`},
			wantAdded: true,
		},
		{
			name:      "does not add if registered with the same source",
			listRes:   Result{ExitCode: 0, Stdout: `[{"name":"example-skills","source":"git","url":"https://example.com/skills"}]`},
			wantAdded: false,
		},
		{
			name:      "does not add if registered and the source differs only by a trailing / or .git (treated as the same source)",
			listRes:   Result{ExitCode: 0, Stdout: `[{"name":"example-skills","source":"git","url":"https://example.com/skills.git"}]`},
			wantAdded: false,
		},
		{
			name:      "does not add if registered but there is no source info to decide on",
			listRes:   Result{ExitCode: 0, Stdout: `[{"name":"example-skills"}]`},
			wantAdded: false,
		},
		{
			name:      "errors if registered with a different source (no automatic add/replace)",
			listRes:   Result{ExitCode: 0, Stdout: `[{"name":"example-skills","source":"directory","path":"/tmp/local-dev"}]`},
			wantAdded: false,
			wantErr:   true,
			wantErrIs: "already registered from a different source",
		},
		{
			name:      "looks only at the target name even if other marketplaces are mixed in, and does not add if the source is the same",
			listRes:   Result{ExitCode: 0, Stdout: `[{"name":"other-marketplace","source":"github","repo":"other/repo"},{"name":"example-skills","source":"git","url":"https://example.com/skills"}]`},
			wantAdded: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tool := ClaudeTool{}
			fr := &fakeRunner{
				results: map[string]Result{
					"claude " + joinArgs(tool.MarketplaceListArgs()):                            tt.listRes,
					"claude " + joinArgs(tool.MarketplaceAddArgs("https://example.com/skills")): {ExitCode: 0},
				},
			}
			c := NewClient(tool, fr)

			err := c.EnsureMarketplace(context.Background(), "example-skills", "https://example.com/skills")
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tt.wantErrIs != "" && !strings.Contains(err.Error(), tt.wantErrIs) {
					t.Errorf("err = %q, want containing %q", err.Error(), tt.wantErrIs)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			addCalled := false
			for _, call := range fr.calls {
				if reflect.DeepEqual(call.args, tool.MarketplaceAddArgs("https://example.com/skills")) {
					addCalled = true
				}
			}
			if addCalled != tt.wantAdded {
				t.Errorf("add called = %v, want %v", addCalled, tt.wantAdded)
			}
		})
	}
}

func TestClient_EnsureMarketplace_ListFails(t *testing.T) {
	tests := []struct {
		name string
	}{
		{
			name: "list fails",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tool := ClaudeTool{}
			fr := &fakeRunner{
				errFor: map[string]error{
					"claude " + joinArgs(tool.MarketplaceListArgs()): errors.New("binary not found"),
				},
			}
			c := NewClient(tool, fr)

			err := c.EnsureMarketplace(context.Background(), "example-skills", "https://example.com/skills")
			if err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}

func TestClient_EnsureMarketplace_ParseFails(t *testing.T) {
	tests := []struct {
		name string
	}{
		{
			name: "parse marketplace names fails",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tool := ClaudeTool{}
			fr := &fakeRunner{
				results: map[string]Result{
					"claude " + joinArgs(tool.MarketplaceListArgs()): {ExitCode: 0, Stdout: "invalid json"},
				},
			}
			c := NewClient(tool, fr)

			err := c.EnsureMarketplace(context.Background(), "example-skills", "https://example.com/skills")
			if err == nil || !strings.Contains(err.Error(), "invalid json") {
				t.Fatalf("err = %v, want containing what claude printed", err)
			}
		})
	}
}

func TestClient_EnsureMarketplace_ListExitCodeNonZero(t *testing.T) {
	tool := ClaudeTool{}
	fr := &fakeRunner{
		results: map[string]Result{
			"claude " + joinArgs(tool.MarketplaceListArgs()): {ExitCode: 1, Stderr: "error: unknown option '--json'\n"},
		},
	}

	err := NewClient(tool, fr).EnsureMarketplace(context.Background(), "example-skills", "https://example.com/skills")
	if err == nil || !strings.Contains(err.Error(), "marketplace list failed (exit 1): error: unknown option '--json'") {
		t.Fatalf("err = %v, want the exit code and stderr", err)
	}
}

func TestClient_EnsureMarketplace_AddFails(t *testing.T) {
	tests := []struct {
		name string
	}{
		{
			name: "marketplace add runner fails",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tool := ClaudeTool{}
			fr := &fakeRunner{
				results: map[string]Result{
					"claude " + joinArgs(tool.MarketplaceListArgs()): {ExitCode: 0, Stdout: `[]`},
				},
				errFor: map[string]error{
					"claude " + joinArgs(tool.MarketplaceAddArgs("https://example.com/skills")): errors.New("network error"),
				},
			}
			c := NewClient(tool, fr)

			err := c.EnsureMarketplace(context.Background(), "example-skills", "https://example.com/skills")
			if err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}

func TestClient_EnsureMarketplace_AddExitCodeNonZero(t *testing.T) {
	tests := []struct {
		name   string
		addRes Result
	}{
		{name: "explained on stderr", addRes: Result{ExitCode: 1, Stderr: "failed to add"}},
		{name: "explained only on stdout", addRes: Result{ExitCode: 1, Stdout: "failed to add"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tool := ClaudeTool{}
			fr := &fakeRunner{
				results: map[string]Result{
					"claude " + joinArgs(tool.MarketplaceListArgs()):                            {ExitCode: 0, Stdout: `[]`},
					"claude " + joinArgs(tool.MarketplaceAddArgs("https://example.com/skills")): tt.addRes,
				},
			}
			c := NewClient(tool, fr)

			err := c.EnsureMarketplace(context.Background(), "example-skills", "https://example.com/skills")
			if err == nil || !strings.Contains(err.Error(), "marketplace add failed (exit 1): failed to add") {
				t.Fatalf("err = %v, want the exit code and what claude printed", err)
			}
		})
	}
}

// The failures below are the real output of claude 2.1.358 and codex 0.180.0.
func TestClient_EnsureMarketplace_NotReady(t *testing.T) {
	const advice = "https://github.com/me/skills has no .claude-plugin/marketplace.json. Check that the name is right. If it is, the repository is not ready for skillctl: its owner has to run `skillctl generate` (and push the result, if it is on GitHub)."
	tests := []struct {
		name       string
		tool       Tool
		stderr     string
		wantAdvice bool
	}{
		{"claude: no manifest", ClaudeTool{}, "× Failed to add marketplace: Marketplace file not found at /tmp/x/.claude-plugin/marketplace.json", true},
		{"codex: no manifest", CodexTool{}, "Error: invalid marketplace file `/tmp/x`: marketplace root does not contain a supported manifest", true},
		{"claude: broken manifest", ClaudeTool{}, "× Failed to add marketplace: Failed to parse marketplace file at /tmp/x/.claude-plugin/marketplace.json: Invalid JSON", false},
		{"codex: broken manifest", CodexTool{}, "Error: invalid marketplace file `/tmp/x/.claude-plugin/marketplace.json`: EOF while parsing an object at line 2 column 0", false},
		{"claude: clone fails", ClaudeTool{}, "× Failed to add marketplace: Failed to clone marketplace repository: SSH authentication failed.", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list := Result{Stdout: `[]`}
			if tt.tool.Name() == "codex" {
				list.Stdout = `{"marketplaces":[]}`
			}
			runner := &sequenceRunner{steps: []sequenceStep{{res: list}, {res: Result{Stderr: tt.stderr, ExitCode: 1}}}}
			err := NewClient(tt.tool, runner).EnsureMarketplace(context.Background(), "skills", "https://github.com/me/skills")
			if err == nil {
				t.Fatal("EnsureMarketplace succeeded, want an error")
			}
			if got := strings.Contains(err.Error(), advice); got != tt.wantAdvice {
				t.Errorf("advice shown = %v, want %v: %v", got, tt.wantAdvice, err)
			}
			if !strings.Contains(err.Error(), tt.stderr) {
				t.Errorf("error does not contain the CLI's own message: %v", err)
			}
		})
	}
}

func TestClient_Install(t *testing.T) {
	tests := []struct {
		name string
	}{
		{
			name: "install succeeds",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tool := ClaudeTool{}
			fr := &fakeRunner{
				results: map[string]Result{
					"claude " + joinArgs(tool.InstallArgs("example-skill@example-skills")): {
						ExitCode: 0,
						Stdout:   `{"outcome":"ok","message":"Successfully installed plugin: example-skill@example-skills"}`,
					},
				},
			}
			c := NewClient(tool, fr)

			ok, msg, err := c.Install(context.Background(), "example-skill@example-skills")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !ok {
				t.Error("ok = false, want true")
			}
			if msg != "Successfully installed plugin: example-skill@example-skills" {
				t.Errorf("message = %q", msg)
			}
		})
	}
}

func TestClient_Install_RunnerError(t *testing.T) {
	tests := []struct {
		name string
	}{
		{
			name: "install runner error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tool := ClaudeTool{}
			fr := &fakeRunner{
				errFor: map[string]error{
					"claude " + joinArgs(tool.InstallArgs("example-skill@example-skills")): errors.New("binary not found"),
				},
			}
			c := NewClient(tool, fr)

			_, _, err := c.Install(context.Background(), "example-skill@example-skills")
			if err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}

func TestNormalizeMarketplaceSource(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "my-skills")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(base); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) }) // also lets Windows remove the temporary directory

	tests := []struct {
		name string
		a, b string
		same bool
	}{
		{name: "owner/repo and https URL", a: "octo/skills", b: "https://github.com/octo/skills", same: true},
		{name: "owner/repo and https URL with .git", a: "octo/skills", b: "https://github.com/octo/skills.git", same: true},
		{name: "https URL and scp-like SSH", a: "https://github.com/octo/skills", b: "git@github.com:octo/skills.git", same: true},
		{name: "https URL and ssh URL", a: "https://github.com/octo/skills", b: "ssh://git@github.com/octo/skills.git", same: true},
		{name: "https URL with a user name", a: "https://github.com/octo/skills", b: "https://me@github.com/octo/skills", same: true},
		{name: "GitHub names ignore case", a: "Octo/Skills", b: "https://github.com/octo/skills", same: true},
		{name: "relative and absolute path", a: "./my-skills", b: dir, same: true},
		{name: "path with a trailing slash", a: "./my-skills/", b: dir, same: true},

		{name: "another repository", a: "octo/skills", b: "https://github.com/octo/other", same: false},
		{name: "another owner", a: "octo/skills", b: "https://github.com/evil/skills", same: false},
		{name: "another host", a: "octo/skills", b: "https://example.com/octo/skills", same: false},
		{name: "a host that only starts with github.com", a: "octo/skills", b: "https://github.com.example.com/octo/skills", same: false},
		{name: "github.com in the user part", a: "octo/skills", b: "https://github.com@example.com/octo/skills", same: false},
		{name: "github.com after ? (the host is example.com)", a: "octo/skills", b: "https://example.com?@github.com/octo/skills", same: false},
		{name: "github.com after # (the host is example.com)", a: "octo/skills", b: "https://example.com#@github.com/octo/skills", same: false},
		{name: "github.com after a backslash", a: "octo/skills", b: `https://example.com\@github.com/octo/skills`, same: false},
		{name: "a letter that lowercases to ASCII in the host", a: "octo/skills", b: "https://gİthub.com/octo/skills", same: false},
		{name: "a letter that lowercases to ASCII in the name", a: "octo/kit", b: "octo/\u212Ait", same: false},
		{name: "https URL with a user name and a token", a: "octo/skills", b: "https://me:ghp_token@github.com/octo/skills", same: true},
		{name: "github.com in the path", a: "octo/skills", b: "https://example.com/github.com/octo/skills", same: false},
		{name: "case matters on other hosts", a: "https://example.com/Octo/skills", b: "https://example.com/octo/skills", same: false},
		{name: "a directory and a repository", a: "./my-skills", b: "octo/my-skills", same: false},
		{name: "a directory that no longer exists", a: "./my-skills", b: filepath.Join(base, "gone"), same: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, b := normalizeMarketplaceSource(tt.a), normalizeMarketplaceSource(tt.b)
			if (a == b) != tt.same {
				t.Errorf("%q -> %q, %q -> %q: same = %v, want %v", tt.a, a, tt.b, b, a == b, tt.same)
			}
		})
	}
}

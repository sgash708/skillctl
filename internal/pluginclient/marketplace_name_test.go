package pluginclient

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// listRunner returns lists[i] for the i-th `marketplace list`, and succeeds for everything else.
type listRunner struct {
	lists []Result
	errs  []error
	added bool
	n     int
}

func (r *listRunner) Run(ctx context.Context, name string, args ...string) (Result, error) {
	if args[2] != "list" {
		r.added = true
		return Result{}, nil
	}
	i := r.n
	r.n++
	return r.lists[i], r.errs[i]
}

func TestClient_EnsureMarketplace_NameMismatch(t *testing.T) {
	const source = "https://github.com/example-org/skills"
	empty := Result{Stdout: `[]`}
	otherName := Result{Stdout: `[{"name":"my-skills","url":"https://github.com/example-org/skills.git"}]`}
	sameName := Result{Stdout: `[{"name":"skills","url":"https://github.com/example-org/skills.git"}]`}
	unrelated := Result{Stdout: `[{"name":"unrelated","url":"https://github.com/example-org/unrelated.git"},{"name":"unknown-source"}]`}

	tests := []struct {
		name      string
		lists     []Result
		errs      []error
		wantAdded bool
		wantErr   bool
	}{
		{name: "registered under the expected name", lists: []Result{empty, sameName}, errs: []error{nil, nil}, wantAdded: true},
		{name: "registered under another name", lists: []Result{empty, otherName}, errs: []error{nil, nil}, wantAdded: true, wantErr: true},
		{name: "already registered under another name", lists: []Result{otherName}, errs: []error{nil}, wantErr: true},
		{name: "source not recognized in the list", lists: []Result{unrelated, unrelated}, errs: []error{nil, nil}, wantAdded: true},
		{name: "second list fails", lists: []Result{empty, {}}, errs: []error{nil, errors.New("exec failed")}, wantAdded: true},
		{name: "second list is not JSON", lists: []Result{empty, {Stdout: "oops"}}, errs: []error{nil, nil}, wantAdded: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runner := &listRunner{lists: tt.lists, errs: tt.errs}
			err := NewClient(ClaudeTool{}, runner).EnsureMarketplace(context.Background(), "skills", source)
			if runner.added != tt.wantAdded {
				t.Errorf("added = %v, want %v", runner.added, tt.wantAdded)
			}
			if !tt.wantErr {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), "--marketplace my-skills") {
				t.Errorf("err = %v, want it to suggest --marketplace my-skills", err)
			}
		})
	}
}

---
name: verify
description: Verify that skillctl really works by building it and running generate and import against the real claude / codex CLIs in a throwaway sandbox. Use after changing skillctl, before saying a change works or opening a pull request, and when reproducing a reported bug.
---

# Verify skillctl

Run the code checks, then use the built binary the way a user would. Unit tests replace `claude`, `codex`, `gh` and the terminal with fakes, so passing tests alone do not show that skillctl works.

## 1. Code checks

From the repository root:

```bash
cov=$(mktemp)
go test ./... -coverprofile="$cov"
go tool cover -func="$cov" | grep -v '100.0%'
go vet ./...
gofmt -l .
```

`gofmt -l` should print nothing. CI requires 100% coverage outside the files excluded in `.octocov.yml`, so the coverage list should name only those files and the total. As root, permission tests are skipped, so `internal/manifest` and `internal/skillsrepo` also appear; run as a normal user, or let CI decide.

## 2. Create the sandbox

From the repository root:

```bash
.agents/skills/verify/scripts/sandbox.sh
```

It builds the working tree and prints the path of an env file. Start **every** later command by loading that file, because shell state may not carry over between commands:

```bash
. /path/printed/above/env.sh && skillctl --version
```

Loading it moves to `$SANDBOX` and points `HOME`, `CLAUDE_CONFIG_DIR` and `CODEX_HOME` into it. It also clears other `CLAUDE_*`, `CODEX_*` and `XDG_*` variables. Never run `import` without it: that would change the user's real settings. After changing the code, create a new sandbox.

`$SANDBOX/my-skills` holds two skills, `hello` and `bye`, with no manifests yet.

The sandbox uses the `claude` and `codex` already on `PATH`. If one is missing, install it inside the sandbox:

```bash
npm install --prefix "$SANDBOX/npm" @openai/codex   # or @anthropic-ai/claude-code
ln -s "$SANDBOX/npm/node_modules/.bin/codex" "$SANDBOX/bin/codex"
```

Codex may warn that `CODEX_HOME` is under a temporary directory. That is harmless.

## 3. Use it

Do the parts your change can affect, and always at least one full `generate` then `import`. Check the exit code and the resulting state, not only the message.

**generate**

```bash
skillctl generate --owner me my-skills; echo "exit $?"
skillctl generate --owner me --check my-skills; echo "exit $?"   # 0
claude plugin validate my-skills
```

Then edit a `description` and run `--check` again: it should name the stale files and exit 1.

**import, non-interactive**

```bash
skillctl import hello --repo me/my-skills --source "$SANDBOX/my-skills" --target claude --yes; echo "exit $?"
claude plugin list --json   # contains hello@my-skills
codex plugin list --json    # after --target codex or both
```

**import, interactive.** Needs a real terminal, so use tmux. The sandbox's `gh` is a stand-in that serves the local `marketplace.json`, so run `generate` first. The target list appears only when `--target` is not given and both CLIs are available. Otherwise, skip the step marked below.

```bash
tmux -L verify new-session -d -s v -x 100 -y 30 "bash --norc"
tmux -L verify send-keys -t v ". '$SANDBOX/env.sh'; clear; skillctl import --repo me/my-skills --source \"\$SANDBOX/my-skills\"; echo \"exit \$?\"" Enter
sleep 3; tmux -L verify capture-pane -pt v      # the skill list
tmux -L verify send-keys -t v x; sleep 1        # x toggles, Enter confirms
tmux -L verify send-keys -t v Enter; sleep 1; tmux -L verify capture-pane -pt v   # the target list, or already the result
tmux -L verify send-keys -t v Enter                                               # only if the target list appeared
sleep 5; tmux -L verify capture-pane -pt v      # the result
tmux -L verify kill-server
```

**As a first-time user.** Try the mistakes your change is near: a skill name that does not exist, no `--repo`, only one of the two CLIs installed, a second run of the same command, an empty repository. Judge the output with `.agents/docs/product.md`. For file writes, external commands and text from a repository, also check `.agents/docs/threat-model.md`. Both paths are from the repository root.

## 4. Clean up and report

```bash
cd / && rm -rf "${SANDBOX:?}"   # leave the sandbox before deleting it
```

Report what you ran, what you saw, and what you did not check. Two things are never covered here: the real GitHub API, because `gh` is a stand-in, and any OS other than this one. If a CLI could not be installed, say that its target is unverified.

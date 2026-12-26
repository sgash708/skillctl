# Product

Use this to decide whether something is a problem, and which fix is right.

## Who it is for

1. **People importing skills.** They have a repository name from a colleague or a README, and Claude Code, Codex, or both. Many have only one of the two. They may not know what a marketplace or a plugin is.
2. **People publishing skills.** They have a repository of `SKILL.md` files and want others to be able to install them. They run `generate` by hand, then `generate --check` in CI.

The first run matters most. Someone who has read only the README should get from installing skillctl to a working skill without reading the source.

## What it promises

- **A result you can trust.** Exit code 0 means everything that was asked for happened. If part of it was skipped or failed, the output says which part, and why.
- **Errors that lead somewhere.** An error names what went wrong in terms of what the user typed, and the next thing to do. A missing tool, a missing login and a wrong name are different errors.
- **No surprises on disk.** `generate` changes only the files it documents as generated. `--check` changes nothing. `import` changes only the targets the user chose.
- **The same input gives the same output.** `generate` is deterministic, so `--check` works in CI on every OS.
- **The README is true.** Each command in it works as written. If behavior and README differ, one of them is a bug.

## How to choose

When goals conflict, the earlier one wins:

1. Do not damage the user's files or settings, and do not report success that did not happen.
2. Let a first-time user finish without help.
3. Keep existing commands, flags and generated files working. People have them in CI.
4. Keep the code small.

- Prefer a better default or a clearer message to a new flag.
- Prefer stopping with a clear error to guessing. A guess is fine when it is visible in the output and easy to undo.
- `claude`, `codex` and `gh` change without notice. When their output is not what we expect, say so and show what they said.

## Out of scope

- Hosting, searching or reviewing skills. skillctl works on the repository it is given.
- Replacing `claude plugin` or `codex plugin`. Updating and removing plugins stays with those CLIs.
  - `import` refreshes a registered marketplace only when an install is refused, because the requested skill may be newer than the local copy. With Codex, that also updates other skills installed from the same marketplace, so `import` says when it happened.
- Fast support. The project is best-effort, as the README says. Do not promise more.

## Ranking problems

- **High:** loses or overwrites the user's work, reports a false success, or blocks the documented first run.
- **Medium:** there is a way forward, but the output does not show it, or the README is wrong.
- **Low:** wording, looks, or cases that need an unusual setup.

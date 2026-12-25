# AGENTS.md

skillctl is a Go CLI that imports skills from a GitHub repository into Claude Code and Codex as plugins (`import`), and generates the manifests that make a repository installable (`generate`).

## Read before you decide

- [.agents/docs/product.md](.agents/docs/product.md): who this is for and what counts as a problem. Read it before changing behavior, messages, flags or docs.
- [.agents/docs/threat-model.md](.agents/docs/threat-model.md): what is trusted and what is not. Read it before touching file writes, external commands, or text that comes from a repository.
- [CONTRIBUTING.md](CONTRIBUTING.md): tests, coverage, formatting and commit messages.

## Layout

- `cmd/skillctl`: commands. `import_cmd.go` only wires in the real CLIs and terminal; the logic is in `import.go`.
- `internal/skillsrepo`: reads `SKILL.md` files, and the `--strict` allowlist.
- `internal/manifest`: builds, writes and checks the generated files.
- `internal/catalog`: fetches the skill list with `gh`.
- `internal/pluginclient`: runs `claude` / `codex` and parses their output.
- `internal/ui`: the interactive picker.

## Rules

- Before you say a change works, run the `verify` skill ([.agents/skills/verify/SKILL.md](.agents/skills/verify/SKILL.md)). Unit tests use fakes, so they stay green when the real CLIs change their output.
- Claude Code bundles a different skill that is also named `verify`. Ours starts with the heading "Verify skillctl". Started in this repository, Claude Code loads ours. Started elsewhere, or before these files were checked out, it can refuse `verify` or load the bundled one. In that case, read `.agents/skills/verify/SKILL.md` and follow it directly.
- When you try `import` by hand, use that skill's sandbox. Outside it, `import` changes the user's own Claude Code and Codex settings.
- Code comments and CLI messages are in English. `README.md` and `README.ja.md` say the same thing, so change them together.
- Keep pull requests small, with one purpose each. Merging and releasing (pushing a `v*` tag) are the maintainer's.

`CLAUDE.md` and `.claude/skills/verify` are symlinks to this file and to `.agents/skills/verify`. Edit the originals.

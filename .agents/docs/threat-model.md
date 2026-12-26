# Threat model

Use this to review changes that write files, run commands, or show text from a repository. Each rule is what the code should do. If the code breaks a rule, treat it as a bug, and report it as [SECURITY.md](../../SECURITY.md) describes if it can be exploited.

## What we protect

- The user's files, and their Claude Code and Codex settings.
- The user's `gh` login and git credentials. skillctl never reads them itself; the CLIs it runs use them.
- The user's decision about what to install.
- People who install from a repository whose manifests skillctl generated.

## What is trusted

| Input | Trusted? |
| --- | --- |
| Command-line arguments and `SKILLCTL_REPO` | Yes. The user chose them. They can still be mistyped. |
| The `claude`, `codex` and `gh` found on `PATH` | Yes. Their output format is not stable. |
| `marketplace.json` fetched for the picker | No. The user has not decided to trust the repository yet; reading the list is part of deciding. |
| Files under the `generate` root | No. It can be a clone of someone else's repository, or a pull request in CI. |
| The content of an installed skill | Out of scope. It runs inside the agent with the user's permissions. See below. |

## Threats and rules

**A repository makes skillctl run something else.** Plugin names from a catalog become arguments of `claude` and `codex`.
- Run commands with an argument list, never through a shell.
- A value from a repository must not be able to act as a flag of the command it is passed to.

**A repository makes `generate` touch files elsewhere.** Links or odd names inside the root can point outside it.
- Write and delete only inside the root, and only the documented generated files.

**A repository misleads the user before they decide.** Names and descriptions are shown in the terminal.
- Text from a repository must not be able to control the terminal or imitate skillctl's own output.
- Show the names that will really be installed.

**The user gets a different source from the one they asked for.** A marketplace with the same name may already be registered.
- Compare the registered source with the requested one, and stop if they differ. Never switch silently.

**A skill repository ships more than its author meant to.** Everything in a skill directory is distributed, including hooks, MCP definitions and scripts.
- `generate --strict` rejects anything outside its allowlist. Widening the allowlist needs a reason in the pull request.
- `--strict` checks file names and places. It does not judge the text of a `SKILL.md`, so never describe it as proof that a skill is safe.

**The release is tampered with.** Releases are built by GitHub Actions from a `v*` tag.
- Keep workflow permissions minimal, and add dependencies and actions only when needed.

## Not covered

- Malicious skills. Installing a skill means trusting its author. skillctl's part is to say so clearly and not to hide what is being installed.
- An attacker who already controls the user's machine, `PATH` or GitHub account.
- Flaws in `claude`, `codex`, `gh` or GitHub.

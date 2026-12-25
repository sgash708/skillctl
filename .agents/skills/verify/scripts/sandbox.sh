#!/usr/bin/env bash
# Build skillctl from the working tree and create a throwaway environment for trying it.
# Prints the path of an env file on stdout. Load that file before every command:
#
#   env_file=$(.agents/skills/verify/scripts/sandbox.sh)
#   . "$env_file"
#
# HOME, CLAUDE_CONFIG_DIR and CODEX_HOME point into the sandbox, and other CLAUDE_*, CODEX_* and
# XDG_* variables are cleared, so installs never reach the real Claude Code / Codex settings.
set -euo pipefail

repo=$(cd "$(dirname "${BASH_SOURCE[0]}")/../../../.." && pwd -P)
# pwd -P: the CLIs report resolved paths, and /var is a symlink on macOS.
sandbox=$(cd "$(mktemp -d)" && pwd -P)
mkdir -p "$sandbox"/{bin,home,claude,codex,my-skills/hello,my-skills/bye}

# Build before HOME changes, so the usual Go caches are used.
(cd "$repo" && go build -o "$sandbox/bin/skillctl" ./cmd/skillctl)

for skill in hello bye; do
  printf -- '---\nname: %s\ndescription: Say %s\n---\n\nSay %s.\n' "$skill" "$skill" "$skill" \
    >"$sandbox/my-skills/$skill/SKILL.md"
done

# Stand-in for `gh`: serves the sandbox marketplace.json the way the GitHub contents API does,
# so the interactive mode works offline and without a login.
cat >"$sandbox/bin/gh" <<'GH'
#!/usr/bin/env bash
file="$SANDBOX/my-skills/.claude-plugin/marketplace.json"
if [[ "$*" != "api repos/me/my-skills/contents/.claude-plugin/marketplace.json" || ! -f "$file" ]]; then
  echo "gh: Not Found (HTTP 404)" >&2
  exit 1
fi
printf '{"content":"%s"}\n' "$(base64 <"$file" | tr -d '\n')"
GH
chmod +x "$sandbox/bin/gh"

{
  printf 'export SANDBOX=%q\n' "$sandbox"
  cat <<'ENV'
# Drop inherited settings first: some, such as CLAUDE_CODE_PLUGIN_CACHE_DIR, move writes elsewhere.
for name in $(env | sed -nE 's/^((CLAUDE|CODEX|XDG)_[A-Za-z0-9_]*)=.*/\1/p'); do unset "$name"; done
unset SKILLCTL_REPO
export HOME="$SANDBOX/home" CLAUDE_CONFIG_DIR="$SANDBOX/claude" CODEX_HOME="$SANDBOX/codex"
export PATH="$SANDBOX/bin:$PATH"
cd "$SANDBOX"
ENV
} >"$sandbox/env.sh"

echo "$sandbox/env.sh"

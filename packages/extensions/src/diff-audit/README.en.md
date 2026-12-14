# Diff Audit (`diff-audit`)

Adds the `/diff-audit` slash command to inspect Git changes and emit a controlled `diff_summary` card.

## Usage

- `/diff-audit`: summarize working tree, staged, and untracked changes.
- `/diff-audit --staged`: inspect staged changes only.
- `/diff-audit origin/main`: compare against a specific ref or commit.

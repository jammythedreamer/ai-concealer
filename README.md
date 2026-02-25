# aic — AI Concealer

[![Go](https://img.shields.io/github/go-mod/go-version/jammythedreamer/ai-concealer)](https://go.dev/)
[![Release](https://img.shields.io/github/v/release/jammythedreamer/ai-concealer)](https://github.com/jammythedreamer/ai-concealer/releases)
[![CI](https://github.com/jammythedreamer/ai-concealer/actions/workflows/test.yml/badge.svg)](https://github.com/jammythedreamer/ai-concealer/actions/workflows/test.yml)
[![License](https://img.shields.io/github/license/jammythedreamer/ai-concealer)](LICENSE)

Hide AI config files from public repos while keeping them usable.

`aic` backs up AI configuration files (CLAUDE.md, .cursor/, Agents.md, etc.) to a private vault repo and hides them from git history via `.git/info/exclude`. Your public repo stays clean with no trace of AI tooling.

### `aic init` — AI files disappear from git status

![init demo](demo/init.gif)

<details>
<summary>More demos: conceal & restore</summary>

### `aic conceal` — save to vault, delete from project

![conceal demo](demo/conceal.gif)

### `aic restore` — bring them back

![restore demo](demo/restore.gif)

</details>

## Install

**Homebrew** (macOS)

```bash
brew install jammythedreamer/ai-concealer/aic
```

**Go**

```bash
go install github.com/jammythedreamer/ai-concealer@latest
```

**Binary**

Download from [Releases](https://github.com/jammythedreamer/ai-concealer/releases).

## Quick Start

```bash
# Initialize aic in your project
cd your-project
aic init

# Back up AI files to vault
aic save

# Check sync status
aic status

# Restore from vault
aic restore

# Hide AI files (save + delete from project)
aic conceal
```

## Commands

| Command | Description |
|---|---|
| `aic init` | Register project and set up exclude rules |
| `aic save` | Back up AI config files to vault |
| `aic restore` | Restore AI config files from vault |
| `aic conceal` | Save to vault then delete from project |
| `aic clean` | Remove aic from project, restore concealed files |
| `aic status` | Show sync status of managed files |
| `aic vault` | Manage vault registrations |
| `aic config` | Show config file paths |
| `aic completion` | Generate shell completion script |

## How It Works

```
Project                      Vault (private repo)
├── CLAUDE.md      ──save──▶ ├── github.com_user_app/
├── .cursor/       ◀─restore─│   ├── CLAUDE.md
│                             │   ├── .cursor/
│                             │   └── .aic.yml
└── .git/info/exclude         │
    (hides AI files)          └── .git/
```

1. **save** copies AI config files from project to vault, commits, and pushes
2. **restore** copies files from vault back to project
3. **conceal** saves then deletes files from the working tree
4. `.git/info/exclude` ensures AI files never appear in `git status`

## Vault Types

- **Local vault** — A git repo on disk with no remote. Default on first setup.
- **Remote vault** — Cloned from a URL. Auto push/pull on save/restore.

```bash
# Add a remote vault
aic vault add personal git@github.com:user/ai-vault.git

# Switch project to use it
aic vault use personal

# Switch back to previous vault
aic vault use -
```

## Configuration

### Default Patterns

aic manages these files by default:

```
CLAUDE.md, .claude/, .cursor/, .cursorrules, .windsurfrules,
.windsurf/, .clinerules, .roorules, .roo/, .codex/,
Agents.md, AGENTS.md, .github/copilot-instructions.md,
.continue/, .aider.conf.yml, .aiderignore
```

### Custom Patterns

Add project-specific patterns in the vault's `.aic.yml`:

```yaml
patterns:
  - src/engine/CLAUDE.md
  - docs/.claude/
```

View resolved config paths with `aic config`.

### Global Config

Located at `~/.aic/config.yml`:

```yaml
vaults:
  local: ""
  personal: "git@github.com:user/ai-config.git"
patterns:
  - CLAUDE.md
  - .cursor/
  # ... (full default list)
```

## JSON Output

Use `--json` for machine-readable output:

```bash
aic status --json
aic config --json
aic vault --json
```

## Shell Completion

```bash
# Bash
source <(aic completion bash)

# Zsh
aic completion zsh > "${fpath[1]}/_aic"

# Fish
aic completion fish | source
```

## License

See [LICENSE](LICENSE).

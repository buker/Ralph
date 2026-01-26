# Ralph - Automated Claude Code Task Runner

Ralph is a TUI tool that runs Claude Code iteratively to complete tasks from a PRD file, with progress tracking, crash recovery, usage monitoring, and real-time output streaming.

## Installation

Build the binary:
```bash
go build -o ralph
```

## Commands

### Run

Start a new run with the specified number of iterations:
```bash
./ralph run <iterations>
```

**Flags:**
- `--no-pause-on-limit` - Continue working when hitting usage limits instead of pausing

**Example:**
```bash
./ralph run 20
./ralph run 50 --no-pause-on-limit
```

### Resume

Resume from a previous incomplete run:
```bash
./ralph resume
./ralph resume --no-pause-on-limit
```

### Status

View current state and configuration without starting the TUI:
```bash
./ralph status
```

### Clean

Remove the state file to start fresh:
```bash
./ralph clean
```

### Generate

Generate tasks from a plan file:
```bash
./ralph generate <plan-file>
```

Preview the prompt without executing:
```bash
./ralph generate dry-run <plan-file>
```

**Example:**
```bash
./ralph generate docs/plans/2026-01-21-feature-plan.md
```

### Version

Show version information:
```bash
./ralph --version
```

## TUI Controls

| Key | Action |
|-----|--------|
| `q` | Quit (saves state) |
| `p` | Pause after current iteration |
| `r` | Resume / Cancel pending pause |
| `Ctrl+C` | Force quit |

## Configuration

Ralph can be configured via a `ralph.yaml` file in the current directory:

```yaml
# File paths
paths:
  prompt: PROMPT.MD           # Prompt template for each iteration
  prd: prd.json               # Task list file
  state: ralph-state.json     # State file for crash recovery
  logs: .ralph/logs/          # Directory for output logs
  events: .ralph/events.jsonl # Claude hook events

# Claude command template ({{prompt}} is replaced with actual prompt)
command: "claude --dangerously-skip-permissions --verbose -p {{prompt}} --output-format stream-json"

# Build/test commands (for future use)
commands:
  test: make test
  lint: make lint
  build: make build
```

All paths and commands have sensible defaults if no config file is present.

## Workflow

### Step 1: Create a Plan

In a **new Claude Code session**, create a detailed plan for your feature:

```bash
claude
```

Ask Claude to create a plan document:
```
Create a detailed implementation plan for [your feature] and save it to docs/plans/YYYY-MM-DD-feature-name.md
```

### Step 2: Generate Tasks

Use the `generate` command to create tasks from your plan:

```bash
./ralph generate docs/plans/2026-01-21-my-feature.md
```

This runs Claude to convert your plan into properly sized, dependency-aware tasks in `prd.json`.

### Step 3: Run Ralph

Once your `prd.json` is populated with tasks:

```bash
./ralph run 20
```

This will:
- Display a TUI with progress bar and usage stats
- Show current task being executed
- Stream Claude output in real-time
- Track tool usage via hooks
- Monitor 5-hour rolling usage limits
- Save state for crash recovery
- Log full output to `.ralph/logs/`

## Usage Monitoring

Ralph tracks Claude usage to help manage rate limits:

- **5-hour rolling window**: Tracks tokens, cost, and messages
- **Weekly rolling window**: Aggregate usage over 7 days
- **Session cost**: Cost for the current Ralph run
- **P90-based limits**: Learns from your usage history to estimate limits

When the 5-hour limit is reached:
- By default, Ralph pauses and waits for you to resume
- Use `--no-pause-on-limit` to continue working through limits

## Files

| File | Description |
|------|-------------|
| `ralph` | Go binary (built from source) |
| `ralph.yaml` | Optional configuration file |
| `PROMPT.MD` | The prompt used for each iteration |
| `prd.json` | Task list in JSON format |
| `ralph-state.json` | State file for crash recovery |
| `.ralph/logs/` | Directory containing full Claude output logs |
| `.ralph/events.jsonl` | Claude hook events (tool usage, sessions) |

## State File

Ralph maintains state in `ralph-state.json`:

```json
{
  "total_iterations": 20,
  "current_iteration": 5,
  "started_at": "2024-01-22T14:30:52Z",
  "last_updated": "2024-01-22T14:45:12Z",
  "current_task": {
    "id": "feature-area-3",
    "category": "ui-components",
    "description": "Add logo display to settings card"
  },
  "completed_tasks": ["feature-area-1", "feature-area-2"],
  "status": "running"
}
```

## Quick Start

```bash
# 1. Build Ralph
go build -o ralph

# 2. Create plan (new Claude session)
claude
> "Create a plan for X feature, save to docs/plans/2026-01-21-my-feature.md"

# 3. Generate tasks
./ralph generate docs/plans/2026-01-21-my-feature.md

# 4. Run Ralph
./ralph run 20
```

# Ralph - Automated Claude Code Task Runner

Ralph is a TUI tool that runs Claude Code iteratively to complete tasks from a PRD file, with progress tracking, crash recovery, and real-time output streaming.

## Installation

Build the binary:
```bash
go build -o ralph
```

## Usage

### Start a New Run

```bash
./ralph run <iterations>
```

**Example:**
```bash
./ralph run 20
```

### Resume an Incomplete Run

If Ralph was interrupted, you can resume:
```bash
./ralph resume
```

### Check Status

View current state without starting the TUI:
```bash
./ralph status
```

### Clean State

Remove the state file to start fresh:
```bash
./ralph clean
```

## TUI Controls

| Key | Action |
|-----|--------|
| `q` | Quit (saves state) |
| `p` | Pause execution |
| `r` | Resume execution |
| `Ctrl+C` | Force quit |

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

In a **new Claude Code session**, use the prompt from `PROMPT-DB.md` to generate tasks:

1. Open `PROMPT-DB.md`
2. Update the plan path to match your new plan file
3. Run Claude Code with this prompt to generate tasks in `prd.json`

```bash
claude -p "$(cat PROMPT-DB.md)"
```

### Step 3: Run Ralph

Once your `prd.json` is populated with tasks:

```bash
./ralph run 20
```

This will:
- Display a TUI with progress bar
- Show current task being executed
- Stream Claude output in real-time
- Save state for crash recovery
- Log full output to `logs/ralph-*.log`

## Files

| File | Description |
|------|-------------|
| `ralph` | Go binary (built from source) |
| `PROMPT.MD` | The prompt used for each iteration (task execution) |
| `PROMPT-DB.MD` | Template prompt for generating tasks from a plan |
| `prd.json` | Task list in JSON format (generated from plan) |
| `activity.md` | Activity log updated after each task |
| `ralph-state.json` | State file for crash recovery (auto-generated) |
| `logs/` | Directory containing full Claude output logs |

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

# 3. Generate tasks (new Claude session)
# First edit PROMPT-DB.md to point to your plan
claude -p "$(cat PROMPT-DB.md)"

# 4. Run Ralph
./ralph run 20
```

## Legacy

The original `ralph.sh` script is still available but deprecated. Use the Go binary for better UX and crash recovery.

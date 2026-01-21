# Ralph - Automated Claude Code Task Runner

Ralph is a simple automation tool that runs Claude Code iteratively to complete tasks from a PRD file.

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

The plan should include:
- Feature overview
- Technical approach
- Implementation steps
- File changes needed

### Step 2: Generate Tasks

In a **new Claude Code session**, use the prompt from `PROMPT-DB.md` to generate tasks:

1. Open `PROMPT-DB.md`
2. Update the plan path to match your new plan file:
   ```
   Load the plan from `docs/plans/YYYY-MM-DD-your-feature.md` ...
   ```
3. Run Claude Code with this prompt to generate tasks in `prd.json`

```bash
claude -p "$(cat PROMPT-DB.md)"
```

### Step 3: Run Ralph

Once your `prd.json` is populated with tasks, run Ralph:

```bash
./ralph.sh <iterations>
```

**Example:**
```bash
./ralph.sh 10
```

This will:
- Run Claude Code for each iteration
- Process one task per iteration from `prd.json`
- Log progress to `status-loop.txt`
- Wait 10 seconds between iterations

## Files

| File | Description |
|------|-------------|
| `ralph.sh` | Main loop script that runs Claude Code iteratively |
| `PROMPT.MD` | The prompt used for each iteration (task execution) |
| `PROMPT-DB.MD` | Template prompt for generating tasks from a plan |
| `prd.json` | Task list in JSON format (generated from plan) |
| `activity.md` | Activity log updated after each task |
| `status-loop.txt` | Loop status log |

## Quick Start

```bash
# 1. Create plan (new session)
claude
> "Create a plan for X feature, save to docs/plans/2026-01-21-my-feature.md"

# 2. Generate tasks (new session)
# First edit PROMPT-DB.md to point to your plan
claude -p "$(cat PROMPT-DB.md)"

# 3. Run Ralph
./ralph.sh 20
```

## Task Generation Prompt

Load the plan from `docs/plans/2025-01-21-organization-management-ui.md` and generate tasks in the
prd.json format.

### Task Requirements

- **Small scope**: Each task should be completable in 1-3 tool calls
- **Single responsibility**: One feature/change per task
- **Dependencies**: Use `depend_on` to link sequential tasks
- **Categories**: Group related tasks (e.g., `org-backend`, `org-page`, `org-tests`)

### Task JSON Format

```json
{
  "category": "feature-area",
  "id": "feature-area-N",
  "depend_on": "previous-task-id",  // optional
  "description": "Short description of what to do",
  "plan-file": "docs/plans/YYYY-MM-DD-plan-name.md",
  "steps": [
    "Step 1: specific action",
    "Step 2: specific action"
  ],
  "passes": false
}

Sizing Guidelines

- Too big: "Create full organization settings page"
- Right size: "Add logo display to OrganizationSettings Details card"
- Steps: 2-4 per task max
```

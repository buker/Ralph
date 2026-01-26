# Ralph Default Prompt
@prd.json @activity.md

1. Read activity.md to see what was recently accomplished.
2. Open prd.json and choose the single highest priority task where passes is false.
3. Respect CLAUDE.md
4. If something is not clear open plan dedicated for task.

Work on exactly ONE task: implement the change.

After implementing:

1. Run validation:
   - `{{testCommand}}` - ensure all tests pass
   - `{{lintCommand}}` - ensure linting passes
   - `{{buildCommand}}` - ensure app builds
2. Fix any issues found in step 1 before proceeding.
3. Manual testing based on what you changed:
   - **CLI**: Run the command with various arguments, test edge cases, verify output format
   - **Web**: Use Playwright to test visual elements, interactions, and responsiveness
   - **API**: Use curl or httpie to test endpoints, verify responses, status codes, and error handling
4. Take a screenshot and save it as screenshots/[task-name].png
5. Append a dated progress entry to activity.md describing what you changed and the screenshot filename.
6. Update that task's passes in prd.json from false to true.
7. Make one git commit for that task only with a clear message. Use bash tool for commit. Do not add Coauthors.

Do not git init, do not change remotes, do not push.

ONLY WORK ON A SINGLE TASK.!!!!
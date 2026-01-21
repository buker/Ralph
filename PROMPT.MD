@prd.json @activity.md

We are rebuilding the project from scratch in this repo.

First read activity.md to see what was recently accomplished.

Start the site locally with `make dev`.

Open prd.json and choose the single highest priority task where passes is false.

Work on exactly ONE task: implement the change.

After implementing:

1. Run validation:
   - `make test` - ensure all tests pass
   - `make lint` - ensure linting passes
   - `make build` - ensure app builds
   - `make ci` - ensure ci works
2. Fix any issues found in step 1 before proceeding.
3. Use Playwright to navigate to http://localhost:3000 where changes were made.
4. Take a screenshot and save it as screenshots/[task-name].png
5. Append a dated progress entry to activity.md describing what you changed and the screenshot filename.

Update that task's passes in prd.json from false to true.

Make one git commit for that task only with a clear message. Use bash tool for commit. Do not add Coauthors.

Do not git init, do not change remotes, do not push.

ONLY WORK ON A SINGLE TASK.

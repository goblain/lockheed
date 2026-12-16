# Agent guidelines

## Branching and pull requests

- Never commit directly to `master`. Start every new work item on a fresh branch
  created from an up-to-date `master`:
  - `fix/<short-description>` for bug fixes, e.g. `fix/event-emit-deadlock`
  - `feature/<short-description>` for new functionality, e.g. `feature/custom-event-handler`
- Keep each branch tightly scoped to a single work item. Unrelated fixes,
  refactors or dependency bumps you notice along the way get their own branch
  and PR instead of riding along.
- When the work is complete (builds, `go vet ./...` and `go test ./...` pass),
  push the branch and open a pull request against `master` describing what
  changed and why.

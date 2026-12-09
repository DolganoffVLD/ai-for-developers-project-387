# AGENTS.md

"Календарь звонков" — Hexlet course project, a Cal.com-like booking service.
Requirements: «Сценарий» in `README.md`. Domain terms: `GLOSSARY.md`.
Decisions: `docs/adr/`.

## Commands

Tool versions are pinned in `mise.toml`.

| Command | What it does |
|---|---|
| `mise install` | Tools, npm dependencies, Playwright browser, git hooks |
| `mise run dev` | Backend on `$PORT` (8080) and Vite on `$VITE_PORT` (5173) as background daemons; `mise run dev:stop` stops them |
| `mise run mock` | Prism mock of the API contract on :4010 |
| `mise run gen` | Regenerate `api/openapi.yaml`, Go server and TS client SDK from `api/main.tsp`, sqlc queries from `backend/internal/db` |
| `mise run test` | `go test` and vitest |
| `mise run e2e` | Build the app and run Playwright against it |
| `mise run lint` | All linters, formatters and type checks (`hk check --all`) |
| `mise run check` | Everything above plus the generated-code check; CI runs the same command |
| `mise run fix` | Safe autofixes |

A change is done only when `mise run check` passes.

## Layout

- `api/main.tsp` — the API contract (TypeSpec). Change the API here first,
  then `mise run gen`.
- `backend/` — Go: `cmd/server` entry point, `internal/api` handlers,
  `internal/app` routing, `internal/db` SQLite schema and sqlc queries
  (`schema.sql`, `query.sql`), `internal/web` embedded SPA.
- `frontend/` — React + Vite + Mantine; `e2e/` holds Playwright tests.
- `Dockerfile` — one container serving `/api` and the SPA on `$PORT`.

Generated, never edit by hand: `api/openapi.yaml`,
`backend/internal/api/api.gen.go`, `backend/internal/db/*.gen.go`,
`frontend/src/api/gen/`, `package-lock.json`, `backend/go.sum`,
`CHANGELOG.md` and `.release-please-manifest.json` (release-please).

## Rules

- Language: replies, docs for people (README, ADRs, PRs), code comments and
  commit descriptions in Russian; agent instructions (`AGENTS.md`,
  `docs/agents/`) and code identifiers in English.
- Commits follow
  [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/):
  `<type>(<scope>): <description>`, description in Russian, imperative,
  lowercase, no trailing period — `feat(booking): добавить форму записи гостя`.
- Every commit on a ticket branch references its ticket with a `Refs: #N`
  footer (`Refs: #N, #M` for several); commitlint rejects commits without it,
  except release-please `chore(main): release …` and merge commits. Never put
  `Closes #N` in a branch commit.
- Start every task with `git fetch origin main`, then branch from and diff
  against `origin/main`, never the local `main`: it may be stale or checked
  out in another worktree.
- Each ticket (GitHub issue) gets its own branch named `Vladislav/<topic>` and
  its own PR, even when a spec names one branch for the whole feature; changes
  reach `main` only through a pull request. Push and create or merge PRs only
  when the owner asks.
- In GitHub Actions (`GITHUB_ACTIONS=true`, the `opencode` workflow) the two
  rules above do not apply: stay on the `opencode/…` branch the action checked
  out, never create or switch branches, push or open PRs. Commit there with a
  Conventional Commits message and a `Refs: #N` footer for the issue or PR you
  were called from; the action pushes the branch and opens the PR when you
  finish.
- PRs are squash-merged: the PR title becomes the commit on `main` and the
  release-please changelog line, so it follows Conventional Commits; the PR
  body becomes the commit body and contains `Closes #N`, which closes the
  ticket and is the squash commit's ticket reference.
- The PR body follows `.github/pull_request_template.md`: checks, risk with
  the reason for the chosen depth of verification, and rollback. Review
  criteria, including the risk table, are in `REVIEW.md`.
- Do not edit, rename or delete `.github/workflows/hexlet-check.yml`; do not
  rename the repository; never commit secrets or `.env` files.
- Never disable a lint rule to get a change through. An exception is narrow
  (one path, one rule), has a reason in a comment and needs the owner's
  approval.
- Make the smallest change that solves the task. If a requirement is unclear
  or conflicts with README, ask. If behavior changes, update README.
- The owner is one predefined profile with no registration or login (see
  `docs/adr/0005-single-predefined-owner.md`); guests book without an
  account. Out of scope: external calendars, notifications.
- Configuration comes from environment variables. Defaults live in the
  `[env]` section of `mise.toml`; local overrides go in `.env` (git-ignored,
  loaded by mise; shell variables lose to `[env]`, so `PORT=… mise run dev`
  has no effect). Every new variable is added to `.env.example`.

## Agent skills

- Issue tracker: GitHub Issues via `gh` — `docs/agents/issue-tracker.md`.
- Triage labels: `needs-triage`, `needs-info`, `ready-for-agent`,
  `ready-for-human`, `wontfix` — `docs/agents/triage-labels.md`.
- Domain docs: single-context, `GLOSSARY.md` and `docs/adr/` —
  `docs/agents/domain.md`.
- Browser: Playwright MCP for user flows, Chrome DevTools MCP for network and
  console diagnostics — `docs/agents/browser-mcp.md`.

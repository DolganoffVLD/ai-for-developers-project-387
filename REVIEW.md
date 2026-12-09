# Review criteria

Criteria for reviewing a pull request in "Календарь звонков". The
autoreview workflow (`.github/workflows/opencode-review.yml`) passes this file
to an independent reviewer; people reviewing a PR use the same list.

## Spec

- Find the spec and tickets the PR closes (`Closes #N` in the body, `Refs: #N`
  in commits) and read them with `gh issue view`.
- Check every acceptance criterion and scenario of the spec: the main one,
  the negative ones and the neighboring ones. Report each one that is
  missing, partial or implemented differently, quoting the spec.
- Report behavior the spec did not ask for (scope creep) and anything listed
  as out of scope (external calendars, notifications, registration and login).
- If behavior changed, `README.md` («Сценарий», «Использование») describes it.

## Calendar rules

- Booking intervals `[start, end)` never overlap, even across event types and
  concurrent requests. Back-to-back bookings are allowed. Overlap is checked and
  the row inserted by one SQL statement
  (`docs/adr/0006-booking-non-overlap.md`); a check and an insert in separate
  statements is a bug.
- An occupied slot returns `409` with «Это время уже занято. Выберите другой
  слот»; a slot outside the window, grid or working hours, or in the past,
  returns `422` with «Это время недоступно для записи». In both cases the guest
  sees refreshed slots and keeps the entered values.
- The booking window is today plus 13 days in `Europe/Moscow`; working hours
  Mon–Fri 09:00–18:00; a 30-minute start grid from 09:00; a meeting ends by
  18:00; the start is strictly after now.
- Time is stored and sent in UTC (RFC 3339) and shown in Moscow time with the
  zone label.
- One predefined owner, no registration or login
  (`docs/adr/0005-single-predefined-owner.md`); guests book without an account.
- Guest input is validated on the server: field errors are `422` naming the
  field, never `500`; user text is rendered as plain text, never as HTML.

## Contract and code

- API changes start in `api/main.tsp`; generated files (`api/openapi.yaml`,
  `*.gen.go`, `frontend/src/api/gen/`) are regenerated, not edited by hand.
- Schema changes keep an existing database working (old rows, old files).
- The change is the smallest that solves the task; no unused abstractions.
- Comments and docs for people are in Russian, identifiers in English.
- No secrets or `.env` files; no lint rule disabled to get the change through.

## Tests

- Each acceptance criterion has a test at the seam the spec names (HTTP tests
  in `backend/internal/app`, Vitest for pages, Playwright for the user flow).
- The negative scenarios are tested, not only the main one.
- Tests check behavior through public interfaces, not implementation details.

## Risk

The PR body has «Проверки», «Риск» and «Откат»
(`.github/pull_request_template.md`). Check that the depth of verification
matches the consequences of a mistake:

| Change | What to check before merge |
| --- | --- |
| Button label, text | Matches the ticket text and shows up in the UI |
| Available slots, booking rules | Main scenario, booking overlaps and neighboring scenarios |
| GitHub Actions permissions, secrets | Access to code and secrets changes; a separate owner decision |

Report a PR whose stated risk is lower than its actual change.

## Comments

- Write in Russian. Each finding: what is wrong, why it matters, how to fix.
- Mark severity: **блокер** (breaks the spec, a calendar rule, security or
  data), **важно** (should be fixed before merge), **мелочь** (optional).
- Put findings tied to a line in comments on that line of the diff; put the
  summary and findings without a line in the general comment.
- Do not repeat what linters and CI already check.

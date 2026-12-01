# AGENTS.md

Rules for AI agents working in this repository.

## About the project

"Календарь звонков" (Call Calendar) is a Hexlet course project: a meeting
booking service inspired by Cal.com. Requirements live in the «Сценарий» section
of `README.md`.

Roles:

- **owner** — creates event types, sets availability, sees bookings;
- **guest** — opens a public link and books a free slot.

Out of scope: registration, external calendar integrations, notifications.

## Language

- Replies to the user, docs for people (`README.md`, ADRs, PR descriptions),
  code comments and commit descriptions — in Russian.
- Instructions for agents (`AGENTS.md`, `docs/agents/`) — in English.
- Names in code (variables, functions, files) — in English.

## Git

- Each task gets a new branch from `main` named `Vladislav/<topic>`.
- Keep commits small. Messages follow
  [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/):
  `<type>(<scope>): <description>`.
  - `type` — `feat`, `fix`, `docs`, `refactor`, `test`, `build`, `ci`, `chore`,
    `perf`, `style`.
  - `scope` — optional, in English: `booking`, `event-types`, `availability`.
  - `description` — in Russian, imperative mood, lowercase first letter, no
    trailing period: `feat(booking): добавить форму записи гостя`.
  - Breaking change: `!` before the colon (`feat(api)!: ...`) or a
    `BREAKING CHANGE:` footer.
- Changes reach `main` only through a pull request.
- Push, create or merge PRs only when the repository owner asks.

## Do not touch

- `.github/workflows/hexlet-check.yml` — do not delete, rename or edit it.
- The repository name — do not change it.
- Never commit secrets: tokens, passwords, `.env` files.

## How to work

- Read `README.md` and this file before making changes.
- Make the smallest change that solves the task; no extra abstractions
  or dependencies.
- If a requirement is unclear or conflicts with the scenario in README — ask
  instead of guessing.
- After changes, verify the result: `mise run check` must pass before a change
  is done; also run tests or the app itself when they exist.
- If behavior changes, update README.

## Checks

- Tools and their versions are pinned in `mise.toml`. Setup: `mise install`
  (installs tools, npm dependencies and git hooks).
- `mise run check` runs every check; CI (`.github/workflows/check.yml`) runs the
  same command. `mise run fix` applies safe autofixes.
- Git hooks (`hk.pkl`): `pre-commit` — linters on staged files and secret scan,
  `commit-msg` — commitlint, `pre-push` — linters on the whole project.
- Never disable a lint rule to get a change through. An exception is narrow (one
  path, one rule), carries a reason in a comment and needs the owner's approval.
- `package-lock.json` is generated: change it only through `npm`, never by hand.

## Stack

Not chosen yet. Once it is, add the language, framework and the commands for
run, test and lint here.

## Agent skills

### Issue tracker

Issues are tracked in GitHub Issues of this repo (via the `gh` CLI). See
`docs/agents/issue-tracker.md`.

### Triage labels

Default vocabulary: `needs-triage`, `needs-info`, `ready-for-agent`,
`ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `GLOSSARY.md` and `docs/adr/` at the repo root. See
`docs/agents/domain.md`.

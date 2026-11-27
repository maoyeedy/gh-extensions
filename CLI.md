# Open decision: TUI only, or keep the CLI

Status: **deferred on purpose.** Nothing here is a plan. It records a question worth
reopening, the facts that bound it, and where to look when the answer changes.

## The question

`gh-gists` and `gh-star-lists` each ship two products: a full-screen two-pane TUI and a
line-oriented CLI (`--json`, `--tsv`, `--template`, `--output`, ten subcommands in
star-lists). The TUI is what actually gets used. The CLI is not pleasant for a human and
not the tool an agent would reach for -- an agent writes `gh api` and gets the full API
surface instead of a hand-rolled projection of it.

So: should both repos drop the CLI and ship only the TUI?

## What that would mean

- Remove the line formats and the subcommand surface, keep `tui` as the only entry point
  (or no entry point at all: bare `gh gists` / `gh star-lists` opens the browser).
- Remove `--yes` / `--dry-run` and the non-TTY prompt fallbacks, which exist only to make
  the CLI scriptable.
- `TUI-CONVENTIONS.md:9` currently promises "every line format stays reachable as an
  explicit flag or subcommand". Pruning would rewrite that sentence, and `README.md`,
  `help.go` and `docs/agents/api-cli.md` in both repos with it.
- Bare invocation stops being a scripting contract. That is the expensive part: it has
  held since the first commit of `gh-star-lists` (`75de088`, 2026-05-14), before the TUI
  existed, and its README used `gh star-lists --json | jq` and
  `list_id="$(gh star-lists --tsv | awk ...)"` as the motivating examples.

## What the history says

- `gh-star-lists` already tried "bare command launches the TUI" once: `fc4b73c`
  (2026-05-21, `refactor: make bare command launch tui`) gated on `canPrompt()` plus
  "no output flags". It was reverted one day later by `b7ead61` (2026-05-22,
  `fix: remove list to tui`), which deleted the gate and renamed the test to
  `TestRunBareTTYDoesNotCallRunTUI`. Neither commit message records a reason.
- `gh-gists` made the opposite choice (`ModeAuto`: TTY stdout opens the TUI), but it has
  no subcommands to conflict with -- its CLI is only `--list` / `--json` / `--tsv`.
- No document in either repo or in this workspace argues for one shape over the other.
  `TUI-CONVENTIONS.md` records the asymmetry as a fact, not as a principle.

## When to revisit

Any one of these makes the answer cheap:

- A release where the CLI flags went a month unused.
- `gh extension`/`gh api` tooling that makes an agent reaching for `gh api` the norm.
- A TUI feature (bulk export, copy-as-json) that subsumes the remaining CLI value.

## Open questions for that discussion

1. Delete the CLI outright, or keep it behind a hidden `--plain`/`--json` escape hatch?
2. Does `gh star-lists` bare invocation keep printing lists (today's behaviour), or open
   the TUI? The revert suggests printing, but the reason was never written down.
3. Do the two repos have to agree here? gists' CLI is a formatting choice; star-lists'
   is ten subcommands. They may legitimately diverge.
4. If the CLI goes, does the repo still belong in this workspace? The shared contract
   assumes both have line formats reachable.

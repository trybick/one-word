# Retry

After a failing score, Try again clears the attempt so the user can record again.

## Sub-features

- `try-again-button` when any syllable is wrong.
- Reset: `result` gone, overlays gone, Record idle.

## How to get to it (user POV)

On a failing result, tap Try again.

## Driving it with Playwright

Preconditions: `result` is visible and `passed` is not.

Click `try-again-button` and assert reset. This branch is required (at least once in `MIN_ATTEMPTS`). Full assertions: `SKILL.md` Drive, fail arm of the loop.

## Gotchas

- If twenty scored attempts all pass, fail the run.
- After a pass there is no Try again; Record starts a new attempt instead.

# Retry

After a failing score, Try again clears the attempt so the user can record again.

## Sub-features

- `try-again-button` when any syllable is wrong.
- Reset: `result` gone, overlays gone, Record idle.

## How to get to it (user POV)

On a failing result, tap Try again.

## Driving it with Playwright

Preconditions: a mixed stub attempt is on screen (`passed` absent).

Click `try-again-button` and assert reset. Required after both `[wrong, correct]` and `[correct, wrong]`. Full assertions: `SKILL.md` Drive, `retry`.

## Gotchas

- After a pass there is no Try again; Record starts a new attempt instead.

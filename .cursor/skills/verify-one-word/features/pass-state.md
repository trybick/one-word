# Pass

A passing score (every syllable correct) shows a Passed badge instead of Try again.

## Sub-features

- `passed` when every verdict row says `correct`.
- No `try-again-button`.
- Record stays enabled and starts a new attempt.

## How to get to it (user POV)

Keep recording until the stub scorer passes.

## Driving it with Playwright

Preconditions: `result` is visible.

`passed` count is 1 iff every row is `correct`. Record remains `aria-label="Record"`. This branch is required. Full assertions: `SKILL.md` Drive, pass arm of the loop.

## Gotchas

- Pass is not terminal. Do not instruct the user to refresh in order to record again.
- If twenty scored attempts all fail, fail the run.

# Pass

A passing score (every syllable correct) shows a Passed badge instead of Try again.

## Sub-features

- `passed` when every verdict row says `correct`.
- No `try-again-button`.
- Record stays enabled and starts a new attempt.

## How to get to it (user POV)

Record until every syllable is correct.

## Driving it with Playwright

Preconditions: Drive the `pass` stub script through Record → Stop.

`passed` count is 1 iff every row is `correct`. This is required and is not inferred from random retries. Full assertions: `SKILL.md` Drive, pass arm.

## Gotchas

- Pass is not terminal. Do not instruct the user to refresh in order to record again.
- Checking only the first or only the last syllable is a fail: both `[wrong, correct]` and `[correct, wrong]` must show Try again, not Passed.

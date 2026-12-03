# Pass

A passing score shows a Passed badge instead of Try again.

## Sub-features

- `passed` when every syllable is correct and the stub score is at least 0.8.
- No `try-again-button`.
- Record stays enabled and starts a new attempt.

## How to get to it (user POV)

Keep recording until the stub scorer passes.

## Driving it with Playwright

Preconditions: `result` is visible.

- **Badge.** `await expect(page.getByTestId('passed')).toBeVisible()`.
- **No retry control.** `await expect(page.getByTestId('try-again-button')).toHaveCount(0)`.
- **Record still live.** `await expect(page.getByTestId('record-button')).toHaveAttribute('aria-label', 'Record')`. Clicking it records again and clears `result`.
- **Proof.** Screenshot with `passed` visible.

## Gotchas

- Pass is not terminal. Do not instruct the user to refresh in order to record again.
- This branch is required. If twenty scored attempts all fail, fail the run.

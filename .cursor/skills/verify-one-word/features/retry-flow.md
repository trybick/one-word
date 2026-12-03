# Retry

After a failing score, Try again clears the attempt so the user can record again.

## Sub-features

- `try-again-button` when the attempt did not pass.
- Reset: `result` gone, overlay gone, Record idle.

## How to get to it (user POV)

On a failing result, tap Try again.

## Driving it with Playwright

Preconditions: `result` is visible and `passed` is not.

- **Button.** `await expect(page.getByTestId('try-again-button')).toBeVisible()`.
- **Reset.** Click it. `await expect(page.getByTestId('result')).toHaveCount(0)`. `await expect(page.locator('svg path')).toHaveCount(syllableCount)`. `await expect(page.getByTestId('record-button')).toHaveAttribute('aria-label', 'Record')`.
- **Proof.** Screenshot after reset, then record again as part of the required loop.

## Gotchas

- This branch is required. If twenty scored attempts all pass, fail the run.
- After a pass there is no Try again; Record starts a new attempt instead.

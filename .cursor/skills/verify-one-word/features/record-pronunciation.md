# Record pronunciation

The user records an attempt with the mic, then the app scores it.

## Sub-features

- Idle Record control (`aria-label` `Record`).
- Recording (`aria-label` `Stop recording`).
- Stop, which leads to scoring and `result`.

## How to get to it (user POV)

From Today, tap Record. Tap again (Stop) to finish.

## Driving it with Playwright

Preconditions: fake-device Chromium flags (see `SKILL.md`). `word-pinyin` visible.

- **Start.** `await page.getByTestId('record-button').click()`. `await expect(page.getByTestId('record-button')).toHaveAttribute('aria-label', 'Stop recording')`.
- **Stop.** After ~800ms, click `record-button` again.
- **Landed.** `await expect(page.getByTestId('result')).toBeVisible({ timeout: 15_000 })`. `await expect(page.getByTestId('error-message')).toHaveCount(0)`.
- **Proof.** Screenshot while `aria-label` is `Stop recording`.

## Gotchas

- Without the fake mic flags, Record does not enter the recording state. Fail the run; do not skip scoring.
- Permission is requested on Record, not on load. The fake-ui flag auto-accepts the prompt.
- Do not click by mic glyph or coordinates.

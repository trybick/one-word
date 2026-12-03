# History

The History control opens a placeholder screen.

## Sub-features

- `history-button` in the Today top bar.
- Placeholder copy `Nothing here yet.`
- `back-button` returns to Today.

## How to get to it (user POV)

From Today, tap the History control (clock) in the top bar.

## Driving it with Playwright

Preconditions: Today is showing (`record-button` visible).

- **Open.** `await page.getByTestId('history-button').click()`.
- **Placeholder.** `await expect(page.getByTestId('back-button')).toBeVisible()`. `await expect(page.getByTestId('record-button')).toBeHidden()`. `await expect(page.getByText('Nothing here yet.')).toBeVisible()`.
- **Back.** `await page.getByTestId('back-button').click()`. `await expect(page.getByTestId('record-button')).toBeVisible()`. `await expect(page.getByTestId('back-button')).toHaveCount(0)`.
- **Proof.** Screenshot of History before going back.

## Gotchas

- Do not use `page.goBack()`. The URL does not change; browser history leaves the app.
- `getByText('History')` also matches the History button's accessible name. Use testIDs.
- Today stays mounted and hidden (`display: none`), so `record-button` still exists in the DOM — assert `toBeHidden()`, not `toHaveCount(0)`.

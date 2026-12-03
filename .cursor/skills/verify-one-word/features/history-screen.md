# History

The History control opens a placeholder screen.

## Sub-features

- `history-button` in the Today top bar.
- Heading `History` and copy `Nothing here yet.`
- `back-button` returns to Today.

## How to get to it (user POV)

From Today, tap the History control (clock) in the top bar.

## Driving it with Playwright

Preconditions: Today is showing (`record-button` visible).

Click `history-button`. The screen is History only if `getByRole('heading', { name: 'History' })` is visible — `back-button` and `Nothing here yet.` are shared with Settings. Full locators: `SKILL.md` Drive, History block.

## Gotchas

- Do not use `page.goBack()`. The URL does not change; browser history leaves the app.
- Today stays mounted and hidden (`display: none`), so `record-button` still exists in the DOM — assert `toBeHidden()`, not `toHaveCount(0)`.

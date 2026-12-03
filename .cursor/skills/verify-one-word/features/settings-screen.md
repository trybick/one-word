# Settings

The Settings control opens a placeholder screen.

## Sub-features

- `settings-button` in the Today top bar.
- Heading `Settings` and copy `Nothing here yet.`
- `back-button` returns to Today.

## How to get to it (user POV)

From Today, tap the Settings control (gear) in the top bar.

## Driving it with Playwright

Preconditions: Today is showing (`record-button` visible).

Click `settings-button`. The screen is Settings only if `getByRole('heading', { name: 'Settings' })` is visible. Full locators: `SKILL.md` Drive, Settings block.

## Gotchas

- Do not use `page.goBack()`. The URL does not change; browser history leaves the app.
- Today stays mounted and hidden (`display: none`), so `record-button` still exists in the DOM — assert `toBeHidden()`, not `toHaveCount(0)`.

# View scoring results

After a recording stops, each syllable gets a verdict and the user's contour is overlaid on the target.

## Sub-features

- `result` with one `syllable …` row per syllable (`correct` or `You said tone N.` / `You said the neutral tone.`).
- User contour overlay (second `svg path` per syllable).
- `play-button`.
- Either `try-again-button` or `passed`.

## How to get to it (user POV)

Stop a recording. Results appear on Today without another tap.

## Driving it with Playwright

Preconditions: a recording has been stopped in this session.

- **Card.** `await expect(page.getByTestId('result')).toBeVisible()`.
- **Rows.** `await expect(page.getByText(/^syllable /)).toHaveCount(syllableCount)` where `syllableCount` came from `word-pinyin`.
- **Overlay.** `await expect(page.locator('svg path')).toHaveCount(syllableCount * 2)`.
- **Playback.** `await expect(page.getByTestId('play-button')).toBeVisible()`.
- **Proof.** Screenshot of verdicts plus overlay. Then take the retry or pass branch; both are required across the loop in `SKILL.md`.

## Gotchas

- `getByText(/syllable|correct|tone/)` matches several nodes and throws in strict mode. Use `^syllable /` with `toHaveCount`.
- The stub scorer ignores audio. Overlay shape is random, not a check of the fake device's samples.

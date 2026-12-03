# View today's word

The Today screen shows the day's pinyin, hanzi, translation, and a Chao contour per syllable.

## Sub-features

- `word-pinyin` is the hero pinyin string.
- Hanzi plus the 每日一字 seal.
- English translation.
- One contour SVG path per syllable, labeled with the spoken syllable.

## How to get to it (user POV)

This is the first screen. History and Settings return here via the back control.

## Driving it with Playwright

Preconditions: app loaded at `http://localhost:19006`, Doctor green.

- **Wait for the word.** `await expect(page.getByTestId('word-pinyin')).toBeVisible({ timeout: 60_000 })`.
- **Read it.** `const pinyin = (await page.getByTestId('word-pinyin').innerText()).trim()`. `expect(pinyin.length).toBeGreaterThan(0)`. `syllableCount = pinyin.split(/\s+/).length`.
- **Contours.** `await expect(page.locator('svg path')).toHaveCount(syllableCount)`.
- **Record is idle.** `await expect(page.getByTestId('record-button')).toHaveAttribute('aria-label', 'Record')`.
- **Proof.** Screenshot `01-today.png` with pinyin, hanzi, and contours visible.

## Gotchas

- The word is `getWordOfDay()` from the local calendar date, not a fixed fixture. Always read `word-pinyin`.
- `spoken as …` only renders when spoken pinyin differs from dictionary pinyin. Do not require it.
- `native-audio-button` is disabled. Do not click it.

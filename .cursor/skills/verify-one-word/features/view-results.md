# View scoring results

After a recording stops, each syllable gets a verdict. Wrong syllables get a red contour overlay.

## Sub-features

- `result` with one `syllable …` row per syllable (`correct` or `You said tone N.` / `You said the neutral tone.`).
- Overlay path only on wrong syllables (`contours.locator('path')` count is `syllableCount + wrongRows`).
- `play-button`.
- Either `try-again-button` or `passed`, matching whether every row is `correct`.

## How to get to it (user POV)

Stop a recording. Results appear on Today without another tap.

## Driving it with Playwright

Preconditions: a recording has been stopped in this session.

Assert rows, overlay `d` on each wrong row, and that `passed` matches all-correct. Do not stop at counts. Full assertions: `SKILL.md` Drive, inside the attempt loop.

## Gotchas

- `svg path` on the whole page also matches icon SVGs. Scope to `svg:has(line)`.
- `getByText(/syllable|correct|tone/)` matches several nodes and throws in strict mode.
- The stub scorer ignores audio. Overlay shape is random, not a check of the fake device's samples.

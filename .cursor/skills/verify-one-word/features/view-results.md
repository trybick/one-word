# View scoring results

After a recording stops, each syllable gets a verdict. Wrong syllables get a red overlay for the stub's actual tone.

## Sub-features

- `result` with one `syllable …` row per syllable.
- One contour `path` when the row is correct, two when it is wrong.
- Overlay `d` matches `TONE_CONTOUR[actual]`, not merely a different string from the target.
- `play-button`.
- `try-again-button` or `passed`, matching whether every row is `correct`.

## How to get to it (user POV)

Stop a recording. Results appear on Today without another tap.

## Driving it with Playwright

Preconditions: a recording has been stopped with a known stub script (`mixed` or `pass`).

Assert labels and per-row path counts against that script. Full assertions: `SKILL.md` Drive, `assertRows`.

## Gotchas

- `svg path` on the whole page also matches icon SVGs. Scope to `svg:has(line)`.
- `expect(d[1]).not.toBe(d[0])` is not enough: a missing overlay makes `d[1]` undefined, which still passes.
- The stub ignores audio. Known verdicts come from intercepting `Math.random`, not from the fake device's samples.

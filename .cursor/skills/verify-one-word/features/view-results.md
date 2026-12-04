# View scoring results

After a recording stops, each syllable gets a verdict. Wrong syllables get a red overlay for the stub's actual tone.

## Sub-features

- `result` with one `syllable …` row per syllable.
- Target `path` `d` matches the pinned word's contours; overlay only on wrong rows.
- Overlay stroke is visible red (`#A0442C`, opacity > 0) and `d` is `TONE_CONTOUR[actual]`.
- `play-button`.
- `try-again-button` or `passed`, matching whether every row is `correct`.

## How to get to it (user POV)

Stop a recording. Results appear on Today without another tap.

## Driving it with Playwright

Preconditions: a recording has been stopped with a known stub script (`mixed` or `pass`).

Assert labels and per-row path counts against that script. Full assertions: `SKILL.md` Drive, `assertRows`.

## Gotchas

- `svg path` on the whole page also matches icon SVGs. Scope to `svg:has(line)`.
- A missing overlay or opacity 0 still yields a `d` string check if you only compare path data. Assert stroke and opacity too.
- Scripted `Math.random` is scoped to `score`. Do not feed a page-wide sequence.

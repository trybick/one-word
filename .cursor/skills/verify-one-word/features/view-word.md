# View today's word

The Today screen shows the day's pinyin, hanzi, translation, and a Chao contour per syllable.

## Sub-features

- `word-pinyin` is the hero pinyin string (syllables joined with no space).
- Hanzi plus the 每日一词 seal.
- English translation.
- One contour SVG (`svg:has(line)`) per syllable, labeled with the spoken syllable.

## How to get to it (user POV)

This is the first screen. History and Settings return here via the back control.

## Driving it with Playwright

Preconditions: app loaded, Doctor green.

Open Today and wait for `word-pinyin`. Count syllables as `svg:has(line)`, not by splitting pinyin. Record is idle. Full locators and assertions: `SKILL.md` Drive, through `01-today.png`.

## Gotchas

- The word is `getWordOfDay()` from the local calendar date. Always read `word-pinyin`; do not hardcode it.
- `spoken as …` only renders when spoken pinyin differs from dictionary pinyin. Do not require it.
- `native-audio-button` is disabled. Do not click it.

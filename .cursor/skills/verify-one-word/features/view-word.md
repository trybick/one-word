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

Preconditions: app loaded, Doctor green, clock pinned to 2026-12-04 noon.

Expect `word-pinyin` `xièxie`, hanzi 谢谢, translation `thank you`, spoken labels `xiè` and `xie`, target contour `d` `51` then `1`. Full locators: `SKILL.md` Drive, through `01-today.png`.

## Gotchas

- `getWordOfDay` uses the local calendar date. Without `page.clock.setFixedTime`, the word changes day to day.
- `spoken as …` only renders when spoken pinyin differs from dictionary pinyin. 谢谢 does not show it.
- `native-audio-button` is disabled. Do not click it.

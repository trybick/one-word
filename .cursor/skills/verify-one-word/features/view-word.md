# View today's word

Display today's word with pinyin, hanzi, translation, and tone contours for each syllable.

## Sub-features

- Pinyin display (large, spaced syllables)
- Hanzi character with red seal badge
- English translation
- "spoken as" label with full pinyin
- Tone contour SVG for each syllable (shows expected tone shape)
- Syllable labels below each contour

## How to get to it (user POV)

This is the initial screen when the app loads. The "Today" header confirms which screen you're on.

## Driving it with Playwright

```typescript
await page.goto('http://localhost:19006');
await expect(page.locator('text=/Today/i')).toBeVisible({ timeout: 10000 });

// Verify word components are visible
const pinyin = page.locator('text=/[a-z]+/i').first(); // e.g., "dà jiā"
const hanzi = page.locator('text=/[\u4e00-\u9fff]+/').first();
const translation = page.locator('text=/spoken as/i');

await expect(pinyin).toBeVisible();
await expect(hanzi).toBeVisible();
await expect(translation).toBeVisible();

// Verify tone contours are rendered (SVG elements)
const contours = page.locator('svg').filter({ has: page.locator('path[stroke]') });
await expect(contours.first()).toBeVisible();
```

**Observable end state**: Word information and tone contours are rendered. Pinyin, hanzi, translation visible. At least one tone contour SVG present (one per syllable).

## Gotchas

- The word is deterministic (based on day offset from epoch), so the same word appears every verification run on the same day
- Tone contours use `react-native-svg` which renders differently on web (SVG) vs native (custom drawing)
- The "Play native audio" button is disabled in this MVP (shows but does nothing)

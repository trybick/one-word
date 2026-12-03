# View scoring results

Display per-syllable feedback with tone contour overlays after recording.

## Sub-features

- Per-syllable verdict rows (checkmark or X icon)
- "correct" or "You said tone N." labels
- User's tone overlay on contour graphs (orange path, 60% opacity)
- Overall score calculated (percentage correct)
- Action buttons appear: "Play back" and "Try again" (if not passed) or "Passed!" badge (if passed)

## How to get to it (user POV)

After recording and stopping, the app automatically scores the pronunciation and displays the results. No separate action needed — results appear immediately after the recording stops.

## Driving it with Playwright

```typescript
// (After recording flow — see record-pronunciation.md)
await recordButton.click(); // stop recording

// Wait for results to appear
await expect(page.locator('text=/syllable|correct/i')).toBeVisible({ timeout: 5000 });

// Verify verdict icons (checkmark-circle or close-circle)
const verdicts = page.locator('svg[data-name="Ionicons"]').filter({ 
  hasText: /checkmark|close/i 
});
await expect(verdicts.first()).toBeVisible();

// Verify "correct" or "You said tone" labels
const verdictLabel = page.locator('text=/correct|You said tone/i');
await expect(verdictLabel.first()).toBeVisible();

// Verify tone contours now show user overlay (multiple paths in each SVG)
const contourWithOverlay = page.locator('svg').filter({ 
  has: page.locator('path[stroke]') 
}).first();
const paths = contourWithOverlay.locator('path[stroke]');
await expect(paths).toHaveCount(2); // expected path + user overlay

// Verify "Play back" button appears
await expect(page.locator('text=/Play back/i')).toBeVisible();
```

**Observable end state**: Verdict rows show checkmarks or X's for each syllable. Tone contours display the user's overlay. "Play back" button is present. Either "Try again" (if score < 0.7) or "Passed!" badge (if score >= 0.7) is visible.

## Gotchas

- StubScorer generates random verdicts (~70% chance each syllable is correct), so results vary between runs
- The tone overlay is rendered as a second Path element in each SVG with `stroke="#D4A373"` and `opacity={0.6}`
- If all syllables are correct, the "Try again" button doesn't appear (only "Passed!" badge shows)
- The "Play back" button plays the recorded blob; in Playwright tests, clicking it works but no actual audio plays

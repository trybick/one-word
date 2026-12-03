# Retry pronunciation

Reset and retry after failing to pass the pronunciation check.

## Sub-features

- "Try again" button appears when score < 0.7 (not all syllables correct)
- Clicking resets state to initial (clears recording, results, overlays)
- Record button returns to "Record" label (no longer "Recording...")
- Tone contours revert to showing only expected tones (user overlay removed)

## How to get to it (user POV)

After recording and seeing the results, if the score is below passing (< 70%), a "Try again" button appears next to "Play back". Tap it to reset and record again.

## Driving it with Playwright

```typescript
// (After recording and scoring — see record-pronunciation.md and view-results.md)

// Look for "Try again" button (only visible if not passed)
const tryAgainButton = page.locator('text=/Try again/i');

if (await tryAgainButton.isVisible()) {
  await tryAgainButton.click();
  
  // Verify state resets to initial
  await expect(page.locator('text=/Record/i')).toBeVisible();
  
  // Verdicts should be gone
  await expect(page.locator('text=/correct|You said tone/i')).not.toBeVisible();
  
  // Tone contours should show only expected paths (no user overlay)
  const contour = page.locator('svg').filter({ has: page.locator('path[stroke]') }).first();
  const paths = contour.locator('path[stroke]');
  await expect(paths).toHaveCount(1); // only expected path
  
  // Can now record again
  await recordButton.click();
  await expect(page.locator('text=/Recording.../i')).toBeVisible();
}
```

**Observable end state**: After clicking "Try again", the UI returns to initial state. Record button shows "Record". No verdicts or overlays visible. User can record again.

## Gotchas

- The "Try again" button only appears if `scoreResult.passed === false` (score < 0.7)
- If the user passes on the first attempt, this flow never appears — a "Passed!" badge shows instead
- StubScorer's randomness means you may need multiple attempts to trigger this (or force it by ensuring at least 30% syllables fail)
- Clicking "Try again" clears `recordedUri` and `scoreResult` state, fully resetting the flow

# Pass state

Reach and display the passed state when score >= 0.7 (70% or more syllables correct).

## Sub-features

- "Passed!" badge with checkmark icon
- Green color scheme (#4A7C59)
- Badge appears instead of "Try again" button
- User can still play back the recording
- No retry option (passed state is terminal for this session)

## How to get to it (user POV)

After recording, if the pronunciation score is 70% or higher (at least 70% of syllables correct), a "Passed!" badge appears with a green checkmark. This indicates successful pronunciation.

## Driving it with Playwright

```typescript
// (After recording and scoring — see record-pronunciation.md and view-results.md)

// Look for "Passed!" badge (only visible if score >= 0.7)
const passedBadge = page.locator('text=/Passed!/i');

if (await passedBadge.isVisible()) {
  // Verify badge is present with checkmark icon
  await expect(passedBadge).toBeVisible();
  
  const checkmark = page.locator('svg[data-name="Ionicons"]').filter({ 
    hasText: /checkmark/i 
  });
  await expect(checkmark).toHaveCount(2, { greaterThan: true }); // syllable verdicts + badge
  
  // Verify "Try again" is NOT visible
  await expect(page.locator('text=/Try again/i')).not.toBeVisible();
  
  // "Play back" should still be available
  await expect(page.locator('text=/Play back/i')).toBeVisible();
}
```

**Observable end state**: "Passed!" badge visible with green checkmark. "Try again" button not present. "Play back" button available. Verdicts show mostly checkmarks (at least 70%).

## Gotchas

- StubScorer generates random results (~70% chance per syllable), so pass state may not appear on the first attempt
- For a 2-syllable word, passing requires at least 2/2 correct (100%) since 1/2 = 50% < 70%
- For a 3-syllable word, passing requires at least 3/3 correct (100%) since 2/3 = 66.6% < 70%
- The pass threshold is `score >= 0.7` in `StubScorer.ts`
- Once passed, the user cannot retry that attempt — they'd need to refresh the page to start over
- In a real implementation with history, passing would save the attempt and allow moving to the next word

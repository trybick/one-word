# History screen

Navigate to the history placeholder screen.

## Sub-features

- History icon button in top-left of header (clock/time icon)
- Navigation to dedicated History screen
- Header shows "History" title with back button
- Content shows "Coming soon" placeholder text

## How to get to it (user POV)

From the main screen (today's word), tap the clock icon in the top-left corner of the header. The app navigates to a History screen showing "Coming soon".

## Driving it with Playwright

```typescript
await page.goto('http://localhost:19006');
await expect(page.locator('text=/Today/i')).toBeVisible({ timeout: 10000 });

// Find and click the history button (clock/time icon)
const historyButton = page.locator('button, div[role="button"]').filter({
  has: page.locator('svg[data-name="Ionicons"]').filter({ hasText: /time/i }).or(
    page.locator('[class*="time"]')
  )
}).first();

await historyButton.click();

// Verify History screen loads
await expect(page.locator('text=/History/i')).toBeVisible();
await expect(page.locator('text=/Coming soon/i')).toBeVisible();

// Verify back button exists
const backButton = page.locator('svg[data-name="Ionicons"]').filter({ 
  hasText: /arrow-back/i 
}).first();
await expect(backButton).toBeVisible();

// Navigate back
await page.goBack();
await expect(page.locator('text=/Today/i')).toBeVisible();
```

**Observable end state**: History screen displays with "History" header title, back button, and "Coming soon" placeholder. Navigation stack allows returning to main screen.

## Gotchas

- This is a placeholder screen in the MVP — no actual history functionality exists yet
- The icon is `time-outline` from Ionicons, rendered as an SVG
- Navigation uses React Navigation, so browser back button works (or programmatic `page.goBack()`)
- The screen maintains the same beige/brown color scheme as the main screen

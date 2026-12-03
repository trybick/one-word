# Settings screen

Navigate to the settings placeholder screen.

## Sub-features

- Settings icon button in top-right of header (gear/cog icon)
- Navigation to dedicated Settings screen
- Header shows "Settings" title with back button
- Content shows "Coming soon" placeholder text

## How to get to it (user POV)

From the main screen (today's word), tap the gear icon in the top-right corner of the header. The app navigates to a Settings screen showing "Coming soon".

## Driving it with Playwright

```typescript
await page.goto('http://localhost:19006');
await expect(page.locator('text=/Today/i')).toBeVisible({ timeout: 10000 });

// Find and click the settings button (gear icon)
const settingsButton = page.locator('button, div[role="button"]').filter({
  has: page.locator('svg[data-name="Ionicons"]').filter({ hasText: /settings/i }).or(
    page.locator('[class*="settings"]')
  )
}).first();

await settingsButton.click();

// Verify Settings screen loads
await expect(page.locator('text=/Settings/i')).toBeVisible();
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

**Observable end state**: Settings screen displays with "Settings" header title, back button, and "Coming soon" placeholder. Navigation stack allows returning to main screen.

## Gotchas

- This is a placeholder screen in the MVP — no actual settings functionality exists yet
- The icon is `settings-outline` from Ionicons, rendered as an SVG
- Navigation uses React Navigation, so browser back button works (or programmatic `page.goBack()`)
- The screen maintains the same beige/brown color scheme as the main screen

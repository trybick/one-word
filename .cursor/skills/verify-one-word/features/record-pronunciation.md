# Record pronunciation

Record the user's pronunciation attempt via microphone.

## Sub-features

- Mic permission request (granted automatically in test)
- Record button (double-ring circle with mic icon)
- Recording state ("Recording..." label, button changes to red border)
- Stop recording (click again or long press)
- Audio captured as blob URI (no real audio required in test)

## How to get to it (user POV)

From the main screen (today's word), tap the large circular record button in the center-bottom area. The button shows a mic icon and "Record" label. Tapping starts recording; tapping again stops it.

## Driving it with Playwright

```typescript
// Grant microphone permission before navigation
await context.grantPermissions(['microphone']);

await page.goto('http://localhost:19006');
await expect(page.locator('text=/Today/i')).toBeVisible({ timeout: 10000 });

// Find the record button (has mic icon)
const recordButton = page.locator('button, div[role="button"]').filter({ 
  has: page.locator('svg[data-name="Ionicons"], svg').filter({ hasText: /mic/i }).or(
    page.locator('[class*="mic"]')
  )
}).first();

await expect(recordButton).toBeVisible();

// Start recording
await recordButton.click();
await expect(page.locator('text=/Recording.../i')).toBeVisible();

// Wait 1 second (simulating user speaking)
await page.waitForTimeout(1000);

// Stop recording
await recordButton.click();

// Recording stops and scoring begins
await expect(page.locator('text=/Recording.../i')).not.toBeVisible();
```

**Observable end state**: Recording state visible while active ("Recording..." label, red button border). After stopping, state transitions to scored and results appear.

## Gotchas

- On web, `expo-av` recording creates a blob URL. No actual audio capture happens in Playwright tests
- Microphone permission must be granted via `context.grantPermissions(['microphone'])` before navigation, or the app shows an alert and recording fails
- The button UI is a TouchableOpacity rendered as a div, not a native button element
- Recording immediately triggers scoring when stopped (no separate "submit" step)

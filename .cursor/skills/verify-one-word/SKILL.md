---
name: verify-one-word
description: "Verify the one-word Mandarin pronunciation practice app: launch the Expo web build, exercise pronunciation recording/scoring/retry flow, navigate to History and Settings screens. Use when proving UI changes or the full user journey work."
---

# Verify one-word

Drive the one-word Mandarin pronunciation practice Expo app end-to-end via Playwright on the web build. Verifies the full pronunciation practice flow: viewing today's word, recording audio (stubbed), scoring, per-syllable feedback with tone contours, retry flow, pass state, and navigation to History/Settings screens.

## Launch

Start the Expo web development server and wait for it to become ready:

```bash
cd /agent/repos/one-word
npx expo start --web --port 19006
```

Ready when the terminal shows "Metro waiting on exp://..." or "Logs for your project will appear below". The web build serves on `http://localhost:19006`. Expo may auto-open a browser tab; ignore it. The server runs until killed.

Teardown: Kill the process you started (save its PID after launch). Do not kill by name.

## Doctor

Check that the web server is responding and serving the app:

```bash
curl -f -s http://localhost:19006 | grep -q "one-word"
```

Exit code 0 means ready. Run this after launch and before driving if anything looks off.

## Drive

Use Playwright to drive the web build at `http://localhost:19006`. Install Playwright browsers first if not present: `npx playwright install chromium`.

**Reference implementation**: `.cursor/skills/verify-one-word/verify-one-word.spec.ts`

Harness skeleton:

```typescript
import { test, expect, Page } from '@playwright/test';

test('pronunciation practice flow', async ({ page, context }) => {
  // Grant microphone permission automatically
  await context.grantPermissions(['microphone']);
  
  await page.goto('http://localhost:19006');
  
  // Wait for app to load - today's word should appear
  await expect(page.locator('text=/Today/i')).toBeVisible({ timeout: 10000 });
  
  // Verify word display: pinyin, hanzi, translation visible
  // Verify tone contour SVGs are rendered
  
  // Click the record button (mic icon)
  const recordButton = page.locator('button, div[role="button"]').filter({ 
    has: page.locator('svg[data-name="Ionicons"], svg').filter({ hasText: /mic/i }).or(
      page.locator('[class*="mic"]')
    )
  }).first();
  
  // Start recording (changes to "Recording..." state)
  await recordButton.click();
  
  // Wait 1 second (simulating recording)
  await page.waitForTimeout(1000);
  
  // Stop recording (click again)
  await recordButton.click();
  
  // Wait for scoring to complete - verdicts should appear
  await expect(page.locator('text=/syllable|correct|tone/i')).toBeVisible({ timeout: 5000 });
  
  // Verify per-syllable results are shown (checkmarks or X's)
  // Verify tone contours now show the user's attempt overlay
  
  // If not passed, verify "Try again" button appears and click it
  const tryAgainButton = page.locator('text=/Try again/i');
  if (await tryAgainButton.isVisible()) {
    await tryAgainButton.click();
    // State resets to initial
    await expect(page.locator('text=/Record/i')).toBeVisible();
  }
  
  // If passed state reached, verify "Passed!" badge
  const passedBadge = page.locator('text=/Passed!/i');
  // Note: StubScorer is random, so pass state may not appear on first try
  
  // Navigate to History screen
  const historyButton = page.locator('button, div[role="button"]').filter({
    has: page.locator('svg[data-name="Ionicons"]').filter({ hasText: /time/i }).or(
      page.locator('[class*="time"]')
    )
  }).first();
  await historyButton.click();
  await expect(page.locator('text=/History/i')).toBeVisible();
  await expect(page.locator('text=/Coming soon/i')).toBeVisible();
  
  // Navigate back
  await page.goBack();
  
  // Navigate to Settings screen
  const settingsButton = page.locator('button, div[role="button"]').filter({
    has: page.locator('svg[data-name="Ionicons"]').filter({ hasText: /settings/i }).or(
      page.locator('[class*="settings"]')
    )
  }).first();
  await settingsButton.click();
  await expect(page.locator('text=/Settings/i')).toBeVisible();
  await expect(page.locator('text=/Coming soon/i')).toBeVisible();
});
```

**Selector strategy**: Icons are `@expo/vector-icons` Ionicons rendered as SVGs. Find clickable elements by filtering for buttons/touchables containing specific icon names (mic, time-outline, settings-outline). Text content works for labels and state ("Recording...", "Try again", "Passed!").

**Web recording limitation**: The app uses `expo-av` for recording, which does not fully support web audio recording in Playwright. The microphone permission can be granted with `context.grantPermissions(['microphone'])`, but actual recording state changes do not occur on web. This is a known limitation of expo-av on web, not a bug in the app. Verification should focus on UI structure (button visibility, layout) rather than functional recording. On native platforms (iOS/Android), recording works as expected.

**Tone contours**: Rendered as `react-native-svg` Path elements. When scored, the user's tone overlay appears (orange path, 60% opacity). Verify by checking that multiple Path elements exist in the SVG after scoring. (Note: scoring only occurs if recording completes, which doesn't work on web — see limitation above.)

## Evidence

Capture screenshots at each major state:

1. **Initial state**: Word displayed with tone contours, record button ready
2. **Recording state**: "Recording..." label visible
3. **Scored state**: Per-syllable verdicts shown (checkmarks/X's), tone overlays visible
4. **Retry flow**: "Try again" button clicked, state reset to initial
5. **Passed state**: "Passed!" badge visible (if reached)
6. **History screen**: "Coming soon" placeholder
7. **Settings screen**: "Coming soon" placeholder

Save screenshots to `/opt/cursor/artifacts/verify-one-word-<timestamp>/` with descriptive names. Each verification run creates a fresh timestamped directory.

**Proof standards**: Exercise the real user path via Playwright driving the DOM. Capture both the action (button clicked, state changed) and the resulting UI. Verify navigation actually switches screens. Due to expo-av web limitations, the recording flow cannot be fully exercised in web builds — verify UI structure and presence of recording button instead. For full end-to-end recording verification, use native platform testing (iOS Simulator or Android Emulator). The StubScorer is the production boundary — it always runs on native; the random scoring is intentional for this MVP, not a mock.

## Cleanup

1. Kill the Expo dev server process (by PID saved at launch)
2. Remove any temp files (Playwright state, Metro cache if corrupted)
3. Leave evidence artifacts in `/opt/cursor/artifacts/verify-one-word-<timestamp>/`

Cleanup order: Kill server, then clean temp state. Never delete evidence.

## Helpers

None. All operations use standard CLI tools (npx, curl, playwright) and are shown inline above.

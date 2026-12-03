---
name: verify-one-word
description: "Verify the one-word Mandarin pronunciation practice app: launch the Expo web build, record with a fake mic, score, retry, pass, and open History and Settings. Use when proving UI changes or the full user journey work."
---

# Verify one-word

Drive the Expo web app with Playwright the way a user does: today's word, record, stub score, per-syllable result with contour overlay, retry, pass, then History and Settings from the top bar.

This file is the only harness. There is no spec in the repo.

## Launch

One instance. If `http://localhost:19006` already answers, stop — do not drive a server you did not start.

```bash
cd <repo>
npm ci
log=/tmp/one-word-expo.log
CI=1 EXPO_NO_TELEMETRY=1 setsid npx expo start --web --port 19006 > "$log" 2>&1 & pgid=$!
```

Ready when `$log` shows `Waiting on http://localhost:19006` **and** Doctor exits 0. First paint still compiles the bundle; Drive waits on `word-pinyin`.

`CI=1` disables Metro reloads. After any source edit, tear down and relaunch or you will verify the old bundle.

Teardown: `kill -- -"$pgid"`. That PID is a process-group leader (`setsid`); killing only `npx` leaves Expo serving.

## Doctor

```bash
curl -fsS http://localhost:19006 | grep -q '<title>One Word</title>'
```

Exit 0 means the web server is serving this app. Run this after launch, and again if anything looks off.

## Drive

Chromium must be launched with a fake mic. Without these flags, Record stays on `aria-label="Record"` and `error-message` appears (no device, or permission denied). Read that message; it is a missing launch flag, not an expo-audio limitation.

```text
--use-fake-ui-for-media-stream
--use-fake-device-for-media-stream
```

Copy the script below into a throwaway directory, install `@playwright/test` there, and run it. Do not add a spec to the repo.

```bash
run=$(mktemp -d)
# paste the script into "$run/verify-one-word.spec.ts"
cd "$run"
npm init -y >/dev/null
npm install @playwright/test@1.57.0 >/dev/null
npx playwright install chromium
VERIFY_ARTIFACTS=/opt/cursor/artifacts/verify-one-word-$(date +%s) \
  npx playwright test verify-one-word.spec.ts --output /tmp/verify-one-word-playwright
```

If `/opt/cursor/artifacts` is not writable, set `VERIFY_ARTIFACTS` to a directory you can write.

```ts
import { expect, test } from '@playwright/test';
import * as fs from 'node:fs';
import * as path from 'node:path';

const APP = 'http://localhost:19006';
const ARTIFACTS =
  process.env.VERIFY_ARTIFACTS ?? `/opt/cursor/artifacts/verify-one-word-${Date.now()}`;
const MAX_ATTEMPTS = 20;
const MIN_ATTEMPTS = 6;

const toneOf = (syl: string) => {
  const mark = syl.normalize('NFD').match(/[\u0304\u0301\u030c\u0300]/);
  return mark ? '\u0304\u0301\u030c\u0300'.indexOf(mark[0]) + 1 : 5;
};

test.use({
  launchOptions: {
    args: ['--use-fake-ui-for-media-stream', '--use-fake-device-for-media-stream'],
  },
  permissions: ['microphone'],
  viewport: { width: 390, height: 844 },
});

test('word, record, score, retry, pass, history, settings', async ({ page }) => {
  test.setTimeout(120_000);
  fs.mkdirSync(ARTIFACTS, { recursive: true });
  const shot = (name: string) => page.screenshot({ path: path.join(ARTIFACTS, name), fullPage: true });

  const pageErrors: string[] = [];
  page.on('pageerror', (e) => pageErrors.push(e.message));

  await page.goto(APP, { waitUntil: 'domcontentloaded', timeout: 60_000 });

  const pinyinEl = page.getByTestId('word-pinyin');
  await expect(pinyinEl).toBeVisible({ timeout: 60_000 });
  const pinyin = (await pinyinEl.innerText()).trim();
  expect(pinyin.length).toBeGreaterThan(0);

  const record = page.getByTestId('record-button');
  const result = page.getByTestId('result');
  const tryAgain = page.getByTestId('try-again-button');
  const passed = page.getByTestId('passed');
  const play = page.getByTestId('play-button');
  const contours = page.locator('svg:has(line)');
  const paths = contours.locator('path');
  const syllableCount = await contours.count();
  expect(syllableCount).toBeGreaterThan(0);

  await expect(record).toBeVisible();
  await expect(paths).toHaveCount(syllableCount);
  await shot('01-today.png');

  let sawFail = false;
  let sawPass = false;

  for (let i = 1; i <= MAX_ATTEMPTS && (i <= MIN_ATTEMPTS || !(sawFail && sawPass)); i += 1) {
    await expect(record).toHaveAttribute('aria-label', 'Record');
    await record.click();
    await expect(record).toHaveAttribute('aria-label', 'Stop recording');
    if (i === 1) await shot('02-recording.png');
    await page.waitForTimeout(800);
    await record.click();

    await expect(result).toBeVisible({ timeout: 15_000 });
    await expect(page.getByTestId('error-message')).toHaveCount(0);
    await expect(play).toBeVisible();
    await expect(page.getByText(/^syllable /)).toHaveCount(syllableCount);
    if (i === 1) await play.click();

    const titles = (await page.getByText(/^syllable /).allInnerTexts()).map((t) =>
      t.replace(/^syllable /, ''),
    );
    const details = await result
      .getByText(/^(correct|You said (tone [1-4]|the neutral tone)\.)$/)
      .allInnerTexts();
    expect(details).toHaveLength(syllableCount);
    const said = details.map((d) =>
      d === 'correct' ? null : d.includes('neutral') ? 5 : Number(d.match(/tone (\d)/)![1]),
    );
    for (let k = 0; k < syllableCount; k += 1) {
      if (said[k] === null) continue;
      expect(said[k], `row ${k} says the target tone`).not.toBe(toneOf(titles[k]));
      const d = await contours
        .nth(k)
        .locator('path')
        .evaluateAll((ps) => ps.map((x) => (x as Element).getAttribute('d')));
      expect(d[1], `row ${k} overlay equals target`).not.toBe(d[0]);
    }
    await expect(paths).toHaveCount(syllableCount + said.filter((x) => x !== null).length);
    await expect(passed).toHaveCount(said.every((x) => x === null) ? 1 : 0);

    if (await passed.isVisible()) {
      await expect(tryAgain).toHaveCount(0);
      sawPass = true;
      await shot(`03-passed-attempt${i}.png`);
    } else {
      await expect(tryAgain).toBeVisible();
      await expect(passed).toHaveCount(0);
      sawFail = true;
      await shot(`04-failed-attempt${i}.png`);
      await tryAgain.click();
      await expect(result).toHaveCount(0);
      await expect(paths).toHaveCount(syllableCount);
      await shot(`05-after-retry-attempt${i}.png`);
    }
  }

  if (!sawFail || !sawPass) {
    throw new Error(
      `need both a fail+retry and a pass within ${MAX_ATTEMPTS} attempts (fail=${sawFail} pass=${sawPass})`,
    );
  }

  await page.getByTestId('history-button').click();
  await expect(page.getByRole('heading', { name: 'History' })).toBeVisible();
  await expect(page.getByTestId('back-button')).toBeVisible();
  await expect(record).toBeHidden();
  await expect(page.getByText('Nothing here yet.')).toBeVisible();
  await shot('06-history.png');
  await page.getByTestId('back-button').click();
  await expect(record).toBeVisible();
  await expect(page.getByTestId('back-button')).toHaveCount(0);

  await page.getByTestId('settings-button').click();
  await expect(page.getByRole('heading', { name: 'Settings' })).toBeVisible();
  await expect(page.getByTestId('back-button')).toBeVisible();
  await expect(record).toBeHidden();
  await expect(page.getByText('Nothing here yet.')).toBeVisible();
  await shot('07-settings.png');
  await page.getByTestId('back-button').click();
  await expect(record).toBeVisible();

  expect(pageErrors).toEqual([]);
});
```

**Handles** (react-native-web maps `testID` to `data-testid`):

| Control | testID |
|---|---|
| Today's pinyin | `word-pinyin` |
| Record / stop | `record-button` (`aria-label` `Record` or `Stop recording`) |
| Score card | `result` |
| Play back | `play-button` |
| Retry | `try-again-button` |
| Pass badge | `passed` |
| History | `history-button` |
| Settings | `settings-button` |
| In-app back | `back-button` |
| Mic / record error | `error-message` |

Tone contours are `svg:has(line)` (grid lines). Do not count `svg path` on the whole page — icon SVGs also have paths. Syllable count is the contour count, not a split of `word-pinyin` (pinyin is joined with no spaces). Overlay paths exist only on wrong syllables.

History and Settings titles are `getByRole('heading', { name })`. Do not tell the screens apart by `back-button` or `Nothing here yet.` — both share those.

Do not click icons by glyph, SVG, or coordinates. Do not use `page.goBack()` — History and Settings are in-memory screens; the URL never changes.

Record, score, retry, and pass are required. Run at least `MIN_ATTEMPTS` scored attempts, and until a fail (click Try again, assert reset) and a pass have both been seen. Fail if `MAX_ATTEMPTS` is hit first. Stub scoring is random (~0.7 chance each syllable is correct). After a pass, Record stays live and starts a new attempt (no Try again).

For each wrong row: the "You said …" tone must not match the target tone read from that syllable's diacritic, the overlay `d` must differ from the target contour, and `passed` is shown exactly when every row says `correct`.

## Evidence

Write under `/opt/cursor/artifacts/verify-one-word-<unix>/` (or `$VERIFY_ARTIFACTS`). Keep that directory; Cleanup does not delete it.

Required shots: today, recording, a failed score with overlay + Try again, after retry (overlay gone), a pass, History, Settings. Capture the click and the resulting state, not only the last screen.

Proof is this user path on the web build. The stub scorer is the real scorer in this app; it ignores the audio. The fake device supplies a synthetic blob so recording can start.

## Cleanup

1. `kill -- -"$pgid"` for the `setsid` group saved at launch.
2. Remove the throwaway Playwright directory, `/tmp/verify-one-word-playwright`, and any copied spec.
3. Leave `$VERIFY_ARTIFACTS` in place.

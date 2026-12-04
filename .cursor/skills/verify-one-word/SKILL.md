---
name: verify-one-word
description: "Verify the one-word Mandarin pronunciation practice app: launch the Expo web build, record with a fake mic, score, retry, pass, and open History and Settings. Use when proving UI changes or the full user journey work."
---

# Verify one-word

Drive the Expo web app with Playwright the way a user does: today's word, record, stub score, per-syllable result with contour overlay, retry, pass, then History and Settings from the top bar.

This file is the only harness. There is no spec in the repo.

## Launch

One instance. If `http://localhost:19006` already answers, stop — do not drive a server you did not start.

`set +m` is required. With job control on, `$!` is a wrapper and `kill -- -$pgid` misses Expo.

```bash
cd <repo>
npm ci
log=/tmp/one-word-expo.log
set +m
CI=1 EXPO_NO_TELEMETRY=1 setsid npx expo start --web --port 19006 > "$log" 2>&1 & pgid=$!
```

Ready when `$log` shows `Waiting on http://localhost:19006` **and** Doctor exits 0. First paint still compiles the bundle; Drive waits on `word-pinyin`.

`CI=1` disables Metro reloads. After any source edit, tear down and relaunch or you will verify the old bundle.

Teardown: `kill -- -"$pgid"`. Confirm the port is closed (`Doctor` fails). Killing only `npx` leaves Expo serving.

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

The stub scorer is `Math.random() < 0.7 ? expected : others[floor(random * others.length)]`. The script installs a `Math.random` stand-in and arms it **after** Record starts and **before** Stop, so the record/stop path is real but the verdicts are known. Do not change the app.

Pinned local noon on 2026-12-04 is 谢谢 (`xièxie`): tones 4 then 5. A mixed script makes syllable 0 correct and syllable 1 actual tone 1 (`others[0]` for a 5th-tone syllable).

```ts
import { expect, test, type Page } from '@playwright/test';
import * as fs from 'node:fs';
import * as path from 'node:path';

const APP = 'http://localhost:19006';
const ARTIFACTS =
  process.env.VERIFY_ARTIFACTS ?? `/opt/cursor/artifacts/verify-one-word-${Date.now()}`;

const PINNED = new Date('2026-12-04T12:00:00');
const WORD = {
  pinyin: 'xièxie',
  hanzi: '谢谢',
  translation: 'thank you',
  spoken: ['xiè', 'xie'] as const,
  tones: [4, 5] as const,
};
const TONE_CONTOUR: Record<number, string> = { 1: '55', 2: '35', 3: '214', 4: '51', 5: '3' };
const MIXED_WRONG = 1;

const toneName = (t: number) => (t === 5 ? 'the neutral tone' : `tone ${t}`);

const pathFor = (contour: string, width = 110, height = 70) => {
  const marginY = 12;
  const marginX = 24;
  const y = (level: number) => marginY + (5 - level) * ((height - 2 * marginY) / 4);
  const levels = [...contour].map(Number);
  if (levels.length === 1) {
    return `M ${width * 0.35} ${y(levels[0])} L ${width * 0.65} ${y(levels[0])}`;
  }
  const step = (width - 2 * marginX) / (levels.length - 1);
  const points = levels.map((level, i) => [marginX + i * step, y(level)]);
  return points.reduce((d, [px, py], i) => {
    if (i === 0) return `M ${px} ${py}`;
    const [prevX, prevY] = points[i - 1];
    const mid = (prevX + px) / 2;
    return `${d} C ${mid} ${prevY} ${mid} ${py} ${px} ${py}`;
  }, '');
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

  await page.addInitScript(() => {
    const orig = Math.random.bind(Math);
    let kind: string | null = null;
    let n = 0;
    Math.random = () => {
      if (kind === 'pass') return 0;
      if (kind === 'mixed') {
        const seq = [0, 0.9, 0];
        return n < seq.length ? seq[n++] : orig();
      }
      return orig();
    };
    (window as unknown as { __scoreKind: (k: string | null) => void }).__scoreKind = (k) => {
      kind = k;
      n = 0;
    };
  });

  await page.clock.setFixedTime(PINNED);
  await page.goto(APP, { waitUntil: 'domcontentloaded', timeout: 60_000 });

  const pinyinEl = page.getByTestId('word-pinyin');
  await expect(pinyinEl).toBeVisible({ timeout: 60_000 });
  await expect(pinyinEl).toHaveText(WORD.pinyin);
  await expect(page.getByText(WORD.hanzi, { exact: true })).toBeVisible();
  await expect(page.getByText(WORD.translation, { exact: true })).toBeVisible();

  const record = page.getByTestId('record-button');
  const result = page.getByTestId('result');
  const tryAgain = page.getByTestId('try-again-button');
  const passed = page.getByTestId('passed');
  const play = page.getByTestId('play-button');
  const contours = page.locator('svg:has(line)');
  const syllableCount = WORD.spoken.length;
  await expect(contours).toHaveCount(syllableCount);
  for (let k = 0; k < syllableCount; k += 1) {
    await expect(page.getByText(WORD.spoken[k], { exact: true }).first()).toBeVisible();
  }
  await expect(record).toBeVisible();
  await shot('01-today.png');

  const arm = (kind: 'pass' | 'mixed') =>
    page.evaluate((k) => {
      (window as unknown as { __scoreKind: (x: string) => void }).__scoreKind(k);
    }, kind);

  const recordStop = async (kind: 'pass' | 'mixed') => {
    await expect(record).toHaveAttribute('aria-label', 'Record');
    await record.click();
    await expect(record).toHaveAttribute('aria-label', 'Stop recording');
    await arm(kind);
    await page.waitForTimeout(800);
    await record.click();
    await expect(result).toBeVisible({ timeout: 15_000 });
    await expect(page.getByTestId('error-message')).toHaveCount(0);
  };

  const rowPaths = (k: number) => contours.nth(k).locator('path');

  const assertRows = async (actuals: number[]) => {
    await expect(page.getByText(/^syllable /)).toHaveCount(syllableCount);
    const titles = (await page.getByText(/^syllable /).allInnerTexts()).map((t) =>
      t.replace(/^syllable /, ''),
    );
    expect(titles).toEqual([...WORD.spoken]);
    const details = await result
      .getByText(/^(correct|You said (tone [1-4]|the neutral tone)\.)$/)
      .allInnerTexts();
    expect(details).toEqual(
      actuals.map((a, i) => (a === WORD.tones[i] ? 'correct' : `You said ${toneName(a)}.`)),
    );
    for (let k = 0; k < syllableCount; k += 1) {
      const wrong = actuals[k] !== WORD.tones[k];
      await expect(rowPaths(k)).toHaveCount(wrong ? 2 : 1);
      if (wrong) {
        const d = await rowPaths(k).evaluateAll((ps) =>
          ps.map((x) => (x as Element).getAttribute('d')),
        );
        expect(d[1], `row ${k} overlay`).toBe(pathFor(TONE_CONTOUR[actuals[k]]));
      }
    }
    const allCorrect = actuals.every((a, i) => a === WORD.tones[i]);
    await expect(passed).toHaveCount(allCorrect ? 1 : 0);
    await expect(tryAgain).toHaveCount(allCorrect ? 0 : 1);
  };

  await recordStop('mixed');
  await shot('02-recording.png');
  await expect(play).toBeVisible();
  await play.click();
  await assertRows([WORD.tones[0], MIXED_WRONG]);
  await shot('04-failed-attempt.png');
  await tryAgain.click();
  await expect(result).toHaveCount(0);
  await expect(contours.nth(0).locator('path')).toHaveCount(1);
  await expect(contours.nth(1).locator('path')).toHaveCount(1);
  await shot('05-after-retry.png');

  await recordStop('pass');
  await assertRows([...WORD.tones]);
  await shot('03-passed.png');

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

Tone contours are `svg:has(line)`. Overlay paths exist only on wrong syllables: one `path` when correct, two when wrong. Check the overlay `d` against `TONE_CONTOUR[actual]` (the stub's known actual), not merely "different from the target".

History and Settings titles are `getByRole('heading', { name })`.

Do not click icons by glyph, SVG, or coordinates. Do not use `page.goBack()`.

Both a mixed fail (first syllable correct, second wrong) and an all-correct pass are required, each through Record → Stop. After a pass, Record stays live. `passed` is shown only when every row is `correct`.

## Evidence

Write under `/opt/cursor/artifacts/verify-one-word-<unix>/` (or `$VERIFY_ARTIFACTS`). Keep that directory; Cleanup does not delete it.

Required shots: today (谢谢), recording/scored mixed fail with overlay + Try again, after retry, pass, History, Settings.

Proof is this user path on the web build. The stub scorer is the real scorer; the fake device supplies a blob so recording can start. Verdicts are forced only by intercepting `Math.random` in the page.

## Cleanup

1. `kill -- -"$pgid"` for the `setsid` group saved at launch. Check the port is gone.
2. Remove the throwaway Playwright directory, `/tmp/verify-one-word-playwright`, and any copied spec.
3. Leave `$VERIFY_ARTIFACTS` in place.

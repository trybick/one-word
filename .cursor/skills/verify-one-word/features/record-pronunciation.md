# Record pronunciation

The user records an attempt with the mic, then the app scores it.

## Sub-features

- Idle Record control (`aria-label` `Record`).
- Recording (`aria-label` `Stop recording`).
- Stop, which leads to scoring and `result`.

## How to get to it (user POV)

From Today, tap Record. Tap again (Stop) to finish.

## Driving it with Playwright

Preconditions: fake-device Chromium flags (see `SKILL.md`).

Click `record-button`, assert `Stop recording`, arm the stub `Math.random` script, click Stop, assert `result` with no `error-message`. Full locators: `SKILL.md` Drive, `recordStop`.

## Gotchas

- Without the fake mic flags, Record stays on `Record` and `error-message` appears. Read it; do not skip scoring.
- Arm the stub after Record starts and before Stop so getUserMedia is not fed scripted random values.

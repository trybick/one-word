# Feature map: one-word

The harness is the Drive recipe in `../SKILL.md`. These files name the user path.

## Baseline

- Expo web at `http://localhost:19006`, started by this run (`npm ci`, `set +m`, then `setsid npx expo start`), Doctor green.
- Chromium with `--use-fake-ui-for-media-stream --use-fake-device-for-media-stream`.
- After a source edit, tear down and relaunch (`CI=1` disables Metro reloads).
- Pin local noon 2026-12-04 (谢谢). Drive `[wrong, correct]`, `[correct, wrong]`, and all-correct through Record → Stop.

## Features

- [View today's word](./view-word.md)
- [Record pronunciation](./record-pronunciation.md)
- [View scoring results](./view-results.md)
- [Retry](./retry-flow.md)
- [Pass](./pass-state.md)
- [History](./history-screen.md)
- [Settings](./settings-screen.md)

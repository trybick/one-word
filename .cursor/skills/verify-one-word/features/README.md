# Feature map: one-word

Maintained source for verifying user-facing behavior. The harness — locators, loop, and assertions — is the Drive recipe in `../SKILL.md`. These files name the user path and point at that recipe.

## Baseline

- Expo web at `http://localhost:19006`, started by this run (`npm ci`, then `setsid npx expo start`), Doctor green.
- Chromium with `--use-fake-ui-for-media-stream --use-fake-device-for-media-stream`.
- After a source edit, tear down and relaunch (`CI=1` disables Metro reloads).
- Record, score, retry, and pass are required. At least 6 scored attempts. Fail if either branch is missing.

## Features

- [View today's word](./view-word.md)
- [Record pronunciation](./record-pronunciation.md)
- [View scoring results](./view-results.md)
- [Retry](./retry-flow.md)
- [Pass](./pass-state.md)
- [History](./history-screen.md)
- [Settings](./settings-screen.md)

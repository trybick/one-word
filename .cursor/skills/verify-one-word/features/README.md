# Feature map: one-word

Maintained source for verifying user-facing behavior. Read this index, then the matching feature file. The harness is the Drive recipe in `../SKILL.md`.

## Baseline

- Expo web at `http://localhost:19006`, started by this run, Doctor green.
- Chromium with `--use-fake-ui-for-media-stream --use-fake-device-for-media-stream`.
- Click only `getByTestId(...)`. Read today's word from `word-pinyin`; do not hardcode it.
- Record, score, retry, and pass are required (see [record](./record-pronunciation.md), [results](./view-results.md), [retry](./retry-flow.md), [pass](./pass-state.md)). Cap 20 attempts; fail if either branch is missing.
- Leave History and Settings through `back-button`, never `page.goBack()`.

## Features

- [View today's word](./view-word.md)
- [Record pronunciation](./record-pronunciation.md)
- [View scoring results](./view-results.md)
- [Retry](./retry-flow.md)
- [Pass](./pass-state.md)
- [History](./history-screen.md)
- [Settings](./settings-screen.md)

# Feature Map: one-word

User-facing features of the one-word Mandarin pronunciation practice app.

## Features

1. **[View today's word](./view-word.md)** — Display today's word with pinyin, hanzi, translation, and tone contours
2. **[Record pronunciation](./record-pronunciation.md)** — Record user's pronunciation attempt via microphone
3. **[View scoring results](./view-results.md)** — Display per-syllable feedback with tone contour overlays
4. **[Retry pronunciation](./retry-flow.md)** — Reset and retry after failing to pass
5. **[Pass state](./pass-state.md)** — Reach and display the passed state (score >= 0.7)
6. **[History screen](./history-screen.md)** — Navigate to history placeholder
7. **[Settings screen](./settings-screen.md)** — Navigate to settings placeholder

## Coverage

This map covers the MVP pronunciation practice flow from opening today's word through recording, scoring, retry, and pass states, plus navigation to placeholder screens. Future features (native audio playback, actual history, settings) will be added as they're implemented.

**Web testing limitation**: The expo-av library does not fully support web audio recording. Features 2-5 (recording, scoring, retry, pass) require native platform testing (iOS Simulator or Android Emulator) to verify end-to-end. Web verification focuses on UI structure and navigation (features 1, 6, 7).

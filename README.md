# one-word

One Mandarin word a day. Record it, get scored, retry.

## Run locally

```bash
git clone https://github.com/trybick/one-word && cd one-word
npm install
npm run web
```

Opens in the browser; the microphone works there.

On a phone: `npx expo start`, then scan the QR with Expo Go (same Wi-Fi; Expo Go must support SDK 58).

The backend isn't needed: the app uses a local word list and a stub scorer and doesn't call the backend yet. To run the API, follow [backend/README.md](backend/README.md).

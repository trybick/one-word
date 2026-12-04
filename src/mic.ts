import { Platform } from 'react-native';

const NONE = 'No microphone was found.';
const BUSY = 'The microphone is in use by another app.';
const DENIED = 'Microphone access is denied. Allow it in your browser or device settings to record.';
const GENERIC =
  "Couldn't start the microphone. Check that one is connected and that this app is allowed to use it.";

export function messageForMicError(e: unknown): string {
  const name = e instanceof Error ? e.name : '';
  if (name === 'NotFoundError' || name === 'DevicesNotFoundError') return NONE;
  if (name === 'NotReadableError' || name === 'TrackStartError' || name === 'AbortError') return BUSY;
  if (name === 'NotAllowedError' || name === 'PermissionDeniedError' || name === 'SecurityError') return DENIED;
  return GENERIC;
}

export async function describeMicFailure(): Promise<string> {
  if (Platform.OS !== 'web' || typeof navigator === 'undefined') return DENIED;
  try {
    const devices = await navigator.mediaDevices.enumerateDevices();
    if (!devices.some((d) => d.kind === 'audioinput')) return NONE;
  } catch {
    return NONE;
  }
  try {
    const status = await navigator.permissions.query({ name: 'microphone' as PermissionName });
    if (status.state === 'denied') return DENIED;
  } catch {
    return GENERIC;
  }
  return GENERIC;
}

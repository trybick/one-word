export type Phase = 'idle' | 'starting' | 'recording' | 'scoring' | 'done';

export const canLeaveToday = (phase: Phase) => phase !== 'starting' && phase !== 'recording';

export const allowsWordRefresh = (phase: Phase) => phase === 'idle' || phase === 'done';

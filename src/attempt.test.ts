import { allowsWordRefresh, canLeaveToday, type Phase } from './attempt.ts';

const phases: Phase[] = ['idle', 'starting', 'recording', 'scoring', 'done'];

for (const phase of phases) {
  const leave = canLeaveToday(phase);
  const refresh = allowsWordRefresh(phase);
  if (phase === 'starting' || phase === 'recording') {
    if (leave) throw new Error(`P1: can leave Today during ${phase}`);
    if (refresh) throw new Error(`P2: word refresh allowed during ${phase}`);
  } else if (!leave) {
    throw new Error(`canLeaveToday blocked ${phase}`);
  }
}

if (!allowsWordRefresh('idle') || !allowsWordRefresh('done')) {
  throw new Error('word refresh should run while idle or done');
}
if (allowsWordRefresh('scoring')) {
  throw new Error('P2: word must stay frozen through scoring');
}

import { WORDS, Word } from './words';

const DAY_MS = 86_400_000;

export function getWordOfDay(now = new Date()): Word {
  const day = Math.floor(Date.UTC(now.getFullYear(), now.getMonth(), now.getDate()) / DAY_MS);
  return WORDS[day % WORDS.length];
}

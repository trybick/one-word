import { useEffect, useState } from 'react';

import { WORDS, Word } from './words';

const DAY_MS = 86_400_000;

export function getWordOfDay(now = new Date()): Word {
  const day = Math.floor(Date.UTC(now.getFullYear(), now.getMonth(), now.getDate()) / DAY_MS);
  return WORDS[day % WORDS.length];
}

export function useWordOfDay(): Word {
  const [word, setWord] = useState(getWordOfDay);

  useEffect(() => {
    const now = new Date();
    const midnight = new Date(now.getFullYear(), now.getMonth(), now.getDate() + 1);
    const timer = setTimeout(() => setWord(getWordOfDay()), midnight.getTime() - now.getTime());
    return () => clearTimeout(timer);
  }, [word]);

  return word;
}

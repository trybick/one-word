import { Word } from '../types';
import words from '../../words.json';

export function getWordOfDay(): Word {
  const today = new Date();
  const dayOfYear = Math.floor(
    (today.getTime() - new Date(today.getFullYear(), 0, 0).getTime()) / 86400000
  );
  const index = dayOfYear % words.length;
  return words[index];
}

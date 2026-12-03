import { WORDS, type ContourByTone, type Syllable, type Tone, type Word } from './words.ts';

const NEUTRAL_AFTER: Record<Exclude<Tone, 5>, ContourByTone[5]> = {
  1: '2',
  2: '3',
  3: '4',
  4: '1',
};

function assertWordData(words: Word[] = WORDS): void {
  for (const word of words) {
    word.syllables.forEach((s, i) => {
      const next = word.syllables[i + 1];
      if (s.tone === 3) {
        if (next?.tone === 3) {
          throw new Error(`${word.hanzi}: adjacent 3rd tones; the first must be stored as tone 2`);
        }
        const expected = next ? '21' : '214';
        if (s.contour !== expected) {
          throw new Error(`${word.hanzi}: ${s.pinyin} should be ${expected} here, got ${s.contour}`);
        }
      }
      if (s.tone !== 5) return;
      const prev = word.syllables[i - 1];
      if (!prev || prev.tone === 5) {
        throw new Error(`${word.hanzi}: neutral ${s.pinyin} needs a preceding full tone`);
      }
      if (s.contour !== NEUTRAL_AFTER[prev.tone]) {
        throw new Error(
          `${word.hanzi}: neutral after tone ${prev.tone} should be ${NEUTRAL_AFTER[prev.tone]}, got ${s.contour}`,
        );
      }
    });
  }
}

assertWordData();

function expectThrow(word: Word, needle: string) {
  try {
    assertWordData([word]);
  } catch (e) {
    if (e instanceof Error && e.message.includes(needle)) return;
    throw e;
  }
  throw new Error(`expected ${word.hanzi} to fail (${needle})`);
}

expectThrow(
  {
    hanzi: '老师',
    translation: 'teacher',
    syllables: [
      { pinyin: 'lǎo', spoken: 'lǎo', tone: 3, contour: '214' },
      { pinyin: 'shī', spoken: 'shī', tone: 1, contour: '55' },
    ],
  },
  'should be 21',
);

expectThrow(
  {
    hanzi: '你好',
    translation: 'hello',
    syllables: [
      { pinyin: 'nǐ', spoken: 'nǐ', tone: 3, contour: '214' },
      { pinyin: 'hǎo', spoken: 'hǎo', tone: 3, contour: '214' },
    ],
  },
  'adjacent 3rd tones',
);

expectThrow(
  {
    hanzi: '好',
    translation: 'good',
    syllables: [{ pinyin: 'hǎo', spoken: 'hǎo', tone: 3, contour: '21' }],
  },
  'should be 214',
);

function rejectMismatch(_s: Syllable) {}
// @ts-expect-error a 1st tone cannot take a 4th-tone contour
rejectMismatch({ pinyin: 'ma', spoken: 'ma', tone: 1, contour: '51' });

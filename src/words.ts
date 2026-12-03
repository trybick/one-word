export type Tone = 1 | 2 | 3 | 4 | 5;

export type ContourByTone = {
  1: '55';
  2: '35';
  3: '21' | '214';
  4: '51';
  5: '1' | '2' | '3' | '4';
};

export type Contour = ContourByTone[Tone];

export const TONE_CONTOUR = {
  1: '55',
  2: '35',
  3: '214',
  4: '51',
  5: '3',
} as const satisfies { [K in Tone]: ContourByTone[K] };

export interface Syllable {
  pinyin: string;
  spoken: string;
  tone: Tone;
  contour: Contour;
}

export interface Word {
  hanzi: string;
  translation: string;
  syllables: Syllable[];
}

const syl = <T extends Tone>(s: { pinyin: string; spoken: string; tone: T; contour: ContourByTone[T] }): Syllable => s;

export const WORDS: Word[] = [
  {
    hanzi: '你好',
    translation: 'hello',
    syllables: [
      syl({ pinyin: 'nǐ', spoken: 'ní', tone: 2, contour: '35' }),
      syl({ pinyin: 'hǎo', spoken: 'hǎo', tone: 3, contour: '214' }),
    ],
  },
  {
    hanzi: '谢谢',
    translation: 'thank you',
    syllables: [
      syl({ pinyin: 'xiè', spoken: 'xiè', tone: 4, contour: '51' }),
      syl({ pinyin: 'xie', spoken: 'xie', tone: 5, contour: '1' }),
    ],
  },
  {
    hanzi: '老师',
    translation: 'teacher',
    syllables: [
      syl({ pinyin: 'lǎo', spoken: 'lǎo', tone: 3, contour: '21' }),
      syl({ pinyin: 'shī', spoken: 'shī', tone: 1, contour: '55' }),
    ],
  },
  {
    hanzi: '学生',
    translation: 'student',
    syllables: [
      syl({ pinyin: 'xué', spoken: 'xué', tone: 2, contour: '35' }),
      syl({ pinyin: 'sheng', spoken: 'sheng', tone: 5, contour: '3' }),
    ],
  },
  {
    hanzi: '朋友',
    translation: 'friend',
    syllables: [
      syl({ pinyin: 'péng', spoken: 'péng', tone: 2, contour: '35' }),
      syl({ pinyin: 'you', spoken: 'you', tone: 5, contour: '3' }),
    ],
  },
];

const ALLOWED: { [K in Tone]: readonly ContourByTone[K][] } = {
  1: ['55'],
  2: ['35'],
  3: ['21', '214'],
  4: ['51'],
  5: ['1', '2', '3', '4'],
};

const NEUTRAL_AFTER: Record<Exclude<Tone, 5>, ContourByTone[5]> = {
  1: '2',
  2: '3',
  3: '4',
  4: '1',
};

export function assertWordData(words: Word[] = WORDS): void {
  for (const word of words) {
    word.syllables.forEach((s, i) => {
      if (!(ALLOWED[s.tone] as readonly Contour[]).includes(s.contour)) {
        throw new Error(`${word.hanzi}: ${s.pinyin} contour ${s.contour} is not valid for tone ${s.tone}`);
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

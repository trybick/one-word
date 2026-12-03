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

export type Syllable = {
  [K in Tone]: { pinyin: string; spoken: string; tone: K; contour: ContourByTone[K] };
}[Tone];

export interface Word {
  hanzi: string;
  translation: string;
  syllables: Syllable[];
}

export const WORDS: Word[] = [
  {
    hanzi: '你好',
    translation: 'hello',
    syllables: [
      { pinyin: 'nǐ', spoken: 'ní', tone: 2, contour: '35' },
      { pinyin: 'hǎo', spoken: 'hǎo', tone: 3, contour: '214' },
    ],
  },
  {
    hanzi: '谢谢',
    translation: 'thank you',
    syllables: [
      { pinyin: 'xiè', spoken: 'xiè', tone: 4, contour: '51' },
      { pinyin: 'xie', spoken: 'xie', tone: 5, contour: '1' },
    ],
  },
  {
    hanzi: '老师',
    translation: 'teacher',
    syllables: [
      { pinyin: 'lǎo', spoken: 'lǎo', tone: 3, contour: '21' },
      { pinyin: 'shī', spoken: 'shī', tone: 1, contour: '55' },
    ],
  },
  {
    hanzi: '学生',
    translation: 'student',
    syllables: [
      { pinyin: 'xué', spoken: 'xué', tone: 2, contour: '35' },
      { pinyin: 'sheng', spoken: 'sheng', tone: 5, contour: '3' },
    ],
  },
  {
    hanzi: '朋友',
    translation: 'friend',
    syllables: [
      { pinyin: 'péng', spoken: 'péng', tone: 2, contour: '35' },
      { pinyin: 'you', spoken: 'you', tone: 5, contour: '3' },
    ],
  },
];

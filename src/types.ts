export interface Syllable {
  pinyin: string;
  tone: string;
}

export interface Word {
  hanzi: string;
  pinyin: string;
  syllables: Syllable[];
  translation: string;
}

export interface ToneVerdict {
  syllableIndex: number;
  expected: string;
  actual: string;
  correct: boolean;
}

export interface ScoreResult {
  verdicts: ToneVerdict[];
  score: number;
  passed: boolean;
}

export interface Scorer {
  score(audioUri: string, word: Word): Promise<ScoreResult>;
}

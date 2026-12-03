import { Tone, Word } from './words';

export interface Verdict {
  expected: Tone;
  actual: Tone;
}

export interface ScoreResult {
  verdicts: Verdict[];
  score: number;
}

export interface Scorer {
  score(audioUri: string, word: Word): Promise<ScoreResult>;
}

const PASS_SCORE = 0.8;

export const isCorrect = (v: Verdict) => v.expected === v.actual;

export const isPass = (r: ScoreResult) => r.verdicts.every(isCorrect) && r.score >= PASS_SCORE;

const TONES: Tone[] = [1, 2, 3, 4, 5];

export const stubScorer: Scorer = {
  async score(_audioUri, word) {
    const verdicts = word.syllables.map(({ tone }) => {
      const others = TONES.filter((t) => t !== tone);
      const actual = Math.random() < 0.7 ? tone : others[Math.floor(Math.random() * others.length)];
      return { expected: tone, actual };
    });
    return { verdicts, score: verdicts.filter(isCorrect).length / verdicts.length };
  },
};

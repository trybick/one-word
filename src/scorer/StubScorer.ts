import { Scorer, ScoreResult, Word, ToneVerdict } from '../types';

export class StubScorer implements Scorer {
  async score(audioUri: string, word: Word): Promise<ScoreResult> {
    const verdicts: ToneVerdict[] = word.syllables.map((syllable, index) => {
      const correct = Math.random() > 0.3;
      return {
        syllableIndex: index,
        expected: syllable.tone,
        actual: correct ? syllable.tone : this.randomWrongTone(syllable.tone),
        correct,
      };
    });

    const correctCount = verdicts.filter(v => v.correct).length;
    const score = correctCount / verdicts.length;
    const passed = score >= 0.7;

    return { verdicts, score, passed };
  }

  private randomWrongTone(correctTone: string): string {
    const wrongTones = ['55', '35', '214', '51', '5'].filter(t => t !== correctTone);
    return wrongTones[Math.floor(Math.random() * wrongTones.length)];
  }
}

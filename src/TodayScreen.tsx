import Ionicons from '@expo/vector-icons/Ionicons';
import {
  RecordingPresets,
  requestRecordingPermissionsAsync,
  setAudioModeAsync,
  useAudioPlayer,
  useAudioPlayerStatus,
  useAudioRecorder,
} from 'expo-audio';
import { useEffect, useRef, useState } from 'react';
import { Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import ToneContour from './components/ToneContour';
import { IconButton, TopBar } from './components/TopBar';
import { describeMicFailure, messageForMicError } from './mic';
import { allowsWordRefresh, canLeaveToday, type Phase } from './attempt';
import { isCorrect, isPass, ScoreResult, stubScorer as scorer } from './scorer';
import { colors } from './theme';
import { TONE_CONTOUR, Tone, Word } from './words';

interface Props {
  word: Word;
  onIdleChange: (idle: boolean) => void;
  onOpenHistory: () => void;
  onOpenSettings: () => void;
}

const toneName = (tone: Tone) => (tone === 5 ? 'the neutral tone' : `tone ${tone}`);

export default function TodayScreen({ word, onIdleChange, onOpenHistory, onOpenSettings }: Props) {
  const insets = useSafeAreaInsets();
  const recorder = useAudioRecorder(RecordingPresets.HIGH_QUALITY);
  const busy = useRef(false);
  const [phase, setPhase] = useState<Phase>('idle');
  const [uri, setUri] = useState<string | null>(null);
  const [result, setResult] = useState<ScoreResult | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [activeWord, setActiveWord] = useState(word);
  const player = useAudioPlayer(uri);
  const { playing } = useAudioPlayerStatus(player);

  if (word !== activeWord && allowsWordRefresh(phase)) {
    setActiveWord(word);
    setError(null);
    setResult(null);
    setUri(null);
    setPhase('idle');
  }

  const pinyin = activeWord.syllables.map((s) => s.pinyin).join('');
  const spoken = activeWord.syllables.map((s) => s.spoken).join('');
  const passed = result !== null && isPass(result);
  const leaveBlocked = !canLeaveToday(phase);

  useEffect(() => {
    onIdleChange(allowsWordRefresh(phase));
  }, [phase, onIdleChange]);

  const startRecording = async () => {
    if (busy.current) return;
    busy.current = true;
    onIdleChange(false);
    setPhase('starting');
    setError(null);
    setResult(null);
    setUri(null);
    try {
      const { granted } = await requestRecordingPermissionsAsync();
      if (!granted) {
        setError(await describeMicFailure());
        setPhase('idle');
        return;
      }
      await setAudioModeAsync({ allowsRecording: true, playsInSilentMode: true });
      await recorder.prepareToRecordAsync();
      recorder.record();
      setPhase('recording');
    } catch (e) {
      setError(messageForMicError(e));
      setPhase('idle');
    } finally {
      busy.current = false;
    }
  };

  const stopRecording = async () => {
    if (busy.current) return;
    busy.current = true;
    setPhase('scoring');
    try {
      await recorder.stop();
      if (!recorder.uri) throw new Error('no audio was captured');
      setUri(recorder.uri);
      setResult(await scorer.score(recorder.uri, activeWord));
      setPhase('done');
    } catch (e) {
      setError(`Could not score the recording: ${e instanceof Error ? e.message : String(e)}`);
      setPhase('idle');
    } finally {
      busy.current = false;
    }
  };

  const playBack = () => {
    player.seekTo(0);
    player.play();
  };

  const retry = () => {
    setError(null);
    setResult(null);
    setUri(null);
    setPhase('idle');
  };

  return (
    <View style={styles.container}>
      <TopBar
        title="Today"
        left={
          <IconButton
            icon="time-outline"
            label="History"
            testID="history-button"
            disabled={leaveBlocked}
            onPress={onOpenHistory}
          />
        }
        right={
          <IconButton
            icon="settings-outline"
            label="Settings"
            testID="settings-button"
            disabled={leaveBlocked}
            onPress={onOpenSettings}
          />
        }
      />
      <ScrollView contentContainerStyle={[styles.content, { paddingBottom: insets.bottom + 24 }]}>
        <Text testID="word-pinyin" style={styles.pinyin}>
          {pinyin}
        </Text>
        <View style={styles.hanziRow}>
          <Text style={styles.hanzi}>{activeWord.hanzi}</Text>
          <View style={styles.seal}>
            <Text style={styles.sealText}>{'每日\n一词'}</Text>
          </View>
        </View>
        <Text style={styles.translation}>{activeWord.translation}</Text>
        {spoken !== pinyin && <Text style={styles.spokenAs}>spoken as {spoken}</Text>}

        <View style={styles.contours}>
          {activeWord.syllables.map((s, i) => {
            const verdict = result?.verdicts[i];
            const overlay = verdict && !isCorrect(verdict) ? TONE_CONTOUR[verdict.actual] : undefined;
            return (
              <View key={i} style={styles.contourItem}>
                <ToneContour contour={s.contour} userContour={overlay} />
                <Text style={styles.syllableLabel}>{s.spoken}</Text>
              </View>
            );
          })}
        </View>

        <Pressable
          testID="native-audio-button"
          disabled
          accessibilityState={{ disabled: true }}
          style={[styles.outlineButton, styles.disabled]}>
          <Ionicons name="volume-high" size={20} color={colors.brown} />
          <Text style={styles.outlineButtonText}>Play native audio</Text>
        </Pressable>

        {result && (
          <View testID="result" style={styles.result}>
            <View style={styles.verdicts}>
              {activeWord.syllables.map((s, i) => {
                const verdict = result.verdicts[i];
                const correct = isCorrect(verdict);
                return (
                  <View key={i} style={[styles.verdict, i > 0 && styles.verdictDivider]}>
                    <Ionicons
                      name={correct ? 'checkmark-circle-outline' : 'close'}
                      size={28}
                      color={correct ? colors.ink : colors.red}
                    />
                    <Text style={styles.verdictTitle}>syllable {s.spoken}</Text>
                    <Text style={styles.verdictDetail}>
                      {correct ? 'correct' : `You said ${toneName(verdict.actual)}.`}
                    </Text>
                  </View>
                );
              })}
            </View>
            <Text style={styles.demoNote}>Demo scoring: the audio is not analysed yet.</Text>
            <View style={styles.actions}>
              <Pressable
                testID="play-button"
                disabled={playing}
                onPress={playBack}
                style={[styles.outlineButton, playing && styles.disabled]}>
                <Ionicons name="play" size={18} color={colors.brown} />
                <Text style={styles.outlineButtonText}>{playing ? 'Playing…' : 'Play back'}</Text>
              </Pressable>
              {passed ? (
                <View testID="passed" style={styles.passed}>
                  <Ionicons name="checkmark-circle" size={22} color={colors.ink} />
                  <Text style={styles.passedText}>Passed</Text>
                </View>
              ) : (
                <Pressable
                  testID="try-again-button"
                  accessibilityRole="button"
                  accessibilityLabel="Try again"
                  onPress={retry}
                  style={styles.tryAgain}>
                  <Text style={styles.tryAgainText}>Try again</Text>
                </Pressable>
              )}
            </View>
          </View>
        )}

        {error && (
          <Text testID="error-message" accessibilityRole="alert" style={styles.error}>
            {error}
          </Text>
        )}

        <Pressable
          testID="record-button"
          accessibilityRole="button"
          accessibilityLabel={phase === 'recording' ? 'Stop recording' : 'Record'}
          disabled={phase === 'scoring' || phase === 'starting'}
          onPress={phase === 'recording' ? stopRecording : startRecording}
          style={[styles.recordRing, phase === 'recording' && styles.recordRingActive]}>
          <View style={styles.recordInner}>
            <Ionicons name={phase === 'recording' ? 'stop' : 'mic'} size={38} color={colors.ink} />
          </View>
        </Pressable>
        <Text style={styles.recordLabel}>
          {phase === 'recording' ? 'Stop' : phase === 'scoring' ? 'Scoring…' : phase === 'starting' ? 'Starting…' : 'Record'}
        </Text>
      </ScrollView>
    </View>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1 },
  content: { flexGrow: 1, alignItems: 'center', paddingHorizontal: 24, paddingTop: 16 },
  pinyin: { fontSize: 56, fontWeight: '300', color: colors.ink, letterSpacing: 2 },
  hanziRow: { flexDirection: 'row', alignItems: 'center', gap: 12, marginTop: 8 },
  hanzi: { fontSize: 24, color: colors.inkSoft },
  seal: {
    width: 32,
    height: 32,
    backgroundColor: colors.red,
    alignItems: 'center',
    justifyContent: 'center',
  },
  sealText: { fontSize: 9, lineHeight: 11, color: colors.paper, textAlign: 'center' },
  translation: { fontSize: 18, color: colors.inkSoft, marginTop: 8 },
  spokenAs: { fontSize: 14, color: colors.muted, fontStyle: 'italic', marginTop: 4 },
  contours: { flexDirection: 'row', justifyContent: 'center', gap: 28, marginTop: 28 },
  contourItem: { alignItems: 'center' },
  syllableLabel: { fontSize: 16, fontWeight: '500', color: colors.ink, marginTop: 6 },
  outlineButton: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'center',
    gap: 8,
    marginTop: 24,
    paddingVertical: 12,
    paddingHorizontal: 24,
    borderRadius: 8,
    borderWidth: 1.5,
    borderColor: colors.brown,
    backgroundColor: colors.card,
  },
  outlineButtonText: { fontSize: 16, fontWeight: '500', color: colors.brown },
  disabled: { opacity: 0.45 },
  result: { alignSelf: 'stretch', alignItems: 'center', marginTop: 20 },
  verdicts: { flexDirection: 'row', alignSelf: 'stretch' },
  verdict: { flex: 1, alignItems: 'center', gap: 2, paddingVertical: 4 },
  verdictDivider: { borderLeftWidth: 1, borderLeftColor: colors.line },
  verdictTitle: { fontSize: 15, color: colors.ink },
  verdictDetail: { fontSize: 13, fontStyle: 'italic', color: colors.inkSoft },
  demoNote: { fontSize: 12, color: colors.muted, marginTop: 10 },
  actions: { flexDirection: 'row', flexWrap: 'wrap', justifyContent: 'center', gap: 12 },
  passed: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 6,
    marginTop: 24,
    paddingVertical: 12,
    paddingHorizontal: 20,
  },
  passedText: { fontSize: 16, fontWeight: '600', color: colors.ink },
  tryAgain: {
    marginTop: 24,
    paddingVertical: 12,
    paddingHorizontal: 22,
    borderRadius: 8,
    backgroundColor: colors.ink,
  },
  tryAgainText: { fontSize: 16, fontWeight: '600', color: colors.paper },
  error: { marginTop: 16, fontSize: 14, color: colors.red, textAlign: 'center' },
  recordRing: {
    width: 88,
    height: 88,
    borderRadius: 44,
    borderWidth: 3,
    borderColor: colors.ink,
    alignItems: 'center',
    justifyContent: 'center',
    marginTop: 28,
  },
  recordRingActive: { borderColor: colors.red },
  recordInner: {
    width: 74,
    height: 74,
    borderRadius: 37,
    borderWidth: 1.5,
    borderColor: colors.red,
    alignItems: 'center',
    justifyContent: 'center',
  },
  recordLabel: { fontSize: 16, fontWeight: '500', color: colors.ink, marginTop: 10 },
});

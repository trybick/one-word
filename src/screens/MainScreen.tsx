import React, { useState, useEffect } from 'react';
import {
  View,
  Text,
  TouchableOpacity,
  StyleSheet,
  Alert,
  Dimensions,
} from 'react-native';
import { Audio } from 'expo-av';
import { Ionicons } from '@expo/vector-icons';
import { getWordOfDay } from '../utils/wordOfDay';
import { StubScorer } from '../scorer/StubScorer';
import { ScoreResult } from '../types';
import ToneContour from '../components/ToneContour';

const scorer = new StubScorer();

type ScreenState = 'initial' | 'recording' | 'playing' | 'scored';

export default function MainScreen({ navigation }: any) {
  const word = getWordOfDay();
  const [state, setState] = useState<ScreenState>('initial');
  const [recording, setRecording] = useState<Audio.Recording | null>(null);
  const [recordedUri, setRecordedUri] = useState<string | null>(null);
  const [scoreResult, setScoreResult] = useState<ScoreResult | null>(null);
  const [permissionGranted, setPermissionGranted] = useState(false);

  useEffect(() => {
    requestPermissions();
  }, []);

  async function requestPermissions() {
    const { status } = await Audio.requestPermissionsAsync();
    setPermissionGranted(status === 'granted');
    if (status === 'granted') {
      await Audio.setAudioModeAsync({
        allowsRecordingIOS: true,
        playsInSilentModeIOS: true,
      });
    }
  }

  async function startRecording() {
    if (!permissionGranted) {
      Alert.alert('Permission needed', 'Please grant microphone permission');
      return;
    }

    try {
      const { recording } = await Audio.Recording.createAsync(
        Audio.RecordingOptionsPresets.HIGH_QUALITY
      );
      setRecording(recording);
      setState('recording');
    } catch (error) {
      console.error('Failed to start recording', error);
      Alert.alert('Error', 'Failed to start recording');
    }
  }

  async function stopRecording() {
    if (!recording) return;

    try {
      await recording.stopAndUnloadAsync();
      const uri = recording.getURI();
      setRecording(null);
      setRecordedUri(uri);
      
      if (uri) {
        const result = await scorer.score(uri, word);
        setScoreResult(result);
        setState('scored');
      }
    } catch (error) {
      console.error('Failed to stop recording', error);
      Alert.alert('Error', 'Failed to process recording');
    }
  }

  async function playRecording() {
    if (!recordedUri) return;

    try {
      setState('playing');
      const { sound } = await Audio.Sound.createAsync({ uri: recordedUri });
      await sound.playAsync();
      sound.setOnPlaybackStatusUpdate((status: any) => {
        if (status.didJustFinish) {
          setState('scored');
          sound.unloadAsync();
        }
      });
    } catch (error) {
      console.error('Failed to play recording', error);
      setState('scored');
    }
  }

  function retry() {
    setRecordedUri(null);
    setScoreResult(null);
    setState('initial');
  }

  const fullPinyin = word.syllables.map(s => s.pinyin).join(' ');

  return (
    <View style={styles.container}>
      <View style={styles.header}>
        <TouchableOpacity onPress={() => navigation.navigate('History')}>
          <Ionicons name="time-outline" size={24} color="#2C1810" />
        </TouchableOpacity>
        <Text style={styles.headerTitle}>Today</Text>
        <TouchableOpacity onPress={() => navigation.navigate('Settings')}>
          <Ionicons name="settings-outline" size={24} color="#2C1810" />
        </TouchableOpacity>
      </View>

      <View style={styles.content}>
        <View style={styles.wordSection}>
          <Text style={styles.pinyin}>{fullPinyin}</Text>
          <View style={styles.hanziRow}>
            <Text style={styles.hanzi}>{word.hanzi}</Text>
            <View style={styles.seal}>
              <Text style={styles.sealText}>每日{'\n'}一字</Text>
            </View>
          </View>
          <Text style={styles.translation}>{word.translation}</Text>
          <Text style={styles.spokenAs}>spoken as {fullPinyin}</Text>
        </View>

        <View style={styles.contoursSection}>
          {word.syllables.map((syllable, index) => (
            <View key={index} style={styles.contourItem}>
              <ToneContour
                tone={syllable.tone}
                width={110}
                height={70}
                userTone={scoreResult?.verdicts[index]?.actual}
              />
              <Text style={styles.syllableLabel}>{syllable.pinyin}</Text>
            </View>
          ))}
        </View>

        <TouchableOpacity style={styles.nativeAudioButton} disabled>
          <Ionicons name="volume-high" size={20} color="#6B4423" />
          <Text style={styles.nativeAudioText}>Play native audio</Text>
        </TouchableOpacity>

        {scoreResult && (
          <View style={styles.resultSection}>
            {word.syllables.map((syllable, index) => {
              const verdict = scoreResult.verdicts[index];
              return (
                <View key={index} style={styles.verdictRow}>
                  <View style={styles.verdictItem}>
                    {verdict.correct ? (
                      <Ionicons name="checkmark-circle" size={24} color="#4A7C59" />
                    ) : (
                      <Ionicons name="close-circle" size={24} color="#A0442C" />
                    )}
                    <Text style={styles.verdictText}>
                      syllable {syllable.pinyin}
                    </Text>
                    <Text style={[styles.verdictLabel, verdict.correct && styles.correctLabel]}>
                      {verdict.correct ? 'correct' : `You said tone ${verdict.actual.length}.`}
                    </Text>
                  </View>
                  {index < word.syllables.length - 1 && <View style={styles.verdictDivider} />}
                </View>
              );
            })}
          </View>
        )}

        <View style={styles.recordSection}>
          <TouchableOpacity
            style={[styles.recordButton, state === 'recording' && styles.recordButtonActive]}
            onPress={state === 'recording' ? stopRecording : startRecording}
            onLongPress={state === 'recording' ? stopRecording : undefined}
          >
            <View style={styles.recordButtonInner}>
              <Ionicons 
                name="mic" 
                size={40} 
                color={state === 'recording' ? '#A0442C' : '#2C1810'} 
              />
            </View>
          </TouchableOpacity>
          <Text style={styles.recordLabel}>
            {state === 'recording' ? 'Recording...' : 'Record'}
          </Text>
        </View>

        {recordedUri && (state === 'scored' || state === 'playing') && (
          <View style={styles.actionButtons}>
            <TouchableOpacity
              style={styles.secondaryButton}
              onPress={playRecording}
              disabled={state === 'playing'}
            >
              <Ionicons name="play" size={20} color="#6B4423" />
              <Text style={styles.secondaryButtonText}>
                {state === 'playing' ? 'Playing...' : 'Play back'}
              </Text>
            </TouchableOpacity>
            
            {scoreResult && !scoreResult.passed && (
              <TouchableOpacity style={styles.retryButton} onPress={retry}>
                <Text style={styles.retryButtonText}>Try again</Text>
              </TouchableOpacity>
            )}
            
            {scoreResult && scoreResult.passed && (
              <View style={styles.passedBadge}>
                <Ionicons name="checkmark-circle" size={24} color="#4A7C59" />
                <Text style={styles.passedText}>Passed!</Text>
              </View>
            )}
          </View>
        )}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: '#E8DCC8',
  },
  header: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
    paddingTop: 50,
    paddingHorizontal: 20,
    paddingBottom: 15,
  },
  headerTitle: {
    fontSize: 20,
    fontWeight: '500',
    color: '#2C1810',
    letterSpacing: 0.5,
  },
  content: {
    flex: 1,
    paddingHorizontal: 24,
  },
  wordSection: {
    alignItems: 'center',
    marginTop: 20,
    marginBottom: 30,
  },
  pinyin: {
    fontSize: 56,
    fontWeight: '300',
    color: '#2C1810',
    marginBottom: 8,
    letterSpacing: 2,
  },
  hanziRow: {
    flexDirection: 'row',
    alignItems: 'center',
    marginBottom: 8,
  },
  hanzi: {
    fontSize: 24,
    color: '#4A3828',
    marginRight: 12,
  },
  seal: {
    width: 32,
    height: 32,
    backgroundColor: '#A0442C',
    justifyContent: 'center',
    alignItems: 'center',
    borderWidth: 1,
    borderColor: '#7A3322',
  },
  sealText: {
    fontSize: 9,
    color: '#E8DCC8',
    textAlign: 'center',
    lineHeight: 11,
    fontWeight: '500',
  },
  translation: {
    fontSize: 18,
    color: '#4A3828',
    marginBottom: 4,
  },
  spokenAs: {
    fontSize: 14,
    color: '#8B7355',
    fontStyle: 'italic',
  },
  contoursSection: {
    flexDirection: 'row',
    justifyContent: 'center',
    gap: 30,
    marginBottom: 20,
  },
  contourItem: {
    alignItems: 'center',
  },
  syllableLabel: {
    fontSize: 16,
    color: '#2C1810',
    marginTop: 8,
    fontWeight: '500',
  },
  nativeAudioButton: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'center',
    backgroundColor: '#F5EFE6',
    paddingVertical: 12,
    paddingHorizontal: 24,
    borderRadius: 8,
    borderWidth: 1.5,
    borderColor: '#C4B5A0',
    marginBottom: 20,
    gap: 8,
  },
  nativeAudioText: {
    fontSize: 16,
    color: '#6B4423',
    fontWeight: '500',
  },
  resultSection: {
    marginBottom: 20,
  },
  verdictRow: {
    flexDirection: 'row',
    alignItems: 'center',
  },
  verdictItem: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
    flex: 1,
    paddingVertical: 8,
  },
  verdictDivider: {
    width: 1,
    height: 24,
    backgroundColor: '#C4B5A0',
    marginHorizontal: 8,
  },
  verdictText: {
    fontSize: 14,
    color: '#2C1810',
  },
  verdictLabel: {
    fontSize: 13,
    color: '#A0442C',
    fontStyle: 'italic',
  },
  correctLabel: {
    color: '#4A7C59',
  },
  recordSection: {
    alignItems: 'center',
    marginTop: 10,
  },
  recordButton: {
    width: 90,
    height: 90,
    borderRadius: 45,
    backgroundColor: '#F5EFE6',
    borderWidth: 3,
    borderColor: '#2C1810',
    justifyContent: 'center',
    alignItems: 'center',
    shadowColor: '#000',
    shadowOffset: { width: 0, height: 2 },
    shadowOpacity: 0.1,
    shadowRadius: 4,
    elevation: 3,
  },
  recordButtonActive: {
    borderColor: '#A0442C',
    backgroundColor: '#F5E8DC',
  },
  recordButtonInner: {
    width: 78,
    height: 78,
    borderRadius: 39,
    borderWidth: 2,
    borderColor: '#2C1810',
    justifyContent: 'center',
    alignItems: 'center',
  },
  recordLabel: {
    marginTop: 12,
    fontSize: 16,
    color: '#2C1810',
    fontWeight: '500',
  },
  actionButtons: {
    flexDirection: 'row',
    justifyContent: 'center',
    gap: 12,
    marginTop: 20,
    flexWrap: 'wrap',
  },
  secondaryButton: {
    flexDirection: 'row',
    alignItems: 'center',
    backgroundColor: '#F5EFE6',
    paddingVertical: 10,
    paddingHorizontal: 18,
    borderRadius: 8,
    borderWidth: 1.5,
    borderColor: '#C4B5A0',
    gap: 6,
  },
  secondaryButtonText: {
    fontSize: 15,
    color: '#6B4423',
    fontWeight: '500',
  },
  retryButton: {
    backgroundColor: '#D4A373',
    paddingVertical: 10,
    paddingHorizontal: 20,
    borderRadius: 8,
    borderWidth: 1.5,
    borderColor: '#B8865A',
  },
  retryButtonText: {
    fontSize: 15,
    color: '#2C1810',
    fontWeight: '600',
  },
  passedBadge: {
    flexDirection: 'row',
    alignItems: 'center',
    backgroundColor: '#E8F5EC',
    paddingVertical: 10,
    paddingHorizontal: 18,
    borderRadius: 8,
    borderWidth: 1.5,
    borderColor: '#4A7C59',
    gap: 6,
  },
  passedText: {
    fontSize: 15,
    color: '#4A7C59',
    fontWeight: '600',
  },
});

import { StatusBar } from 'expo-status-bar';
import { useCallback, useEffect, useRef, useState } from 'react';
import { AppState, BackHandler, StyleSheet, View } from 'react-native';
import { SafeAreaProvider } from 'react-native-safe-area-context';

import PlaceholderScreen from './src/PlaceholderScreen';
import TodayScreen from './src/TodayScreen';
import { colors } from './src/theme';
import { getWordOfDay } from './src/wordOfDay';

type Screen = 'today' | 'history' | 'settings';

export default function App() {
  const [word, setWord] = useState(getWordOfDay);
  const [screen, setScreen] = useState<Screen>('today');
  const idleRef = useRef(true);
  const onIdleChange = useCallback((idle: boolean) => {
    idleRef.current = idle;
  }, []);

  useEffect(() => {
    const sub = AppState.addEventListener('change', (state) => {
      if (state === 'active' && idleRef.current) setWord(getWordOfDay());
    });
    return () => sub.remove();
  }, []);

  useEffect(() => {
    if (screen === 'today') return;
    const sub = BackHandler.addEventListener('hardwareBackPress', () => {
      setScreen('today');
      return true;
    });
    return () => sub.remove();
  }, [screen]);

  return (
    <SafeAreaProvider>
      <StatusBar style="dark" />
      <View style={styles.root}>
        <View style={[styles.root, screen !== 'today' && styles.hidden]}>
          <TodayScreen
            word={word}
            onIdleChange={onIdleChange}
            onOpenHistory={() => setScreen('history')}
            onOpenSettings={() => setScreen('settings')}
          />
        </View>
        {screen === 'history' && <PlaceholderScreen title="History" onBack={() => setScreen('today')} />}
        {screen === 'settings' && <PlaceholderScreen title="Settings" onBack={() => setScreen('today')} />}
      </View>
    </SafeAreaProvider>
  );
}

const styles = StyleSheet.create({
  root: { flex: 1, backgroundColor: colors.paper },
  hidden: { display: 'none' },
});

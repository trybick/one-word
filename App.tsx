import { StatusBar } from 'expo-status-bar';
import { useState } from 'react';
import { StyleSheet, View } from 'react-native';
import { SafeAreaProvider } from 'react-native-safe-area-context';

import PlaceholderScreen from './src/PlaceholderScreen';
import TodayScreen from './src/TodayScreen';
import { colors } from './src/theme';
import { useWordOfDay } from './src/wordOfDay';

type Screen = 'today' | 'history' | 'settings';

export default function App() {
  const word = useWordOfDay();
  const [screen, setScreen] = useState<Screen>('today');

  return (
    <SafeAreaProvider>
      <StatusBar style="dark" />
      <View style={styles.root}>
        <View style={[styles.root, screen !== 'today' && styles.hidden]}>
          <TodayScreen
            key={word.hanzi}
            word={word}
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

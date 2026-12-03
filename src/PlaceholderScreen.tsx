import { StyleSheet, Text, View } from 'react-native';

import { IconButton, TopBar } from './components/TopBar';
import { colors } from './theme';

interface Props {
  title: string;
  onBack: () => void;
}

export default function PlaceholderScreen({ title, onBack }: Props) {
  return (
    <View style={styles.container}>
      <TopBar
        title={title}
        left={<IconButton icon="chevron-back" label="Back" testID="back-button" onPress={onBack} />}
      />
      <View style={styles.body}>
        <Text style={styles.text}>Nothing here yet.</Text>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1 },
  body: { flex: 1, alignItems: 'center', justifyContent: 'center' },
  text: { fontSize: 18, color: colors.muted, fontStyle: 'italic' },
});

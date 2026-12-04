import Svg, { Line, Path, Text as SvgText } from 'react-native-svg';

import { colors } from '../theme';
import { Contour } from '../words';

interface Props {
  contour: Contour;
  userContour?: Contour;
  width?: number;
  height?: number;
}

const MARGIN_Y = 12;
const MARGIN_X = 24;

export default function ToneContour({ contour, userContour, width = 110, height = 70 }: Props) {
  const y = (level: number) => MARGIN_Y + (5 - level) * ((height - 2 * MARGIN_Y) / 4);

  const pathFor = (c: Contour) => {
    const levels = [...c].map(Number);
    if (levels.length === 1) {
      return `M ${width * 0.35} ${y(levels[0])} L ${width * 0.65} ${y(levels[0])}`;
    }
    const step = (width - 2 * MARGIN_X) / (levels.length - 1);
    const points = levels.map((level, i) => [MARGIN_X + i * step, y(level)]);
    return points.reduce((d, [px, py], i) => {
      if (i === 0) return `M ${px} ${py}`;
      const [prevX, prevY] = points[i - 1];
      const mid = (prevX + px) / 2;
      return `${d} C ${mid} ${prevY} ${mid} ${py} ${px} ${py}`;
    }, '');
  };

  const opacity = (c: Contour) => (c.length === 1 ? 0.45 : 1);

  return (
    <Svg width={width} height={height}>
      {[1, 2, 3, 4, 5].map((level) => (
        <Line
          key={level}
          x1={0}
          x2={width}
          y1={y(level)}
          y2={y(level)}
          stroke={colors.line}
          strokeWidth={0.5}
          strokeDasharray="2,2"
        />
      ))}
      <SvgText x={2} y={y(5) - 3} fontSize={10} fill={colors.muted}>
        5
      </SvgText>
      <SvgText x={2} y={y(1) + 11} fontSize={10} fill={colors.muted}>
        1
      </SvgText>
      <Path
        d={pathFor(contour)}
        stroke={colors.ink}
        strokeWidth={4}
        strokeLinecap="round"
        fill="none"
        opacity={opacity(contour)}
      />
      {userContour && (
        <Path
          d={pathFor(userContour)}
          stroke={colors.red}
          strokeWidth={2.5}
          strokeLinecap="round"
          fill="none"
          opacity={opacity(userContour)}
        />
      )}
    </Svg>
  );
}

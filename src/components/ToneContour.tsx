import React from 'react';
import { View } from 'react-native';
import Svg, { Path, Line, Text as SvgText } from 'react-native-svg';

interface ToneContourProps {
  tone: string;
  width?: number;
  height?: number;
  userTone?: string;
}

export default function ToneContour({ 
  tone, 
  width = 120, 
  height = 80,
  userTone
}: ToneContourProps) {
  const levels = tone.split('').map(Number);
  const userLevels = userTone?.split('').map(Number);
  
  const pathData = levelsToPath(levels, width, height);
  const userPathData = userLevels ? levelsToPath(userLevels, width, height) : null;

  return (
    <Svg width={width} height={height}>
      {[1, 2, 3, 4, 5].map(level => (
        <Line
          key={level}
          x1="0"
          y1={levelToY(level, height)}
          x2={width}
          y2={levelToY(level, height)}
          stroke="#D4C4B0"
          strokeWidth="0.5"
          strokeDasharray="2,2"
        />
      ))}
      
      <SvgText x="4" y={levelToY(5, height) + 4} fontSize="10" fill="#8B7355">5</SvgText>
      <SvgText x="4" y={levelToY(1, height) + 4} fontSize="10" fill="#8B7355">1</SvgText>

      {userPathData && (
        <Path
          d={userPathData}
          stroke="#D4A373"
          strokeWidth="3"
          fill="none"
          strokeLinecap="round"
          strokeLinejoin="round"
          opacity={0.6}
        />
      )}

      <Path
        d={pathData}
        stroke="#2C1810"
        strokeWidth="4"
        fill="none"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </Svg>
  );
}

function levelsToPath(levels: number[], width: number, height: number): string {
  const padding = 20;
  const usableWidth = width - padding * 2;
  const segmentWidth = usableWidth / (levels.length - 1 || 1);
  
  const points = levels.map((level, i) => ({
    x: padding + i * segmentWidth,
    y: levelToY(level, height),
  }));

  if (points.length === 1) {
    const start = points[0];
    return `M ${padding},${start.y} L ${width - padding},${start.y}`;
  }

  let path = `M ${points[0].x},${points[0].y}`;
  for (let i = 1; i < points.length; i++) {
    const cp1x = points[i - 1].x + segmentWidth * 0.3;
    const cp1y = points[i - 1].y;
    const cp2x = points[i].x - segmentWidth * 0.3;
    const cp2y = points[i].y;
    path += ` C ${cp1x},${cp1y} ${cp2x},${cp2y} ${points[i].x},${points[i].y}`;
  }
  return path;
}

function levelToY(level: number, height: number): number {
  const margin = 15;
  const usableHeight = height - margin * 2;
  return margin + (5 - level) * (usableHeight / 4);
}

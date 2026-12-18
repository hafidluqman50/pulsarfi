import React from "react";

// Port of frontend/components/ui/Sparkline.tsx; `progress` draws the line in.
export const Sparkline: React.FC<{ data: number[]; width?: number; height?: number; positive: boolean; strokeWidth?: number; progress?: number }> = ({ data, width = 80, height = 24, positive, strokeWidth = 1.25, progress = 1 }) => {
  const min = Math.min(...data), max = Math.max(...data);
  const range = max - min || 1;
  const stepX = width / (data.length - 1);
  const points = data.map((v, i) => `${(i * stepX).toFixed(1)},${(height - ((v - min) / range) * height).toFixed(1)}`).join(" ");
  const len = width * 2.2;
  return (
    <svg width={width} height={height} viewBox={`0 0 ${width} ${height}`} style={{ display: "block", overflow: "visible" }}>
      <polyline fill="none" stroke={positive ? "#1f7a4b" : "#c8102e"} strokeWidth={strokeWidth} strokeLinejoin="round" strokeLinecap="round" points={points} strokeDasharray={len} strokeDashoffset={len * (1 - progress)} />
    </svg>
  );
};

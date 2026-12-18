import React from "react";
import { useCurrentFrame } from "remotion";

// Port of frontend/components/ui/SplitFlap.tsx. The app ticks every 55 ms with Math.random();
// here a tick is 2 frames and glyphs come from a seeded hash so every render is identical.
const GLYPHS = " 0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ.,+-%:";
const TICK_FRAMES = 2;
const SETTLE_DELAY_TICKS = 3;
const hash = (a: number, b: number) => {
  const x = Math.sin(a * 127.1 + b * 311.7) * 43758.5453;
  return x - Math.floor(x);
};

export const SplitFlap: React.FC<{ text: string; size?: number; color?: string; startFrame?: number }> = ({ text, size = 20, color, startFrame = 0 }) => {
  const frame = useCurrentFrame();
  const tick = Math.floor((frame - startFrame) / TICK_FRAMES);
  const shown = text
    .split("")
    .map((ch, i) => {
      if (tick < 0) return " ";
      if (tick >= SETTLE_DELAY_TICKS + i || ch === " ") return ch;
      return GLYPHS[Math.floor(hash(tick, i + text.length) * GLYPHS.length)];
    })
    .join("");
  return (
    <span style={{ display: "inline-flex", gap: Math.max(2, Math.round(size * 0.1)) }}>
      {shown.split("").map((character, index) => (
        <span
          key={index}
          className="mono"
          style={{
            position: "relative", width: Math.round(size * 0.74), height: Math.round(size * 1.3), display: "inline-grid", placeItems: "center",
            background: "#f3f0ea", color: color ?? "var(--ink)", fontSize: size, fontWeight: 600, lineHeight: 1, borderRadius: 2, overflow: "hidden",
            boxShadow: "inset 0 -1px 0 #e3ddd2, 0 1px 0 #d9d1c4",
          }}
        >
          <span style={{ display: "block" }}>{character === " " ? " " : character}</span>
          <span style={{ position: "absolute", left: 0, right: 0, top: "50%", height: 1, background: "rgba(22,17,14,.12)" }} />
        </span>
      ))}
    </span>
  );
};

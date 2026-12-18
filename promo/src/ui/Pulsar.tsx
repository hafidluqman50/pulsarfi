import React from "react";
import { interpolate, useCurrentFrame } from "remotion";

// Frame-driven port of the .pulsar mark (pulse-dot + pulse-ring, 1.6 s loop) from globals.css.
export const Pulsar: React.FC<{ size?: number }> = ({ size = 10 }) => {
  const frame = useCurrentFrame();
  const t = (frame % 48) / 48;
  const ring = interpolate(t, [0, 1], [0.85, 2.4]);
  const dot = 0.775 + 0.225 * Math.cos(t * Math.PI * 2);
  return (
    <span style={{ position: "relative", width: size, height: size, display: "inline-block", flex: "none" }}>
      <span style={{ position: "absolute", inset: 0, borderRadius: "50%", background: "var(--merah)", opacity: dot }} />
      <span style={{ position: "absolute", inset: 0, borderRadius: "50%", background: "var(--merah)", transform: `scale(${ring})`, opacity: 0.9 * (1 - t) }} />
    </span>
  );
};

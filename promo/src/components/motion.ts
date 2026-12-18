import { interpolate, spring, useCurrentFrame, useVideoConfig } from "remotion";

// 0 → 1 spring that starts `delay` frames into the current Sequence.
export const useIn = (delay: number, damping = 14) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();
  return spring({ frame: frame - delay, fps, config: { damping, mass: 0.7 } });
};

// Linear 0 → 1 between two frames, clamped.
export const useProgress = (start: number, end: number) => {
  const frame = useCurrentFrame();
  return interpolate(frame, [start, end], [0, 1], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });
};

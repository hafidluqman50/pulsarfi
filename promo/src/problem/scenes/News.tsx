import React from "react";
import { AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig } from "remotion";
import { useLayout } from "../../theme";
import { Stage, project, type Cam } from "../three/Stage";
import { Lights } from "../three/Lights";
import { Copy, Tag } from "../Copy";
import TL from "../timeline.json";

const MERAH = "#c8102e";
const POS = "#1f7a4b";

// Time axis: x = -10 at 13:30 (session II opens) … x = 10 at 09:30 next day.
// Close 15:50 → x = -10 + 20 * (2.33 / 20) ≈ -7.67; news 21:00 → ≈ -2.5; open 09:00 → ≈ 9.5.
const X_CLOSE = -7.67;
const X_NEWS = -2.5;
const X_OPEN = 9.5;
const BASE = 2.2;
const ARB_Y = -1.6;
const day = [0.1, -0.15, 0.2, 0.05, 0.25, -0.1, 0.15, 0.3, 0.1, 0.22];

const Chart: React.FC<{ sx: number }> = ({ sx }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();
  const L = TL.local;
  const pulse = interpolate(frame, [L.newsPulse, L.newsPulse + 40], [0, 1], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });
  const gap = spring({ frame: frame - L.newsGap, fps, config: { damping: 9, mass: 0.6 } });
  const gapLen = (BASE - ARB_Y) * gap;
  return (
    <group>
      {/* session candles until the close */}
      {day.map((d, i) => {
        const x = (-10 + i * 0.25) * sx;
        const show = interpolate(frame, [4 + i * 2, 10 + i * 2], [0, 1], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });
        const h = 0.25 + Math.abs(d) * 1.6;
        return (
          <mesh key={i} position={[x, BASE + d, 0]} scale={[0.16, h * show + 0.001, 0.16]}>
            <boxGeometry />
            <meshStandardMaterial color={d >= 0 ? POS : MERAH} roughness={0.5} />
          </mesh>
        );
      })}
      {/* closed hours: price frozen, shown as a dim dotted line */}
      {Array.from({ length: 34 }, (_, i) => {
        const x = (X_CLOSE + 0.3 + i * ((X_OPEN - X_CLOSE - 0.6) / 33)) * sx;
        const show = interpolate(frame, [20 + i * 0.9, 26 + i * 0.9], [0, 1], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });
        return (
          <mesh key={`d${i}`} position={[x, BASE + 0.3, 0]} scale={0.09 * show + 0.0001}>
            <sphereGeometry args={[1, 12, 12]} />
            <meshStandardMaterial color="#6b635c" />
          </mesh>
        );
      })}
      {/* closed-market floor */}
      <mesh position={[((X_CLOSE + X_OPEN) / 2) * sx, -2.4, 0]} rotation={[-Math.PI / 2, 0, 0]}>
        <planeGeometry args={[(X_OPEN - X_CLOSE) * sx, 3]} />
        <meshStandardMaterial color="#2a231e" />
      </mesh>
      {/* breaking-news pulse */}
      <mesh position={[X_NEWS * sx, BASE + 0.3, 0]} scale={(0.3 + pulse * 3.2) * Math.max(sx, 0.6)}>
        <torusGeometry args={[1, 0.03, 8, 64]} />
        <meshBasicMaterial color={MERAH} transparent opacity={pulse > 0 ? 1 - pulse : 0} />
      </mesh>
      <mesh position={[X_NEWS * sx, BASE + 0.3, 0]} scale={pulse > 0 ? 0.28 : 0.0001}>
        <sphereGeometry args={[1, 24, 24]} />
        <meshStandardMaterial color={MERAH} emissive={MERAH} emissiveIntensity={0.6} />
      </mesh>
      {/* ARB floor */}
      <mesh position={[X_OPEN * sx, ARB_Y - 0.02, 0]} rotation={[-Math.PI / 2, 0, 0]}>
        <planeGeometry args={[3.2, 2.4]} />
        <meshBasicMaterial color={MERAH} transparent opacity={0.35 * interpolate(frame, [L.newsGap - 10, L.newsGap], [0, 1], { extrapolateLeft: "clamp", extrapolateRight: "clamp" })} />
      </mesh>
      {/* opening gap-down candle */}
      <mesh position={[X_OPEN * sx, BASE + 0.3 - gapLen / 2, 0]} scale={[0.42, Math.max(0.001, gapLen), 0.42]}>
        <boxGeometry />
        <meshStandardMaterial color={MERAH} emissive={MERAH} emissiveIntensity={0.35} />
      </mesh>
    </group>
  );
};

export const News: React.FC = () => {
  const frame = useCurrentFrame();
  const { vertical, width, height } = useLayout();
  const L = TL.local;
  const t = frame / 180;
  const sx = vertical ? 0.33 : 1;
  const cam: Cam = vertical
    ? { position: [-0.6 + 1.2 * t, 2.6, 19], target: [0.2, 0.6, 0], fov: 46 }
    : { position: [-4 + 5 * t, 3.2, 18], target: [0.5, 1.6, 0], fov: 42 };
  const lab = (x: number, y: number) => project([x * sx, y, 0], cam, width, height);
  const fade = (a: number) => interpolate(frame, [a, a + 8], [0, 1], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });
  const [cx, cy] = lab(X_CLOSE, -0.6);
  const [nx, ny] = lab(X_NEWS, BASE - 1.3);
  const [ox, oy] = lab(X_OPEN, BASE + 1.6);
  const [ax0, ay] = lab(X_OPEN, ARB_Y - 1.1);
  const ax = Math.min(ax0, width - 260); // keep the ARB tag inside the frame on 9:16
  return (
    <AbsoluteFill>
      <Stage cam={cam} background="#16110e">
        <Lights />
        <Chart sx={sx} />
      </Stage>
      <Tag x={cx} y={cy} text="15:50 · close" opacity={fade(14)} />
      <Tag x={nx} y={ny} text="21:00 · breaking news" opacity={fade(L.newsPulse)} tone="merah" />
      <Tag x={ox} y={oy} text="09:00 · open" opacity={fade(L.newsGap - 18)} tone="paper" />
      <Tag x={ax} y={ay} text="ARB · Auto Rejection Bawah" opacity={fade(L.newsGap + 12)} tone="merah" />
      <Copy from={6} to={L.newsGap - 4} dark eyebrow="Overnight risk" lead="News breaks at night." accent="The market is closed." align={vertical ? "top" : "top"} />
      <Copy from={L.newsGap - 2} dark eyebrow="Overnight risk" lead="You can't exit until 09:00." accent="Then it gaps to ARB." align="top" />
    </AbsoluteFill>
  );
};

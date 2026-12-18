import React from "react";
import { AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig } from "remotion";
import { useLayout, font, color } from "../../theme";
import { Stage, type Cam } from "../three/Stage";
import { Lights } from "../three/Lights";
import { Copy } from "../Copy";
import { CLOSED_HOURS, openFraction } from "../schedule";
import TL from "../timeline.json";

const INK = "#16110e";
const CLOSED = "#3d342e";
const MERAH = "#c8102e";

// One box per hour of the week. Landscape: hours along x, days along z. Vertical: days along x, hours along z.
const HourGrid: React.FC<{ vertical: boolean }> = ({ vertical }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();
  const lift = interpolate(frame, [62, 92], [0, 1], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });
  const cells: React.ReactNode[] = [];
  for (let d = 0; d < 7; d++) {
    for (let h = 0; h < 24; h++) {
      const f = openFraction(d, h);
      const appear = spring({ frame: frame - (4 + d * 5 + h * 0.9), fps, config: { damping: 14 } });
      const height = 0.22 + (f > 0 ? 1.9 * f * lift : 0);
      const x = vertical ? (d - 3) * 1.1 : (h - 11.5) * 1.0;
      const z = vertical ? (h - 11.5) * 1.0 : (d - 3) * 1.1;
      const lit = f > 0 && lift > 0.02;
      cells.push(
        <mesh key={`${d}-${h}`} position={[x, (height * appear) / 2, z]} scale={[0.86, Math.max(0.001, height * appear), 0.86]}>
          <boxGeometry args={[1, 1, 1]} />
          <meshStandardMaterial color={lit ? MERAH : CLOSED} roughness={0.6} emissive={lit ? MERAH : "#000"} emissiveIntensity={lit ? 0.25 : 0} />
        </mesh>,
      );
    }
  }
  return <group>{cells}</group>;
};

export const Week: React.FC = () => {
  const frame = useCurrentFrame();
  const { vertical } = useLayout();
  const t = frame / 180;
  const ang = -0.5 + 0.35 * t;
  const cam: Cam = vertical
    ? { position: [Math.sin(ang) * 22, 30 - 3 * t, Math.cos(ang) * 22 + 6], target: [0, 0, 2.5], fov: 42 }
    : { position: [Math.sin(ang) * 20, 17 - 2 * t, Math.cos(ang) * 20], target: [1.5, 0, 0.5], fov: 40 };
  const L = TL.local;
  const count = Math.round(interpolate(frame, [L.weekCountStart, L.weekCountEnd], [0, CLOSED_HOURS], { extrapolateLeft: "clamp", extrapolateRight: "clamp" }));
  const countIn = interpolate(frame, [L.weekCountStart - 6, L.weekCountStart + 6], [0, 1], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });
  return (
    <AbsoluteFill>
      <Stage cam={cam} background={INK}>
        <Lights />
        <HourGrid vertical={vertical} />
      </Stage>
      <Copy from={4} dark eyebrow="The IDX trading week" lead="Every week, the Indonesian market is closed for" size={vertical ? 62 : 58} />
      <div style={{ position: "absolute", left: vertical ? 0 : 120, right: vertical ? 0 : undefined, bottom: vertical ? 420 : 90, textAlign: vertical ? "center" : "left", opacity: countIn }}>
        <span style={{ fontFamily: font.display, fontSize: vertical ? 260 : 230, lineHeight: 0.9, color: "#fbfaf7", letterSpacing: "-0.04em" }}>{count}</span>
        <span style={{ fontFamily: font.display, fontSize: vertical ? 90 : 80, color: "#fbfaf7", marginLeft: 16 }}>hrs</span>
        <div style={{ fontFamily: font.mono, fontSize: vertical ? 26 : 22, color: "#bcb2a3", marginTop: 14 }}>
          <span style={{ display: "inline-block", width: 16, height: 16, background: color.merah, marginRight: 10, verticalAlign: -2 }} />
          1 block = 1 hour · red = IDX regular session
        </div>
      </div>
    </AbsoluteFill>
  );
};

import React from "react";
import { AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig } from "remotion";
import { useLayout } from "../../theme";
import { Stage, type Cam } from "../three/Stage";
import { Lights } from "../three/Lights";
import { Copy } from "../Copy";
import TL from "../timeline.json";

const MERAH = "#c8102e";

const Gate: React.FC = () => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();
  const close = spring({ frame: frame - 14, fps, config: { damping: 16 } });
  const drop = spring({ frame: frame - TL.local.lockedClank + 8, fps, config: { damping: 8, mass: 0.7 } });
  const gx = 4.2 - 2.75 * close;
  return (
    <group>
      {[-1, 1].map((s) => (
        <mesh key={s} position={[s * gx, 0, 0]}>
          <boxGeometry args={[2.7, 6, 0.6]} />
          <meshStandardMaterial color="#5a4a3a" roughness={0.7} />
        </mesh>
      ))}
      {/* padlock */}
      <group position={[0, 6 - 6 * drop, 0.6]}>
        <mesh>
          <boxGeometry args={[1.5, 1.2, 0.5]} />
          <meshStandardMaterial color={MERAH} roughness={0.35} metalness={0.2} />
        </mesh>
        <mesh position={[0, 0.75, 0]}>
          <torusGeometry args={[0.48, 0.12, 12, 32, Math.PI]} />
          <meshStandardMaterial color="#bcb2a3" metalness={0.6} roughness={0.3} />
        </mesh>
      </group>
      {/* investors from abroad approaching, bouncing off once the gate is shut */}
      {Array.from({ length: 9 }, (_, i) => {
        const lane = (i % 3) - 1;
        const start = i * 6;
        const p = interpolate(frame, [start, start + 46], [0, 1], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });
        const z = 9 - p * 8.4;
        const bounce = frame > start + 46 ? Math.min(1, (frame - start - 46) / 20) : 0;
        return (
          <mesh key={i} position={[lane * 1.4 + (i % 2) * 0.3, -2.2 + (i % 3) * 0.9, z + bounce * 2.4]}>
            <sphereGeometry args={[0.32, 20, 20]} />
            <meshStandardMaterial color="#fbfaf7" roughness={0.6} />
          </mesh>
        );
      })}
    </group>
  );
};

export const Locked: React.FC = () => {
  const frame = useCurrentFrame();
  const { vertical } = useLayout();
  const t = frame / 120;
  const cam: Cam = vertical ? { position: [3 - 2 * t, 2.2, 17], target: [0, 0.2, 0], fov: 46 } : { position: [4 - 3 * t, 1.5, 12], target: [0, 0.3, 0], fov: 42 };
  return (
    <AbsoluteFill>
      <Stage cam={cam} background="#16110e">
        <Lights />
        <Gate />
      </Stage>
      <Copy from={4} to={64} dark eyebrow="Locked out" lead="Global investors need a local broker first." size={vertical ? 64 : 64} />
      <Copy from={64} dark eyebrow="Locked out" lead="Tokenized stocks?" accent="Mostly US equities." size={vertical ? 72 : 72} />
    </AbsoluteFill>
  );
};

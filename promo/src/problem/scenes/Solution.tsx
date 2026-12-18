import React from "react";
import { AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig } from "remotion";
import * as THREE from "three";
import { useLayout } from "../../theme";
import { Stage, project, type Cam } from "../three/Stage";
import { Lights } from "../three/Lights";
import { Coin } from "../three/Coin";
import { Copy, Tag } from "../Copy";
import TL from "../timeline.json";

const INK = "#16110e";
const MERAH = "#c8102e";
const POS = "#1f7a4b";
const L = TL.local;
const clamp = { extrapolateLeft: "clamp", extrapolateRight: "clamp" } as const;
const ease = (p: number) => 1 - Math.pow(1 - p, 3);

const vaultEdges = new THREE.EdgesGeometry(new THREE.BoxGeometry(3.2, 2.4, 3.2));
const RING_R = 5.2;
const RING_Y = 1.6;

// Where the coin is at a given frame: rising out of the vault, orbiting the 24-hour ring, then back in.
const coinPos = (f: number): [number, number, number] => {
  if (f < L.solutionMint) return [0, -0.3, 0];
  if (f < L.solutionOrbit) {
    const p = ease(interpolate(f, [L.solutionMint, L.solutionMint + 26], [0, 1], clamp));
    return [0, -0.3 + p * 3.4, 0];
  }
  if (f < L.solutionRedeem) {
    const toRing = ease(interpolate(f, [L.solutionOrbit, L.solutionOrbit + 14], [0, 1], clamp));
    const a = ((f - L.solutionOrbit) / (L.solutionRedeem - L.solutionOrbit)) * Math.PI * 2 + Math.PI / 2;
    return [Math.cos(a) * RING_R * toRing, 3.1 + (RING_Y - 3.1) * toRing, Math.sin(a) * RING_R * toRing];
  }
  const p = ease(interpolate(f, [L.solutionRedeem, L.solutionRedeem + 22], [0, 1], clamp));
  const from: [number, number, number] = [0, RING_Y, RING_R];
  return [from[0] * (1 - p), from[1] + (0 - from[1]) * p, from[2] * (1 - p)];
};

const Scene: React.FC = () => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();
  const drop = spring({ frame: frame - 8, fps, config: { damping: 13 } });
  const out = ease(interpolate(frame, [L.solutionRedeem + 26, L.solutionRedeem + 56], [0, 1], clamp));
  const slabY = 5 - 5.5 * drop + out * 0.9;
  const slabZ = out * 4.6;
  const nodesIn = interpolate(frame, [L.solutionMint - 46, L.solutionMint - 34], [0, 1], clamp);
  const ringIn = interpolate(frame, [L.solutionOrbit - 12, L.solutionOrbit + 4], [0, 1], clamp);
  const coinIn = frame >= L.solutionMint && frame < L.solutionRedeem + 22 ? 1 : 0;
  const cp = coinPos(frame);
  return (
    <group>
      {/* vault */}
      <mesh position={[0, -0.3, 0]}>
        <boxGeometry args={[3.2, 2.4, 3.2]} />
        <meshStandardMaterial color="#e3ddd2" transparent opacity={0.28} roughness={0.8} />
      </mesh>
      <lineSegments position={[0, -0.3, 0]} geometry={vaultEdges}>
        <lineBasicMaterial color={INK} />
      </lineSegments>
      <mesh position={[0, -1.52, 0]}>
        <boxGeometry args={[3.6, 0.06, 3.6]} />
        <meshStandardMaterial color={INK} />
      </mesh>
      {/* the share (1 lot = 100 shares) */}
      <group position={[0, slabY, slabZ]} rotation={[out * -0.9, 0, 0]}>
        <mesh>
          <boxGeometry args={[2.3, 0.22, 1.5]} />
          <meshStandardMaterial color="#ffffff" roughness={0.7} />
        </mesh>
        <mesh position={[0, 0.115, 0]}>
          <boxGeometry args={[2.0, 0.01, 0.08]} />
          <meshBasicMaterial color={MERAH} />
        </mesh>
      </group>
      {/* 5 custodian signers, 3 needed */}
      {Array.from({ length: 5 }, (_, i) => {
        const a = (i / 5) * Math.PI * 2 - Math.PI / 2;
        const signed = i < 3 && frame >= L.solutionMint - 30 + i * 9;
        return (
          <mesh key={i} position={[Math.cos(a) * 3.1, -1.2, Math.sin(a) * 3.1]} scale={0.32 * nodesIn + 0.0001}>
            <sphereGeometry args={[1, 24, 24]} />
            <meshStandardMaterial color={signed ? POS : "#bcb2a3"} emissive={signed ? POS : "#000"} emissiveIntensity={signed ? 0.4 : 0} />
          </mesh>
        );
      })}
      {/* 24-hour ring */}
      <group position={[0, RING_Y, 0]} scale={ringIn + 0.0001}>
        <mesh rotation={[Math.PI / 2, 0, 0]}>
          <torusGeometry args={[RING_R, 0.05, 8, 128]} />
          <meshStandardMaterial color={INK} />
        </mesh>
        {Array.from({ length: 24 }, (_, h) => {
          const a = (h / 24) * Math.PI * 2;
          return (
            <mesh key={h} position={[Math.cos(a) * RING_R, 0, Math.sin(a) * RING_R]} rotation={[0, -a, 0]}>
              <boxGeometry args={[0.12, h % 6 === 0 ? 0.6 : 0.3, 0.12]} />
              <meshStandardMaterial color={h % 6 === 0 ? MERAH : INK} />
            </mesh>
          );
        })}
      </group>
      {coinIn ? <Coin position={cp} rotation={[Math.PI / 2, frame * 0.08, 0]} scale={0.85} /> : null}
    </group>
  );
};

export const Solution: React.FC = () => {
  const frame = useCurrentFrame();
  const { vertical, width, height } = useLayout();
  const t = frame / 300;
  const ang = -0.35 + 0.6 * t;
  const cam: Cam = vertical
    ? { position: [Math.sin(ang) * 16, 7.5, Math.cos(ang) * 16], target: [0, 0.6, 0], fov: 46 }
    : { position: [Math.sin(ang) * 14, 6.5, Math.cos(ang) * 14], target: [0, 0.5, 0], fov: 42 };
  const fade = (a: number, b: number) => interpolate(frame, [a, a + 8, b - 8, b], [0, 1, 1, 0], clamp);
  const [sx, sy] = project([0, -0.3 + 1.6, 0], cam, width, height);
  const cp = coinPos(frame);
  const [kx, ky] = project([cp[0], cp[1] + 1.2, cp[2]], cam, width, height);
  const out = ease(interpolate(frame, [L.solutionRedeem + 26, L.solutionRedeem + 56], [0, 1], clamp));
  const [rx, ry] = project([0, 0.6 + out * 0.9 + 0.9, out * 4.6], cam, width, height);
  const big = vertical ? 66 : 64;
  return (
    <AbsoluteFill>
      <Stage cam={cam} background="#fbfaf7">
        <Lights warm />
        <Scene />
      </Stage>
      <Tag x={sx} y={sy} text="BBCA · 1 lot = 100 shares · in custody" opacity={fade(L.solutionVault, L.solutionMint - 10)} />
      <Tag x={kx} y={ky} text="1 BBCAP" opacity={fade(L.solutionMint + 20, L.solutionRedeem)} tone="merah" />
      <Tag x={rx} y={ry} text="Redeemed · real BBCA shares" opacity={fade(L.solutionRedeem + 50, 300)} />
      <Copy from={4} to={L.solutionMint} eyebrow="PulsarFi" lead="Shares bought on IDX," accent="held in custody." size={big} />
      <Copy from={L.solutionMint} to={L.solutionOrbit} eyebrow="Mint" lead="Minted 1:1 on Arbitrum." accent="3 of 5 custodians sign." size={big} />
      <Copy from={L.solutionOrbit} to={L.solutionRedeem} eyebrow="Trade" lead="Tradable any hour." accent="Settles in seconds." size={big} />
      <Copy from={L.solutionRedeem} eyebrow="Redeem" lead="No yield promised. One promise:" accent="every token is backed by real shares — and redeemable for them." size={vertical ? 56 : 54} />
    </AbsoluteFill>
  );
};

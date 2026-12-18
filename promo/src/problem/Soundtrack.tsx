import React from "react";
import { Audio, Sequence, interpolate, staticFile } from "remotion";
import TL from "./timeline.json";

// Cue sheet for "The Problem" (docs/plans/promo-video-problem-three.md §3.3). Audio from scripts/make_audio.py --video problem.
type Sfx = "type" | "flap" | "whoosh" | "pop" | "click" | "success" | "impact";
type Cue = { sfx: Sfx; frame: number; volume?: number };

const S = Object.fromEntries(Object.entries(TL.scenes).map(([k, v]) => [k, v.from])) as Record<keyof typeof TL.scenes, number>;
const L = TL.local;
const at = (scene: keyof typeof TL.scenes, f: number) => S[scene] + f;
const range = (a: number, b: number, step = 1) => Array.from({ length: Math.floor((b - a) / step) + 1 }, (_, i) => a + i * step);

export const CUES: Cue[] = [
  // Week: blocks settle, open hours rise, counter ticks
  ...range(6, 40, 4).map((f) => ({ sfx: "flap" as const, frame: at("week", f), volume: 0.25 })),
  { sfx: "pop", frame: at("week", 62), volume: 0.5 },
  ...range(L.weekCountStart, L.weekCountEnd, 3).map((f, i) => ({ sfx: "type" as const, frame: at("week", f), volume: 0.3 + (i / 18) * 0.25 })),
  { sfx: "click", frame: at("week", L.weekCountEnd), volume: 0.7 },
  // Scene cuts
  ...(["news", "locked", "solution", "end"] as const).map((k) => ({ sfx: "whoosh" as const, frame: S[k] - 2, volume: 0.5 })),
  // News: pulse, gap-down to ARB
  { sfx: "pop", frame: at("news", L.newsPulse), volume: 0.6 },
  { sfx: "whoosh", frame: at("news", L.newsPulse + 2), volume: 0.35 },
  { sfx: "impact", frame: at("news", L.newsGap), volume: 0.75 },
  // Locked: gate closes, padlock clank
  { sfx: "flap", frame: at("locked", 16), volume: 0.6 },
  { sfx: "flap", frame: at("locked", 22), volume: 0.6 },
  { sfx: "click", frame: at("locked", L.lockedClank), volume: 0.9 },
  // Solution: share drops in, signers, mint, orbit, redeem
  { sfx: "pop", frame: at("solution", 22), volume: 0.55 },
  ...[0, 9, 18].map((d) => ({ sfx: "flap" as const, frame: at("solution", L.solutionMint - 30 + d), volume: 0.55 })),
  { sfx: "success", frame: at("solution", L.solutionMint), volume: 0.8 },
  { sfx: "whoosh", frame: at("solution", L.solutionOrbit), volume: 0.5 },
  { sfx: "click", frame: at("solution", L.solutionRedeem), volume: 0.85 },
  { sfx: "pop", frame: at("solution", L.solutionRedeem + 40), volume: 0.55 },
  // End: logo hit, URL typed at floor((f-24)/1.1)
  { sfx: "impact", frame: at("end", L.endLogo), volume: 0.85 },
  ...range(24, 48, 2).map((f) => ({ sfx: "type" as const, frame: at("end", f), volume: 0.4 })),
];

const DUCK_AT = CUES.filter((c) => c.sfx === "click" || c.sfx === "success" || c.sfx === "impact").map((c) => c.frame);
const bgmVolume = (f: number) => 0.5 * DUCK_AT.reduce((m, d) => Math.min(m, interpolate(Math.abs(f - d - 3), [0, 9], [0.63, 1], { extrapolateLeft: "clamp", extrapolateRight: "clamp" })), 1);
const fileFor = (c: Cue, i: number) => (c.sfx === "type" ? `audio/sfx/type${(i % 3) + 1}.wav` : `audio/sfx/${c.sfx}.wav`);

export const ProblemSoundtrack: React.FC = () => (
  <>
    <Audio src={staticFile("audio/problem/bgm.wav")} volume={bgmVolume} />
    {CUES.map((c, i) => (
      <Sequence key={`${c.sfx}-${c.frame}-${i}`} from={c.frame} durationInFrames={c.sfx === "impact" ? 72 : c.sfx === "success" ? 30 : 15} layout="none">
        <Audio src={staticFile(fileFor(c, i))} volume={c.volume ?? 0.6} />
      </Sequence>
    ))}
  </>
);

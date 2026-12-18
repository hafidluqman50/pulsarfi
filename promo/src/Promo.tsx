import React from "react";
import { AbsoluteFill, Sequence } from "remotion";
import { color } from "./theme";
import "./ui/app.css";
import { Soundtrack } from "./Soundtrack";
import { Hero } from "./scenes/Hero";
import { Board } from "./scenes/Board";
import { Custodian } from "./scenes/Custodian";
import { Reserve } from "./scenes/Reserve";
import { Swap } from "./scenes/Swap";
import { Quasar } from "./scenes/Quasar";
import { Redeem } from "./scenes/Redeem";
import { EndCard } from "./scenes/EndCard";
import TL from "./timeline.json";

// Scene order and frames come from src/timeline.json (docs/plans/promo-video-remotion.md §3.1).
const COMPONENTS: Record<keyof typeof TL.scenes, React.FC> = {
  hero: Hero, board: Board, custodian: Custodian, reserve: Reserve, swap: Swap, quasar: Quasar, redeem: Redeem, end: EndCard,
};

export const PROMO_DURATION = TL.duration;

export const Promo: React.FC = () => (
  <AbsoluteFill
    style={{
      background: color.canvas,
      backgroundImage: `linear-gradient(${color.hairline}66 1px, transparent 1px), linear-gradient(90deg, ${color.hairline}66 1px, transparent 1px)`,
      backgroundSize: "60px 60px",
    }}
  >
    {(Object.keys(TL.scenes) as (keyof typeof TL.scenes)[]).map((id) => {
      const C = COMPONENTS[id];
      const s = TL.scenes[id];
      return (
        <Sequence key={id} from={s.from} durationInFrames={s.duration} name={id}>
          <C />
        </Sequence>
      );
    })}
    <Soundtrack />
  </AbsoluteFill>
);

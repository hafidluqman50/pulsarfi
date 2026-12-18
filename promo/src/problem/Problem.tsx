import React from "react";
import { AbsoluteFill, Sequence } from "remotion";
import "../ui/app.css";
import { Week } from "./scenes/Week";
import { News } from "./scenes/News";
import { Locked } from "./scenes/Locked";
import { Solution } from "./scenes/Solution";
import { End } from "./scenes/End";
import { ProblemSoundtrack } from "./Soundtrack";
import TL from "./timeline.json";

const COMPONENTS: Record<keyof typeof TL.scenes, React.FC> = { week: Week, news: News, locked: Locked, solution: Solution, end: End };

export const PROBLEM_DURATION = TL.duration;

// "The Problem" promo (docs/plans/promo-video-problem-three.md).
export const Problem: React.FC = () => (
  <AbsoluteFill style={{ background: "#16110e" }}>
    {(Object.keys(TL.scenes) as (keyof typeof TL.scenes)[]).map((id) => {
      const C = COMPONENTS[id];
      const s = TL.scenes[id];
      return (
        <Sequence key={id} from={s.from} durationInFrames={s.duration} name={id}>
          <C />
        </Sequence>
      );
    })}
    <ProblemSoundtrack />
  </AbsoluteFill>
);

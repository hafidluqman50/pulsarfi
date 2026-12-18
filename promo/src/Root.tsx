import React from "react";
import { Composition } from "remotion";
import { Promo, PROMO_DURATION } from "./Promo";
import { Problem, PROBLEM_DURATION } from "./problem/Problem";

export const RemotionRoot: React.FC = () => (
  <>
    <Composition id="PromoVertical" component={Promo} durationInFrames={PROMO_DURATION} fps={30} width={1080} height={1920} />
    <Composition id="PromoLandscape" component={Promo} durationInFrames={PROMO_DURATION} fps={30} width={1920} height={1080} />
    <Composition id="ProblemVertical" component={Problem} durationInFrames={PROBLEM_DURATION} fps={30} width={1080} height={1920} />
    <Composition id="ProblemLandscape" component={Problem} durationInFrames={PROBLEM_DURATION} fps={30} width={1920} height={1080} />
  </>
);

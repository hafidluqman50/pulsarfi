import React from "react";
import { interpolate, useCurrentFrame } from "remotion";
import { useLayout } from "../theme";
import { SceneFrame } from "../components/SceneFrame";
import { UiStage } from "../components/UiStage";
import { Caption } from "../components/Caption";
import { ProofOfReserve } from "../ui/ProofOfReserve";

// Scene 4: ProofOfReserve card — custody and pStock supply bars rise to the same height (pegged).
export const Reserve: React.FC = () => {
  const frame = useCurrentFrame();
  const { vertical } = useLayout();
  const grow = (start: number) => {
    const p = interpolate(frame, [start, start + 34], [0, 1], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });
    return 130 * (1 - Math.pow(1 - p, 3));
  };
  const count = (start: number) => Math.round(50500 * interpolate(frame, [start, start + 34], [0, 1], { extrapolateLeft: "clamp", extrapolateRight: "clamp" }));
  return (
    <SceneFrame caption={<Caption eyebrow="Proof of reserve" lead="Every token backed." accent="Custody vs supply, side by side." delay={4} size={vertical ? 74 : 70} />}>
      <UiStage zoom={vertical ? 2.0 : 1.6} enter={6}>
        <ProofOfReserve custody={grow(16)} supply={grow(26)} custodyLabel={count(16).toLocaleString("en-US")} supplyLabel={count(26).toLocaleString("en-US")} attested="2 min ago" />
      </UiStage>
    </SceneFrame>
  );
};

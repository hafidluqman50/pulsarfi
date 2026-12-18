import React from "react";
import { useLayout } from "../theme";
import { SceneFrame } from "../components/SceneFrame";
import { UiStage } from "../components/UiStage";
import { Caption } from "../components/Caption";
import { useProgress } from "../components/motion";
import { Board as BoardUi } from "../ui/Board";
import { BOARD } from "./data";
import { useCurrentFrame, interpolate } from "remotion";

// Scene 2: the Markets board (StocksListView) flipping in after IDX trading hours.
export const Board: React.FC = () => {
  const frame = useCurrentFrame();
  const { vertical } = useLayout();
  const spark = useProgress(70, 110);
  const visible = (i: number) => interpolate(frame, [20 + i * 8, 28 + i * 8], [0, 1], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });
  return (
    <SceneFrame
      gap={vertical ? 70 : 60}
      caption={<Caption eyebrow="Markets · 24/7" lead="IDX stocks, tokenized 1:1." accent="Live after the bell." delay={4} size={vertical ? 80 : 66} />}
    >
      <UiStage zoom={vertical ? 1.7 : 1.2} enter={8} style={{ width: vertical ? 530 : 900 }}>
        <BoardUi stocks={BOARD} clock="22:14:05" rowStart={(i) => 22 + i * 8} visible={visible} spark={spark} compact={vertical} />
      </UiStage>
    </SceneFrame>
  );
};

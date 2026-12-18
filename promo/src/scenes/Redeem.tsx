import React from "react";
import { useCurrentFrame } from "remotion";
import { useLayout } from "../theme";
import { SceneFrame } from "../components/SceneFrame";
import { UiStage } from "../components/UiStage";
import { Caption } from "../components/Caption";
import { useProgress } from "../components/motion";
import { RedeemModal } from "../ui/RedeemModal";
import { BBCAP_LOT, RECEIVE, fmtIDRX, fmtNum } from "./data";

// Scene 5: the real Redeem modal — tokens back to IDX shares via KSEI, KYC first.
export const Redeem: React.FC = () => {
  const frame = useCurrentFrame();
  const { vertical } = useLayout();
  const amt = fmtNum(RECEIVE, 4);
  const typed = amt.slice(0, Math.max(0, Math.floor((frame - 26) / 2)));
  const summary = useProgress(42, 56);
  return (
    <SceneFrame caption={<Caption eyebrow="Redeem · KYC gateway" lead="Want the real shares back?" accent="Redeem through KSEI." delay={4} size={vertical ? 76 : 74} />}>
      <UiStage zoom={vertical ? 1.95 : 1.5} enter={6}>
        <RedeemModal ticker="BBCAP" balance={amt} amount={typed} estValue={fmtIDRX(RECEIVE * BBCAP_LOT)} showSummary={summary} pressed={frame >= 92 && frame < 96 ? 1 : 0} />
      </UiStage>
    </SceneFrame>
  );
};

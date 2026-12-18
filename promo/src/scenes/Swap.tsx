import React from "react";
import { interpolate, useCurrentFrame } from "remotion";
import { useLayout } from "../theme";
import { SceneFrame } from "../components/SceneFrame";
import { UiStage } from "../components/UiStage";
import { Caption } from "../components/Caption";
import { useIn } from "../components/motion";
import { SwapCard, Toast } from "../ui/SwapCard";
import TL from "../timeline.json";
import { PAY, RECEIVE, SWAP_BASE, fmtIDRX, fmtNum, swapDetails } from "./data";

// Scene 3: the real swap card — type an amount, quote fills, Execute Swap, success toast.
export const Swap: React.FC = () => {
  const frame = useCurrentFrame();
  const { vertical } = useLayout();
  const typed = "1000000".slice(0, Math.max(0, Math.floor((frame - 18) / 3)));
  const filled = frame >= 42;
  const details = interpolate(frame, [52, 70], [0, 1], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });
  const EXEC = TL.local.swapExecute;
  const OK = TL.local.swapSuccess;
  const press = frame >= EXEC && frame < EXEC + 4 ? 1 : 0;
  const busy = frame >= EXEC + 2 && frame < OK;
  const done = frame >= OK;
  const toast = useIn(OK);
  const cta = done ? "Execute Swap" : busy ? "Executing…" : "Execute Swap";
  return (
    <SceneFrame caption={<Caption eyebrow="Swap · Uniswap V4" lead="Settle in seconds," accent="not days." delay={4} />}>
      <UiStage zoom={vertical ? 1.8 : 1.42} enter={6}>
        <SwapCard
          {...SWAP_BASE}
          payAmount={done ? "" : typed}
          receiveAmount={!done && filled ? RECEIVE.toFixed(4) : ""}
          receiveBalance={done ? fmtNum(RECEIVE, 4) : "0"}
          payBalance={done ? "1,500,000" : SWAP_BASE.payBalance}
          approx={fmtIDRX(!done && filled ? PAY : 0)}
          details={swapDetails()}
          detailsOpen={done ? 1 : details}
          cta={cta}
          busy={busy}
          pressed={press}
          footnote={!done && filled}
        />
        <div style={{ position: "absolute", left: "50%", bottom: -30, transform: `translate(-50%, ${(1 - toast) * 40}px)`, opacity: toast }}>
          <Toast title="Swap executed" description="Tx 0x7a3f91c2...e41b9d" />
        </div>
      </UiStage>
    </SceneFrame>
  );
};

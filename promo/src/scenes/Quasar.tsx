import React from "react";
import { interpolate, useCurrentFrame } from "remotion";
import { useLayout } from "../theme";
import { SceneFrame } from "../components/SceneFrame";
import { UiStage } from "../components/UiStage";
import { Caption } from "../components/Caption";
import { ArmPanel, PlanCard, QuasarBubble, QuasarShell, UserBubble, type PlanRow } from "../ui/Quasar";

const PROMPT = "Buy BBRIP with 500,000 IDRX at market";
const REPLY = "A scalp buy of BBRIP, capped at 500,000 IDRX. Here is the plan — nothing moves until you arm it.";

// Scene 4: Quasar panel — prompt, plan card (Quasar → Nova → Comet), arm panel with the budget cap.
export const Quasar: React.FC = () => {
  const frame = useCurrentFrame();
  const { vertical } = useLayout();
  const typedDraft = frame < 34 ? PROMPT.slice(0, Math.max(0, Math.floor((frame - 4) * 1.4))) : "";
  const sent = frame >= 34;
  const reply = frame >= 48;
  const status = (start: number): PlanRow["status"] => (frame >= start + 12 ? "DONE" : "RUNNING");
  const rows: PlanRow[] = [
    { n: 1, label: "Read instruction & horizon", agent: "Quasar", status: status(62) },
    { n: 2, label: "Live price & sizing check", agent: "Nova", status: status(72) },
    { n: 3, label: "Spot swap on Uniswap V4", agent: "Comet", status: frame >= 94 ? "PENDING" : "RUNNING" },
  ];
  const visibleRows = frame < 62 ? 0 : frame < 72 ? 1 : frame < 82 ? 2 : 3;
  const showArm = frame >= 96;
  const scroll = interpolate(frame, [104, 140], [0, 1], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });
  const ease = 1 - Math.pow(1 - scroll, 3);
  const panelH = vertical ? 560 : 640;
  const scrollPx = ease * (vertical ? 540 : 470);
  return (
    <SceneFrame caption={<Caption eyebrow="Quasar · in-app agent" lead="Quasar plans. You arm it." accent="Comet trades inside your cap." delay={4} size={vertical ? 70 : 60} />}>
      <UiStage zoom={vertical ? 1.95 : 1.42} enter={4}>
        <QuasarShell height={panelH} draft={typedDraft}>
          <div style={{ padding: "16px 14px", display: "flex", flexDirection: "column", gap: 14, transform: `translateY(${-scrollPx}px)` }}>
            {sent && <UserBubble text={PROMPT} />}
            {reply && <QuasarBubble text={REPLY} />}
            {visibleRows > 0 && (
              <PlanCard taskId={128} rows={rows} visibleRows={visibleRows}>
                {showArm ? <ArmPanel budget="500,000" activePreset="500 Rb" acknowledged={frame >= 150} pressed={frame >= 168 && frame < 172 ? 1 : 0} /> : null}
              </PlanCard>
            )}
          </div>
        </QuasarShell>
      </UiStage>
    </SceneFrame>
  );
};

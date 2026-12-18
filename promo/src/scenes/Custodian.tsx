import React from "react";
import { AbsoluteFill, interpolate, useCurrentFrame, useVideoConfig } from "remotion";
import { useLayout } from "../theme";
import { UiStage } from "../components/UiStage";
import { Caption } from "../components/Caption";
import { useIn } from "../components/motion";
import { AttestorsModal, CustodianHeader, MintOrderForm, OpsTerminal, QueueAction, type Attestor, type LogLine } from "../ui/Custodian";
import { Toast } from "../ui/SwapCard";
import { BBCAP_LOT } from "./data";
import TL from "../timeline.json";

const PRESS = TL.local.custodianPipelinePress; // 70
const EXECUTE = TL.local.custodianExecuteMint; // 228
const PHASE_B = 140;
const LOTS = "500";
const NOTIONAL = `Rp ${(BBCAP_LOT * 500).toLocaleString("id-ID")}`;

// Log lines exactly as useMintPipeline() appends them (hashes illustrative).
const LOG: (LogLine & { at: number })[] = [
  { at: 0, ts: "22:31:02.118", level: "INFO", text: "[ready] awaiting operator command…" },
  { at: PRESS + 6, ts: "22:31:07.412", level: "INFO", text: "[bridge] attestation 0x5c1e04b7…e19a03 · dest=liquidity_pool" },
  { at: PRESS + 20, ts: "22:31:08.957", level: "OK", text: "[evm] requestMint() → tx 0x8f2d4b61…77c1e0 submitted" },
  { at: PRESS + 34, ts: "22:31:11.304", level: "INFO", text: "[backend] mint proposal recorded · proposal=42" },
  { at: PRESS + 42, ts: "22:31:11.310", level: "INFO", text: "[multisig] proposal created · awaiting 2 more custodian approvals (threshold 3/5)" },
];
const ATTESTORS: (Attestor & { at: number })[] = [
  { at: 0, name: "Custodian 01 · requester", wallet: "0x4a1F…9c2E", age: "2 min" },
  { at: 162, name: "Custodian 02", wallet: "0x7bD3…01aF", age: "48s ago" },
  { at: 188, name: "Custodian 03", wallet: "0xE09c…5B7d", age: "12s ago" },
];

// Scene 3: custodian console — mint order on IDX, ops terminal, 3/5 multisig, Execute Mint.
export const Custodian: React.FC = () => {
  const frame = useCurrentFrame();
  const { durationInFrames } = useVideoConfig();
  const { vertical, padTop, padBottom, padX } = useLayout();
  const fadeIn = interpolate(frame, [0, 6], [0, 1], { extrapolateRight: "clamp" });
  const fadeOut = interpolate(frame, [durationInFrames - 8, durationInFrames], [1, 0], { extrapolateLeft: "clamp" });
  const aOut = interpolate(frame, [PHASE_B - 10, PHASE_B], [1, 0], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });
  const bIn = useIn(PHASE_B - 8, 16);

  const quantity = LOTS.slice(0, Math.max(0, Math.floor((frame - 18) / 4)));
  const busy = frame >= PRESS + 2 && frame < PRESS + 46;
  const lines = LOG.filter((l) => frame >= l.at);
  const toastA = useIn(PRESS + 46);
  const attestors = ATTESTORS.filter((a) => frame >= a.at);
  const executed = frame >= EXECUTE + 4;
  const toastB = useIn(EXECUTE + 8);

  const caption = (
    <Caption eyebrow="Custodian · Mint" lead="Shares bought on IDX." accent="Minted 1:1 by a 3/5 multisig." delay={4} size={vertical ? 66 : 64} />
  );

  return (
    <AbsoluteFill style={{ opacity: Math.min(fadeIn, fadeOut), padding: `${padTop}px ${padX}px ${padBottom}px`, display: "flex", flexDirection: vertical ? "column" : "row", alignItems: "center", justifyContent: "center", gap: vertical ? 50 : 70 }}>
      <div style={{ flex: "none" }}>{caption}</div>
      <div style={{ position: "relative", flex: "none", display: "grid" }}>
        {/* Phase A: order form + ops terminal */}
        <div style={{ gridArea: "1 / 1", opacity: aOut, display: frame >= PHASE_B + 2 ? "none" : "block" }}>
          <UiStage zoom={vertical ? 1.72 : 1.16} enter={6}>
            {!vertical && <div style={{ marginBottom: 22 }}><CustodianHeader /></div>}
            <div style={{ display: "flex", flexDirection: vertical ? "column" : "row", gap: vertical ? 18 : 28, alignItems: "stretch" }}>
              <MintOrderForm width={vertical ? 520 : 420} quantity={quantity} preview={quantity === LOTS} notional={NOTIONAL} output={`500 BBCAP`} busy={busy} pressed={frame >= PRESS && frame < PRESS + 4 ? 1 : 0} />
              <OpsTerminal width={vertical ? 520 : 470} height={vertical ? 196 : 470} lines={vertical ? lines.slice(-4) : lines} cursor={busy} />
            </div>
            <div style={{ position: "absolute", zIndex: 5, left: "50%", bottom: -24, transform: `translate(-50%, ${(1 - toastA) * 30}px)`, opacity: toastA }}>
              <Toast title="Mint proposal submitted" description="Proposal #42 recorded · 2 more approvals needed" width={380} />
            </div>
          </UiStage>
        </div>
        {/* Phase B: multisig attestors → Execute Mint */}
        {frame >= PHASE_B - 8 && (
          <div style={{ gridArea: "1 / 1", alignSelf: "center", justifySelf: "center", opacity: bIn, transform: `translateY(${(1 - bIn) * 24}px)` }}>
            <UiStage zoom={vertical ? 1.9 : 1.45}>
              <AttestorsModal reqId={42} ticker="BBCAP" attestors={attestors}>
                <QueueAction approvals={attestors.length} executed={executed} pressed={frame >= EXECUTE && frame < EXECUTE + 4 ? 1 : 0} />
              </AttestorsModal>
              <div style={{ position: "absolute", zIndex: 5, left: "50%", bottom: -82, transform: `translate(-50%, ${(1 - toastB) * 30}px)`, opacity: toastB }}>
                <Toast title="Mint executed" description="0x3b9e71a0…c8d41c · tokens minted" width={340} />
              </div>
            </UiStage>
          </div>
        )}
      </div>
    </AbsoluteFill>
  );
};

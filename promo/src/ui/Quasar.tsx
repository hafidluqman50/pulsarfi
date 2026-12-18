import React from "react";
import { Pulsar } from "./Pulsar";

// Ports of frontend/components/agent/{QuasarPanel,ChatThread,PlanCard,ArmPanel}.tsx.
// Labels are DEFAULT_CARD_CONTRACT (cardContract.ts) English defaults; in the app they are LLM-generated per user language.

const stackShadow = "0 5px 0 -2px #fbfaf7, 0 6px 0 -2px #e3ddd2, 0 11px 0 -4px #fbfaf7, 0 12px 0 -4px #e3ddd2, 0 20px 24px -14px rgba(22,17,14,.3)";

export const QuasarShell: React.FC<{ width?: number; height: number; draft: string; children: React.ReactNode }> = ({ width = 452, height, draft, children }) => (
  <div style={{ position: "relative", width, height }}>
    <div style={{ position: "absolute", inset: 0, background: "#efebe3", border: "1px solid var(--hairline-strong)", transform: "translate(10px,10px) rotate(1.2deg)" }} />
    <div style={{ position: "absolute", inset: 0, background: "var(--canvas-soft)", border: "1px solid var(--hairline-strong)", transform: "translate(5px,5px) rotate(.5deg)" }} />
    <div style={{ position: "absolute", inset: 0, display: "flex", flexDirection: "column", background: "var(--canvas)", border: "1px solid var(--ink)", boxShadow: "0 30px 50px -20px rgba(22,17,14,.45)" }}>
      <div style={{ background: "var(--ink)", color: "var(--canvas)", padding: "11px 12px", display: "flex", alignItems: "center", gap: 9, flex: "none" }}>
        <Pulsar />
        <span style={{ fontFamily: "var(--font-display)", fontSize: 17, letterSpacing: "-.01em" }}>Quasar</span>
        <span style={{ marginLeft: "auto", border: "1px solid var(--ink-line)", color: "var(--canvas)", font: "500 11px/1 var(--font-mono)", padding: "7px 9px" }}>+ new chat</span>
        <span style={{ border: "1px solid var(--ink-line)", color: "var(--canvas)", font: "500 11px/1 var(--font-mono)", padding: "7px 9px" }}>menu</span>
        <span style={{ border: "1px solid var(--ink-line)", color: "var(--canvas)", font: "400 14px/1 var(--font-sans)", padding: "5px 9px" }}>−</span>
      </div>
      <div style={{ flex: 1, overflow: "hidden", position: "relative" }}>{children}</div>
      <div style={{ flex: "none", borderTop: "1px solid var(--ink)", background: "var(--putih)", padding: 10 }}>
        <div style={{ display: "flex", alignItems: "stretch", gap: 8 }}>
          <div style={{ flex: 1, border: "1px solid var(--hairline-strong)", background: "var(--canvas)", padding: "10px 12px", font: "400 13.5px/1.5 var(--font-sans)", color: draft ? "var(--ink)" : "#9a9088", height: 62 }}>
            {draft || "Ask or instruct Quasar…"}
          </div>
          <span style={{ background: "var(--ink)", color: "var(--putih)", font: "600 12px/1 var(--font-sans)", letterSpacing: ".06em", padding: "0 16px", display: "flex", alignItems: "center", opacity: draft ? 1 : 0.5 }}>Send</span>
        </div>
        <div style={{ fontFamily: "var(--font-mono)", fontSize: 10, color: "var(--ticker)", marginTop: 7 }}>only this box is treated as a command</div>
      </div>
    </div>
  </div>
);

export const UserBubble: React.FC<{ text: string }> = ({ text }) => (
  <div style={{ alignSelf: "flex-end", maxWidth: "84%", background: "var(--ink)", color: "var(--canvas)", padding: "10px 12px", boxShadow: "0 4px 0 -2px #fbfaf7, 0 5px 0 -2px #4a423d" }}>
    <div style={{ fontSize: 13.5, lineHeight: 1.5 }}>{text}</div>
  </div>
);

export const QuasarBubble: React.FC<{ text: string }> = ({ text }) => (
  <div style={{ maxWidth: "92%" }}>
    <div style={{ font: "600 10px/1 var(--font-sans)", letterSpacing: ".14em", textTransform: "uppercase", color: "var(--merah)", marginBottom: 5 }}>Quasar</div>
    <div style={{ fontFamily: "var(--font-display)", fontSize: 14.5, lineHeight: 1.5, color: "var(--ink-soft)", border: "1px solid var(--hairline)", borderLeft: "3px solid var(--merah)", background: "var(--putih)", padding: "13px 15px", boxShadow: "0 5px 0 -2px #fbfaf7, 0 6px 0 -2px #e3ddd2, 0 18px 22px -14px rgba(22,17,14,.25)" }}>
      {text}
    </div>
  </div>
);

export type PlanRow = { n: number; label: string; agent: "Quasar" | "Nova" | "Comet"; status: "DONE" | "RUNNING" | "PENDING" };
const statusColor = (s: PlanRow["status"]) => (s === "DONE" ? "var(--positive)" : s === "RUNNING" ? "var(--warn)" : "var(--ticker)");

export const PlanCard: React.FC<{ taskId: number; rows: PlanRow[]; visibleRows: number; children?: React.ReactNode }> = ({ taskId, rows, visibleRows, children }) => (
  <div style={{ border: "1px solid var(--ink)", background: "var(--putih)", boxShadow: stackShadow }}>
    <div style={{ background: "var(--ink)", color: "var(--canvas)", padding: "10px 13px", display: "flex", alignItems: "center", gap: 9 }}>
      <span style={{ font: "700 10px/1 var(--font-sans)", letterSpacing: ".14em", textTransform: "uppercase" }}>Task T-{taskId}</span>
      <span style={{ fontFamily: "var(--font-mono)", fontSize: 11, color: "var(--hairline-strong)" }}>{rows.length} sub task</span>
    </div>
    <div style={{ borderBottom: "1px solid var(--hairline)", padding: "10px 13px", fontSize: 11.5, color: "var(--body)", lineHeight: 1.5 }}>
      This entire card is one Task. Each numbered row is a Sub Task: a single step executed by an agent with its own reasoning and verification hash. Expand a row to inspect output details.
    </div>
    {rows.slice(0, visibleRows).map((r) => (
      <div key={r.n} style={{ borderBottom: "1px solid var(--hairline)", padding: "11px 13px" }}>
        <span style={{ display: "flex", alignItems: "baseline", gap: 9 }}>
          <span style={{ fontFamily: "var(--font-mono)", fontSize: 11, color: "var(--ticker)" }}>{String(r.n).padStart(2, "0")}</span>
          <span style={{ fontSize: 14, fontWeight: 600, lineHeight: 1.3, flex: 1 }}>{r.label}</span>
          <span style={{ marginLeft: "auto", display: "flex", alignItems: "center", gap: 7 }}>
            <span style={{ fontFamily: "var(--font-mono)", fontSize: 10.5, color: "var(--ticker)" }}>{r.agent}</span>
            <span style={{ font: "600 9px/1.3 var(--font-sans)", letterSpacing: ".1em", textTransform: "uppercase", color: statusColor(r.status), border: `1px solid ${statusColor(r.status)}`, padding: "3px 4px" }}>{r.status}</span>
          </span>
        </span>
      </div>
    ))}
    {children && <div style={{ borderTop: "1px solid var(--ink)" }}>{children}</div>}
  </div>
);

const STEPS = [
  { n: "01", call: "createTask + grantTradePermission", detail: "Records Task hash commitment on-chain, signed by Quasar operator." },
  { n: "02", call: "approve(IDRX)", detail: "Your wallet approves the allowance limit pulled by the contract upon execution." },
  { n: "03", call: "comet.executeTrade", detail: "Comet analyzes live spot price and executes swap on Uniswap V4." },
];
const PRESETS = ["100 Rb", "500 Rb", "1 Jt", "5 Jt", "10 Jt", "20 Jt"];

export const ArmPanel: React.FC<{ budget: string; activePreset: string; acknowledged: boolean; pressed: number }> = ({ budget, activePreset, acknowledged, pressed }) => (
  <div style={{ background: "var(--putih)" }}>
    <div style={{ background: "var(--ink)", color: "var(--canvas)", padding: "11px 13px", display: "flex", alignItems: "baseline", gap: 9, flexWrap: "wrap" }}>
      <span style={{ font: "700 10px/1 var(--font-sans)", letterSpacing: ".14em", textTransform: "uppercase" }}>Confirm and Arm Transaction</span>
      <span style={{ fontSize: 9.5, fontFamily: "var(--font-mono)", background: "var(--canvas)", color: "var(--ink)", padding: "2px 6px", letterSpacing: ".05em", textTransform: "uppercase", fontWeight: 600 }}>SCALP SPOT SWAP</span>
    </div>
    <div style={{ padding: 13, borderBottom: "1px solid var(--hairline)", fontSize: 13, lineHeight: 1.55, color: "var(--ink-soft)" }}>
      Your IDRX tokens never leave your wallet. You are granting an allowance limit that the smart contract pulls upon execution, strictly capped, and revokable at any time.
    </div>
    <div style={{ padding: "12px 13px", borderBottom: "1px solid var(--hairline)" }}>
      <div style={{ font: "700 9.5px/1 var(--font-sans)", letterSpacing: ".14em", textTransform: "uppercase", color: "var(--ticker)", marginBottom: 6 }}>Maximum Budget Cap (IDRX)</div>
      <div style={{ display: "flex", flexDirection: "column", gap: 7 }}>
        <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
          <span style={{ border: "1px solid var(--hairline-strong)", background: "var(--canvas)", color: "var(--ink)", font: "600 13px/1.3 var(--font-mono)", padding: "7px 10px", width: 180 }}>{budget}</span>
          <span style={{ fontFamily: "var(--font-mono)", fontSize: 12, color: "var(--body)" }}>IDRX</span>
        </div>
        <div style={{ fontSize: 11.5, fontFamily: "var(--font-mono)", color: "var(--positive)", background: "var(--canvas-soft)", border: "1px solid var(--hairline)", padding: "4px 8px", alignSelf: "flex-start" }}>✓ {budget} IDRX</div>
        <div style={{ display: "flex", flexWrap: "wrap", gap: 4, marginTop: 2 }}>
          <span style={{ fontSize: 9.5, color: "var(--ticker)", alignSelf: "center", marginRight: 2, textTransform: "uppercase", letterSpacing: ".08em" }}>Quick Presets:</span>
          {PRESETS.map((p) => (
            <span key={p} style={{ border: `1px solid ${p === activePreset ? "var(--ink)" : "var(--hairline-strong)"}`, background: p === activePreset ? "var(--ink)" : "transparent", color: p === activePreset ? "var(--canvas)" : "var(--body)", font: "500 10.5px/1 var(--font-mono)", padding: "4px 7px" }}>{p}</span>
          ))}
        </div>
      </div>
    </div>
    {STEPS.map((cs) => (
      <div key={cs.n} style={{ borderBottom: "1px solid var(--hairline)", padding: "12px 13px", display: "flex", gap: 11, alignItems: "baseline" }}>
        <span style={{ fontFamily: "var(--font-mono)", fontSize: 11, color: "var(--merah)" }}>{cs.n}</span>
        <span style={{ flex: 1 }}>
          <span style={{ display: "block", fontSize: 13, fontWeight: 600, lineHeight: 1.35 }}>{cs.call}</span>
          <span style={{ display: "block", fontSize: 11.5, color: "var(--body)", lineHeight: 1.45, marginTop: 3 }}>{cs.detail}</span>
        </span>
      </div>
    ))}
    <div style={{ padding: 13 }}>
      <div style={{ display: "flex", gap: 10, alignItems: "flex-start" }}>
        <span style={{ width: 15, height: 15, marginTop: 2, flex: "none", border: `1px solid ${acknowledged ? "var(--merah)" : "#767676"}`, background: acknowledged ? "var(--merah)" : "#fff", color: "#fff", fontSize: 11, display: "grid", placeItems: "center", borderRadius: 2 }}>{acknowledged ? "✓" : ""}</span>
        <span style={{ fontSize: 12.5, lineHeight: 1.5, color: "var(--ink-soft)" }}>
          I understand this is the only confirmation requested. Once armed, Comet acts within this limit autonomously until I cancel this Task — and I retain full control at all times.
        </span>
      </div>
      <div style={{ width: "100%", background: acknowledged ? "var(--merah)" : "var(--hairline)", color: acknowledged ? "var(--putih)" : "var(--body)", border: acknowledged ? 0 : "1px solid var(--hairline-strong)", font: "600 13.5px/1.35 var(--font-sans)", padding: 14, marginTop: 12, boxShadow: acknowledged ? "0 4px 0 -1px #fff, 0 5px 0 -1px #9a0c24" : "none", transform: `translateY(${pressed}px)` }}>
        Arm &amp; Execute Transaction
      </div>
    </div>
  </div>
);

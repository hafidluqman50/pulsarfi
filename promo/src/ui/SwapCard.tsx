import React from "react";
import { PStockMark } from "./PStockMark";

// Port of frontend/components/swap/SwapView.tsx: swap card shell, SwapField, DetailRow, open Accordion.
type TokenView = { ticker: string; name: string };

const SwapField: React.FC<{ label: string; token: TokenView; balance: string; amount: string; tinted?: boolean; actions?: React.ReactNode }> = ({ label, token, balance, amount, tinted, actions }) => (
  <div className="hairline" style={{ padding: "20px 20px 16px", background: tinted ? "var(--canvas)" : undefined }}>
    <div style={{ marginBottom: 12, display: "flex", alignItems: "baseline", justifyContent: "space-between" }}>
      <span className="eyebrow" style={{ color: "var(--body)" }}>{label}</span>
      <span className="mono" style={{ fontSize: 12, color: "var(--body)" }}>Bal {balance}</span>
    </div>
    <div style={{ display: "flex", alignItems: "center", gap: 16 }}>
      <div style={{ flex: 1, fontSize: 36, fontWeight: 400, letterSpacing: "-0.02em", color: amount ? "var(--ink)" : "#bcb2a3", fontFamily: "Fraunces, serif", lineHeight: 1.2, whiteSpace: "nowrap", overflow: "hidden" }}>
        {amount || "0.00"}
      </div>
      <div style={{ display: "flex", alignItems: "center", gap: 10, border: "1px solid var(--ink)", padding: "8px 12px 8px 8px", color: "var(--ink)", background: tinted ? "var(--putih)" : "var(--canvas)", boxShadow: tinted ? "0 3px 0 -1px #fbfaf7,0 4px 0 -1px #bcb2a3" : "0 3px 0 -1px #fff,0 4px 0 -1px #bcb2a3" }}>
        <PStockMark ticker={token.ticker} size={26} />
        <span style={{ fontSize: 14, fontWeight: 600 }}>{token.ticker}</span>
        <span style={{ fontSize: 10 }}>▼</span>
      </div>
    </div>
    <div style={{ marginTop: 10, display: "flex", alignItems: "center", justifyContent: "space-between", minHeight: tinted ? undefined : 22 }}>
      <span className="mono" style={{ fontSize: 12, color: "var(--body)" }}>{token.name}</span>
      <div>{actions}</div>
    </div>
  </div>
);

export const DetailRow: React.FC<{ k: string; v: React.ReactNode; hint?: string }> = ({ k, v, hint }) => (
  <div style={{ display: "flex", alignItems: "baseline", justifyContent: "space-between", gap: 12 }}>
    <span style={{ fontSize: 13, color: "var(--body)" }}>{k}</span>
    <span className="mono" style={{ textAlign: "right", fontSize: 13 }}>
      {v}
      {hint && <span style={{ marginLeft: 6, fontSize: 11, color: "var(--body)", fontFamily: "Inter, sans-serif" }}>· {hint}</span>}
    </span>
  </div>
);

export type SwapCardProps = {
  pay: TokenView; receive: TokenView; payAmount: string; receiveAmount: string; payBalance: string; receiveBalance: string;
  approx: string; rateSummary: string; details: { k: string; v: React.ReactNode; hint?: string }[]; detailsOpen: number;
  cta: string; pressed: number; busy?: boolean; footnote?: boolean;
};

export const SwapCard: React.FC<SwapCardProps> = (p) => (
  <div className="paper-stack-3" style={{ padding: 0, width: 480 }}>
    <div className="hairline" style={{ display: "flex", alignItems: "center", justifyContent: "space-between", padding: "16px 20px" }}>
      <div className="display" style={{ fontSize: 22, fontWeight: 500 }}>Swap</div>
      <span style={{ display: "flex", height: 30, width: 30, alignItems: "center", justifyContent: "center", border: "1px solid var(--hairline)", background: "var(--putih)", color: "var(--ink)", fontSize: 14 }}>⚙</span>
    </div>
    <SwapField
      label="You pay" token={p.pay} balance={p.payBalance} amount={p.payAmount}
      actions={
        <div style={{ display: "flex", gap: 6 }}>
          {["25%", "50%", "Max"].map((t) => (
            <span key={t} style={{ border: "1px solid var(--hairline-strong)", padding: "4px 10px", fontSize: 11, fontWeight: 600, textTransform: "uppercase", letterSpacing: "0.08em", fontFamily: "Inter, sans-serif" }}>{t}</span>
          ))}
        </div>
      }
    />
    <div style={{ position: "relative", height: 0 }}>
      <span style={{ position: "absolute", left: "50%", top: -18, zIndex: 3, marginLeft: -18, display: "flex", height: 36, width: 36, alignItems: "center", justifyContent: "center", border: "1px solid var(--ink)", background: "var(--canvas)", fontSize: 15, color: "var(--ink)" }}>⇅</span>
    </div>
    <SwapField label="You receive" tinted token={p.receive} balance={p.receiveBalance} amount={p.receiveAmount}
      actions={<div className="mono" style={{ fontSize: 11, color: "var(--body)" }}>≈ {p.approx}</div>} />
    <div style={{ padding: "4px 20px" }}>
      <div className="mono" style={{ borderBottom: "1px dashed var(--hairline)", display: "flex", alignItems: "center", justifyContent: "space-between", padding: "12px 0", fontSize: 13 }}>
        <span>{p.rateSummary}</span>
        <span style={{ fontSize: 11, color: "var(--body)" }}>{p.detailsOpen > 0.5 ? "▴" : "▾"}</span>
      </div>
      <div style={{ overflow: "hidden", maxHeight: 190 * p.detailsOpen }}>
        <div style={{ padding: "12px 0", display: "flex", flexDirection: "column", gap: 8, fontSize: 13 }}>
          {p.details.map((d) => <DetailRow key={d.k} {...d} />)}
        </div>
      </div>
    </div>
    <div style={{ padding: "8px 20px 20px" }}>
      <div className="btn btn-merah" style={{ width: "100%", padding: "15px 20px", fontSize: 15, letterSpacing: "0.03em", textAlign: "center", transform: `translateY(${p.pressed * 0.5}px)`, background: p.busy ? "var(--merah-deep)" : undefined }}>
        {p.cta}
      </div>
      {p.footnote && (
        <div style={{ marginTop: 12, textAlign: "center", fontSize: 11, letterSpacing: "0.04em", color: "var(--body)" }}>
          Settles instantly on-chain · Custody peg 1:1 verified 8 min ago
        </div>
      )}
    </div>
  </div>
);

// Port of the .paper-toast success variant (sonner, unstyled) from globals.css.
export const Toast: React.FC<{ title: string; description: string; width?: number }> = ({ title, description, width = 356 }) => (
  <div className="paper-toast" data-type="success" style={{ width }}>
    <span style={{ fontWeight: 700, lineHeight: 1.4, color: "var(--positive)" }}>✓</span>
    <div>
      <div data-title="">{title}</div>
      <div data-description="">{description}</div>
    </div>
  </div>
);

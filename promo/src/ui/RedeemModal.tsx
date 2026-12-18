import React from "react";

// Port of frontend/components/ui/RedeemModal.tsx (static, amount filled).
export const RedeemModal: React.FC<{ ticker: string; balance: string; amount: string; estValue: string; showSummary: number; pressed: number }> = ({ ticker, balance, amount, estValue, showSummary, pressed }) => (
  <div className="paper-sheaf" style={{ width: 440 }}>
    <div className="sheet">
      <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", borderBottom: "1px solid var(--hairline)", padding: "16px 20px" }}>
        <div className="display" style={{ fontSize: 22, fontWeight: 500 }}>Redeem {ticker}</div>
        <span style={{ height: 30, width: 30, border: "1px solid var(--hairline)", background: "var(--putih)", fontSize: 13, color: "var(--ink)", display: "grid", placeItems: "center" }}>✕</span>
      </div>
      <div style={{ display: "flex", flexDirection: "column", gap: 14, padding: 20 }}>
        <div style={{ position: "relative", transform: "rotate(-0.4deg)", border: "1px solid #e8d9b0", background: "#fbf6e8", padding: 14, boxShadow: "0 8px 14px -10px rgba(22,17,14,0.3)" }}>
          <div style={{ marginBottom: 4, fontSize: 12, fontWeight: 600, textTransform: "uppercase", letterSpacing: "0.08em" }}>KYC required</div>
          <div style={{ fontSize: 13, lineHeight: 1.55, color: "var(--body)" }}>
            Redemption converts your tokens back to physical IDX shares settled via KSEI. Your wallet must be KYC-verified first.{" "}
            <span style={{ fontWeight: 500, color: "var(--ink)" }}>Send your identity &amp; broker documents to <span className="mono">kyc@pulsarfi.xyz</span></span> to get verified.
          </div>
        </div>
        <div>
          <div style={{ marginBottom: 6, display: "flex", justifyContent: "space-between" }}>
            <div style={{ fontSize: 10, fontWeight: 600, textTransform: "uppercase", letterSpacing: "0.14em", color: "var(--body)" }}>Token amount to redeem</div>
            <span className="mono" style={{ fontSize: 12, color: "var(--body)" }}>Balance {balance}</span>
          </div>
          <div style={{ position: "relative" }}>
            <div className="mono" style={{ background: "var(--canvas)", border: `1px solid ${amount ? "var(--ink)" : "var(--hairline-strong)"}`, padding: "12px 60px 12px 12px", fontSize: 15, fontWeight: 500, color: amount ? "var(--ink)" : "#9a9088", minHeight: 47 }}>{amount || "0.00"}</div>
            <span style={{ position: "absolute", right: 6, top: "50%", transform: "translateY(-50%)", border: "1px solid var(--hairline-strong)", background: "var(--canvas-soft)", padding: "4px 8px", fontSize: 11, fontWeight: 600 }}>MAX</span>
          </div>
        </div>
        <div style={{ overflow: "hidden", maxHeight: 110 * showSummary, opacity: showSummary }}>
          <div style={{ display: "flex", flexDirection: "column", gap: 6, borderTop: "1px solid var(--hairline)", paddingTop: 14, fontSize: 13 }}>
            {[
              ["Est. value", estValue, "var(--ink)"],
              ["Settlement", "Via KSEI · 2–3 business days", "var(--body)"],
              ["Network", "Arbitrum Sepolia", "var(--ink)"],
            ].map(([k, v, c]) => (
              <div key={k} style={{ display: "flex", alignItems: "baseline", justifyContent: "space-between", gap: 12 }}>
                <span style={{ color: "var(--body)" }}>{k}</span>
                <span className="mono" style={{ textAlign: "right", color: c }}>{v}</span>
              </div>
            ))}
          </div>
        </div>
        <div className="btn btn-primary" style={{ width: "100%", padding: 14, textAlign: "center", opacity: amount ? 1 : 0.6, transform: `translateY(${pressed * 0.5}px)` }}>Redeem {ticker}</div>
      </div>
    </div>
  </div>
);

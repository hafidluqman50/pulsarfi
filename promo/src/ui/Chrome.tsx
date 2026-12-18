import React from "react";
import { Img, staticFile } from "remotion";
import { Pulsar } from "./Pulsar";

// Port of frontend/components/layout/Masthead.tsx
export const Masthead: React.FC = () => (
  <div className="hairline" style={{ display: "flex", alignItems: "center", justifyContent: "space-between", padding: "8px 32px", fontSize: 11, letterSpacing: "0.14em", color: "var(--ink-soft)", fontWeight: 500, textTransform: "uppercase", background: "var(--canvas)" }}>
    <div style={{ display: "flex", gap: 24, alignItems: "center" }}>
      <span>TUESDAY, 01 DECEMBER 2026</span>
      <span style={{ color: "var(--body)" }}>· No. 0142 · Jakarta / Global</span>
    </div>
    <div style={{ display: "flex", gap: 24, alignItems: "center" }}>
      <span style={{ display: "inline-flex", alignItems: "center", gap: 8 }}>
        <Pulsar />
        1:1 PEGGED
      </span>
      <span style={{ color: "var(--body)" }}>·</span>
      <span>Arbitrum Sepolia</span>
    </div>
  </div>
);

// Port of frontend/components/layout/NavBar.tsx (desktop and mobile variants, wallet not connected).
export const NavBar: React.FC<{ mobile?: boolean; active?: "Home" | "Markets" }> = ({ mobile, active = "Home" }) => (
  <div className="hairline-strong" style={{ background: "rgba(251,250,247,0.94)", padding: mobile ? "10px 16px" : "14px 24px" }}>
    <div style={{ position: "relative", display: "flex", minHeight: 44, alignItems: "center", justifyContent: "space-between", gap: 16 }}>
      <div style={{ display: "flex", alignItems: "center", gap: 16, flex: 1 }}>
        {mobile ? (
          <>
            <span style={{ height: 40, width: 40, border: "1px solid var(--ink)", background: "var(--canvas)", fontSize: 16, color: "var(--ink)", display: "grid", placeItems: "center" }}>☰</span>
            <Img src={staticFile("logo-only-nobg.png")} style={{ height: 36, width: "auto", display: "block" }} />
          </>
        ) : (
          <nav style={{ display: "flex", gap: 28 }}>
            {["Home", "Markets"].map((l) => (
              <span key={l} className={`tab ${l === active ? "active" : ""}`}>{l}</span>
            ))}
          </nav>
        )}
      </div>
      {!mobile && (
        <div style={{ position: "absolute", left: "50%", top: "50%", transform: "translate(-50%, -50%)" }}>
          <Img src={staticFile("logo-nobg.png")} style={{ height: 62, width: "auto", display: "block" }} />
        </div>
      )}
      <div style={{ display: "flex", justifyContent: "flex-end", gap: 12, alignItems: "center", flex: 1 }}>
        {!mobile && <span className="eyebrow" style={{ color: "var(--body)" }}>EN · IDR/USD 16,640</span>}
        <span className="btn btn-merah" style={{ padding: "10px 14px", fontSize: 13 }}>Connect Wallet</span>
      </div>
    </div>
  </div>
);

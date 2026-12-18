import React from "react";

// Ports of frontend/components/ui/IsoBar.tsx and components/stocks/ProofOfReserve.tsx (pegged state).
type IsoPalette = { top: string; front: string; side: string };
export const ISO_PALETTES: IsoPalette[] = [
  { top: "#c8102e", front: "#9a0c24", side: "#7a0a1d" },
  { top: "#3a312b", front: "#16110e", side: "#000" },
];

const IsoBar: React.FC<{ x: number; y: number; width: number; depth: number; height: number; palette: IsoPalette }> = ({ x, y, width, depth, height, palette }) => (
  <div style={{ position: "absolute", left: x, top: y, width, height: depth, transformStyle: "preserve-3d" }}>
    <div style={{ position: "absolute", left: 0, top: 0, width, height, background: palette.front, transformOrigin: "0 0", transform: "rotateX(90deg)" }} />
    <div style={{ position: "absolute", left: 0, top: depth, width, height, background: palette.front, transformOrigin: "0 0", transform: "rotateX(90deg)" }} />
    <div style={{ position: "absolute", left: 0, top: 0, width: height, height: depth, background: palette.side, transformOrigin: "0 0", transform: "rotateY(-90deg)" }} />
    <div style={{ position: "absolute", left: width, top: 0, width: height, height: depth, background: palette.side, transformOrigin: "0 0", transform: "rotateY(-90deg)" }} />
    <div style={{ position: "absolute", inset: 0, background: palette.top, transform: `translateZ(${height}px)` }} />
  </div>
);

export const ProofOfReserve: React.FC<{ custody: number; supply: number; custodyLabel: string; supplyLabel: string; attested: string; width?: number }> = ({ custody, supply, custodyLabel, supplyLabel, attested, width = 420 }) => (
  <div className="paper-stack" style={{ padding: 20, width }}>
    <div style={{ fontSize: 11, fontWeight: 600, textTransform: "uppercase", letterSpacing: "0.16em", color: "var(--merah)" }}>Proof of reserve</div>
    <div style={{ marginTop: 6, fontSize: 22, fontWeight: 400, lineHeight: 1.2, fontFamily: "Fraunces, serif" }}>
      Shares in custody match <em className="display-it">tokens on-chain</em>.
    </div>
    <div style={{ marginTop: 10, display: "grid", height: 230, placeItems: "center", perspective: 1000 }}>
      <div style={{ position: "relative", width: 220, height: 80, transformStyle: "preserve-3d", transform: "rotateX(58deg) rotateZ(-38deg)" }}>
        <IsoBar x={20} y={10} width={60} depth={60} height={Math.max(6, custody)} palette={ISO_PALETTES[1]} />
        <IsoBar x={120} y={10} width={60} depth={60} height={Math.max(6, supply)} palette={ISO_PALETTES[0]} />
      </div>
    </div>
    <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 12, borderTop: "1px solid var(--hairline)", paddingTop: 12 }}>
      {[
        ["Shares in custody", custodyLabel, "var(--ink)"],
        ["pStock supply", supplyLabel, "var(--merah)"],
      ].map(([k, v, c]) => (
        <div key={k}>
          <div style={{ display: "flex", alignItems: "center", gap: 6, fontSize: 10, fontWeight: 600, textTransform: "uppercase", letterSpacing: "0.14em", color: "var(--body)" }}>
            <span style={{ height: 10, width: 10, background: c }} />
            {k}
          </div>
          <div className="mono" style={{ marginTop: 4, fontSize: 14, fontWeight: 600 }}>{v}</div>
        </div>
      ))}
    </div>
    <div className="mono" style={{ marginTop: 12, fontSize: 11, color: "var(--body)" }}>Last attested {attested}</div>
  </div>
);

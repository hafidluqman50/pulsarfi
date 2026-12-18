import React from "react";
import { Img, staticFile } from "remotion";

// Port of frontend/components/ui/PStockMark.tsx
const ICONS: Record<string, string> = {
  BUMIP: "logos/BUMI.png", ENRGP: "logos/ENRG.png", BBRIP: "logos/BBRI.png", BMRIP: "logos/BMRI.png", BBCAP: "logos/BBCA.png", IDRX: "logos/IDRX.png",
};
export const PStockMark: React.FC<{ ticker: string; size?: number }> = ({ ticker, size = 28 }) => (
  <div style={{ width: size, height: size, display: "flex", alignItems: "center", justifyContent: "center", flex: `0 0 ${size}px` }}>
    <Img src={staticFile(ICONS[ticker] ?? "logo-only-nobg.png")} style={{ maxWidth: "100%", maxHeight: "100%" }} />
  </div>
);

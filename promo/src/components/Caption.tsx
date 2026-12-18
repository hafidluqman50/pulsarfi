import React from "react";
import { color, font, useLayout } from "../theme";
import { useIn } from "./motion";

// Promo caption: Fraunces lead + Instrument Serif italic accent (the app's .display / .display-it pairing).
export const Caption: React.FC<{ eyebrow?: string; lead: string; accent?: string; delay?: number; size?: number }> = ({ eyebrow, lead, accent, delay = 0, size }) => {
  const { vertical } = useLayout();
  const a = useIn(delay);
  const b = useIn(delay + 8);
  const fs = size ?? (vertical ? 84 : 92);
  return (
    <div style={{ textAlign: vertical ? "center" : "left", maxWidth: vertical ? 940 : 560 }}>
      {eyebrow && (
        <div style={{ fontFamily: font.sans, fontWeight: 600, fontSize: vertical ? 26 : 22, letterSpacing: "0.16em", textTransform: "uppercase", color: color.body, marginBottom: 22, opacity: a, display: "flex", gap: 12, alignItems: "center", justifyContent: vertical ? "center" : "flex-start" }}>
          <span style={{ width: 10, height: 10, borderRadius: 5, background: color.merah }} />
          {eyebrow}
        </div>
      )}
      <div style={{ fontFamily: font.display, fontSize: fs, lineHeight: 1.0, letterSpacing: "-0.03em", color: color.ink, opacity: a, transform: `translateY(${(1 - a) * 30}px)` }}>{lead}</div>
      {accent && (
        <div style={{ fontFamily: font.serif, fontStyle: "italic", fontSize: fs * 1.02, lineHeight: 1.05, color: color.merah, marginTop: 6, opacity: b, transform: `translateY(${(1 - b) * 30}px)` }}>{accent}</div>
      )}
    </div>
  );
};

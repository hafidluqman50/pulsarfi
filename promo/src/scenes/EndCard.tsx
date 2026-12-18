import React from "react";
import { AbsoluteFill, Img, interpolate, staticFile, useCurrentFrame } from "remotion";
import { color, font, useLayout } from "../theme";
import { useIn } from "../components/motion";

const URL = "pulsarfi-app.vercel.app";

// Scene 6: logo, the app footer's own tagline, URL, honest status line.
export const EndCard: React.FC = () => {
  const frame = useCurrentFrame();
  const { vertical, padTop, padBottom } = useLayout();
  const logo = useIn(2, 12);
  const tag = useIn(12);
  const chars = Math.max(0, Math.min(URL.length, Math.floor((frame - 22) / 1.1)));
  const foot = useIn(44);
  const fadeIn = interpolate(frame, [0, 6], [0, 1], { extrapolateRight: "clamp" });
  return (
    <AbsoluteFill style={{ padding: `${padTop}px 80px ${padBottom}px`, display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "center", gap: vertical ? 44 : 34, opacity: fadeIn }}>
      <Img src={staticFile("logo-nobg.png")} style={{ width: vertical ? 860 : 760, margin: vertical ? "-120px 0 -140px" : "-110px 0 -130px", opacity: logo, transform: `translateY(${(1 - logo) * 40}px) scale(${0.92 + 0.08 * logo})` }} />
      <div style={{ fontFamily: font.display, fontSize: vertical ? 50 : 46, lineHeight: 1.2, color: color.inkSoft, textAlign: "center", maxWidth: vertical ? 900 : 1300, opacity: tag, letterSpacing: "-0.01em" }}>
        A 24/7 automated market maker for <span style={{ fontFamily: font.serif, fontStyle: "italic", color: color.merah }}>1:1 tokenized</span> Indonesian equities.
      </div>
      <div style={{ fontFamily: font.mono, fontWeight: 600, fontSize: vertical ? 46 : 44, color: color.putih, background: color.ink, padding: "18px 30px", boxShadow: "0 8px 0 -2px #fff, 0 10px 0 -2px #16110e", opacity: chars > 0 ? 1 : 0, minWidth: vertical ? 760 : 700, textAlign: "center" }}>
        {URL.slice(0, chars)}
        <span style={{ opacity: Math.floor(frame / 8) % 2 === 0 ? 1 : 0 }}>▍</span>
      </div>
      <div style={{ fontFamily: font.sans, fontSize: vertical ? 26 : 22, color: color.body, textAlign: "center", opacity: foot, lineHeight: 1.6 }}>
        Live on Arbitrum Sepolia testnet · Illustrative data
      </div>
    </AbsoluteFill>
  );
};

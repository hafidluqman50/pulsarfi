import React from "react";
import { AbsoluteFill, Img, interpolate, staticFile, useCurrentFrame } from "remotion";
import { color, font, useLayout } from "../../theme";
import { useIn } from "../../components/motion";
import { Stage, type Cam } from "../three/Stage";
import { Lights } from "../three/Lights";
import { Coin } from "../three/Coin";

const URL = "pulsarfi-app.vercel.app";

export const End: React.FC = () => {
  const frame = useCurrentFrame();
  const { vertical } = useLayout();
  const logo = useIn(4, 12);
  const tag = useIn(14);
  const chars = Math.max(0, Math.min(URL.length, Math.floor((frame - 24) / 1.1)));
  const foot = useIn(48);
  const cam: Cam = { position: [0, 0, vertical ? 16 : 12], target: [0, vertical ? -3.2 : -2.2, 0], fov: 40 };
  const settle = interpolate(frame, [0, 30], [0, 1], { extrapolateRight: "clamp" });
  return (
    <AbsoluteFill>
      <Stage cam={cam} background="#fbfaf7">
        <Lights warm />
        <Coin position={[0, 0, 0]} rotation={[Math.PI / 2 - 0.25, frame * 0.04 * (1.6 - settle), 0]} scale={1.6} />
      </Stage>
      <AbsoluteFill style={{ display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "flex-end", paddingBottom: vertical ? 470 : 110, gap: vertical ? 32 : 24 }}>
        <Img src={staticFile("logo-nobg.png")} style={{ width: vertical ? 760 : 620, margin: vertical ? "-110px 0 -120px" : "-90px 0 -100px", opacity: logo, transform: `translateY(${(1 - logo) * 30}px)` }} />
        <div style={{ fontFamily: font.display, fontSize: vertical ? 54 : 48, color: color.inkSoft, opacity: tag, textAlign: "center" }}>
          Indonesian stocks, <span style={{ fontFamily: font.serif, fontStyle: "italic", color: color.merah }}>tokenized 1:1.</span>
        </div>
        <div style={{ fontFamily: font.mono, fontWeight: 600, fontSize: vertical ? 44 : 40, color: color.putih, background: color.ink, padding: "16px 28px", boxShadow: "0 8px 0 -2px #fff, 0 10px 0 -2px #16110e", opacity: chars > 0 ? 1 : 0, minWidth: vertical ? 720 : 640, textAlign: "center" }}>
          {URL.slice(0, chars)}
          <span style={{ opacity: Math.floor(frame / 8) % 2 === 0 ? 1 : 0 }}>▍</span>
        </div>
        <div style={{ fontFamily: font.sans, fontSize: vertical ? 26 : 22, color: color.body, opacity: foot }}>Live on Arbitrum Sepolia testnet · Redemption requires KYC</div>
      </AbsoluteFill>
    </AbsoluteFill>
  );
};

import React from "react";
import { AbsoluteFill, interpolate, useCurrentFrame, useVideoConfig } from "remotion";
import { useLayout } from "../theme";
import { UiStage } from "../components/UiStage";
import { useIn } from "../components/motion";
import { Masthead, NavBar } from "../ui/Chrome";
import { Hero as HeroCopy, Stat } from "../ui/Hero";
import { PStockMark } from "../ui/PStockMark";
import { Sparkline } from "../ui/Sparkline";
import { BOARD, fmtIDRX } from "./data";
import { SwapCard } from "../ui/SwapCard";
import { EMPTY_SWAP } from "./data";

// Scene 1: the real home page (Masthead + NavBar + hero + swap card), headline typing in.
export const Hero: React.FC = () => {
  const frame = useCurrentFrame();
  const { durationInFrames } = useVideoConfig();
  const { vertical, width } = useLayout();
  const chars = Math.floor(interpolate(frame, [10, 58], [0, 49], { extrapolateLeft: "clamp", extrapolateRight: "clamp" }));
  const para = useIn(56);
  const card = useIn(30);
  const stats = useIn(62);
  const fadeOut = interpolate(frame, [durationInFrames - 8, durationInFrames], [1, 0], { extrapolateLeft: "clamp" });
  const nativeW = vertical ? 405 : 1440;
  return (
    <AbsoluteFill style={{ opacity: fadeOut }}>
      <UiStage zoom={width / nativeW} style={{ width: nativeW, background: "var(--canvas)", minHeight: "100%" }}>
        {!vertical && <Masthead />}
        <NavBar mobile={vertical} />
        {vertical ? (
          <div style={{ padding: "24px 16px" }}>
            <HeroCopy chars={chars} paragraph={para} mobile />
            <div style={{ marginTop: 26, opacity: card, transform: `translateY(${(1 - card) * 30}px)`, zoom: 373 / 480 }}>
              <SwapCard {...EMPTY_SWAP} />
            </div>
          </div>
        ) : (
          <div style={{ display: "grid", gridTemplateColumns: "minmax(0,1fr) 480px", gap: 48, alignItems: "start", padding: "40px 24px" }}>
            <div>
              <HeroCopy chars={chars} paragraph={para} />
              <div style={{ marginTop: 36, display: "grid", gridTemplateColumns: "repeat(3, 1fr)", gap: 18, opacity: stats, transform: `translateY(${(1 - stats) * 16}px)` }}>
                <Stat label="Total Volume" value="4.2M IDRX" sub="across 8 pairs" />
                <Stat label="Total Value Locked" value="182.5M IDRX" sub="net IDRX in pools" />
                <Stat label="Peg Deviation" value="0.18%" sub="pool vs IDX price" />
              </div>
              <div style={{ marginTop: 36, opacity: stats }}>
                <div className="eyebrow" style={{ marginBottom: 14, color: "var(--body)" }}>Top movers · 24h</div>
                <div className="hairline-top">
                  {[BOARD[3], BOARD[4], BOARD[1]].map((t) => (
                    <div key={t.ticker} className="hairline mover-paper" style={{ display: "grid", gridTemplateColumns: "auto minmax(0,1fr) 88px auto auto", alignItems: "center", gap: 16, padding: "14px 10px" }}>
                      <PStockMark ticker={t.ticker} size={32} />
                      <div>
                        <div style={{ fontSize: 14, fontWeight: 600 }}>{t.ticker}</div>
                        <div style={{ fontSize: 12, color: "var(--body)" }}>{t.name} · {t.sector}</div>
                      </div>
                      <Sparkline data={t.spark} positive={t.change >= 0} width={88} height={28} strokeWidth={1.4} />
                      <div className="mono" style={{ minWidth: 80, textAlign: "right", fontSize: 14 }}>{fmtIDRX(t.price * 100)}</div>
                      <div className="mono" style={{ minWidth: 62, textAlign: "right", fontSize: 13, color: t.change >= 0 ? "var(--positive)" : "var(--negative)" }}>{`${t.change >= 0 ? "+" : ""}${t.change.toFixed(2)}%`}</div>
                    </div>
                  ))}
                </div>
              </div>
            </div>
            <div style={{ opacity: card, transform: `translateY(${(1 - card) * 30}px)` }}>
              <SwapCard {...EMPTY_SWAP} />
            </div>
          </div>
        )}
      </UiStage>
    </AbsoluteFill>
  );
};

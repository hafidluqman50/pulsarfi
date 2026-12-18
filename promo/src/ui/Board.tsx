import React from "react";
import { PStockMark } from "./PStockMark";
import { Sparkline } from "./Sparkline";
import { SplitFlap } from "./SplitFlap";

// Port of frontend/components/stocks/StocksListView.tsx (board) + StockRow.tsx.
export type BoardStock = { ticker: string; name: string; sector: string; price: number; change: number; spark: number[] };

const fmtPct = (v: number) => `${v >= 0 ? "+" : ""}${v.toFixed(2)}%`;
const FLAP_WIDTH = 7;

const gridFull = "48px 150px minmax(0,1fr) 200px 150px 80px";
const gridCompact = "40px 120px 170px 140px";

export const StockRow: React.FC<{ stock: BoardStock; start: number; compact?: boolean; spark: number }> = ({ stock, start, compact, spark }) => {
  const positive = stock.change >= 0;
  const color = positive ? "var(--positive)" : "var(--negative)";
  const priceText = stock.price.toLocaleString("id-ID", { maximumFractionDigits: 0 }).padStart(FLAP_WIDTH, " ");
  const changeText = fmtPct(stock.change).padStart(FLAP_WIDTH, " ");
  return (
    <div style={{ display: "grid", gridTemplateColumns: compact ? gridCompact : gridFull, gap: 16, alignItems: "center", borderTop: "1px solid #efebe3", padding: "9px 6px" }}>
      <span style={{ display: "grid", placeItems: "center", height: 34, width: 34, background: "var(--canvas-soft)" }}>
        <PStockMark ticker={stock.ticker} size={26} />
      </span>
      <span><SplitFlap text={stock.ticker} size={18} startFrame={start} /></span>
      {!compact && (
        <div>
          <div style={{ fontSize: 14, fontWeight: 600, color: "var(--ink)" }}>{stock.name}</div>
          <div style={{ fontSize: 12, color: "var(--body)" }}>{stock.sector}</div>
        </div>
      )}
      <span><SplitFlap text={priceText} size={18} startFrame={start + 4} /></span>
      <span><SplitFlap text={changeText} size={18} color={color} startFrame={start + 8} /></span>
      {!compact && (
        <div style={{ display: "flex", justifyContent: "flex-end" }}>
          <Sparkline data={stock.spark} positive={positive} width={72} height={28} strokeWidth={1.4} progress={spark} />
        </div>
      )}
    </div>
  );
};

export const Board: React.FC<{ stocks: BoardStock[]; clock: string; rowStart: (i: number) => number; visible: (i: number) => number; spark: number; compact?: boolean }> = ({ stocks, clock, rowStart, visible, spark, compact }) => (
  <div className="paper-stack" style={{ padding: compact ? "18px 14px 10px" : "18px 24px 10px" }}>
    <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", borderBottom: "1px solid var(--ink)", paddingBottom: 12, fontSize: 11, fontWeight: 600, textTransform: "uppercase", letterSpacing: "0.2em", color: "var(--body)" }}>
      <span style={{ display: "flex", alignItems: "center", gap: 10 }}>
        <span style={{ display: "inline-block", height: 8, width: 8, borderRadius: 999, background: "var(--merah)" }} />
        PulsarFi Board · 24/7
      </span>
      <span style={{ display: "flex", alignItems: "center", gap: 10 }}>
        WIB
        <SplitFlap text={clock} size={14} startFrame={2} />
      </span>
    </div>
    <div style={{ display: "grid", gridTemplateColumns: compact ? gridCompact : gridFull, gap: 16, padding: "10px 6px", fontSize: 10, fontWeight: 600, textTransform: "uppercase", letterSpacing: "0.16em", color: "var(--body)" }}>
      <span />
      <span>Ticker</span>
      {!compact && <span>Company · Sector</span>}
      <span>Price IDRX</span>
      <span>24h</span>
      {!compact && <span style={{ textAlign: "right" }}>7d</span>}
    </div>
    {stocks.map((s, i) => (
      <div key={s.ticker} style={{ opacity: visible(i), transform: `translateY(${(1 - visible(i)) * 10}px)` }}>
        <StockRow stock={s} start={rowStart(i)} compact={compact} spark={spark} />
      </div>
    ))}
  </div>
);

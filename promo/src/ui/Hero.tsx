import React from "react";

// Port of the left column of frontend/components/swap/SwapView.tsx with the copy from app/home/ui.tsx.
// `chars` reveals the headline letter by letter (all lines share one counter).
const L1 = "Indonesia's market,";
const L2 = "unbound";
const L3 = "from its trading hours.";

export const Hero: React.FC<{ chars: number; paragraph: number; mobile?: boolean }> = ({ chars, paragraph, mobile }) => {
  const take = (s: string, offset: number) => s.slice(0, Math.max(0, chars - offset));
  return (
    <div>
      <h1 className="display" style={{ margin: 0, fontSize: mobile ? 38 : 70, fontWeight: 400, lineHeight: mobile ? 1.04 : 0.96, letterSpacing: "-0.03em", minHeight: mobile ? 160 : 202 }}>
        {take(L1, 0)}
        <br />
        <span className="display-it">{take(L2, L1.length)}</span>
        <br />
        {take(L3, L1.length + L2.length)}
      </h1>
      <p style={{ marginTop: 28, maxWidth: 540, fontSize: mobile ? 16 : 18, fontWeight: 300, lineHeight: 1.55, color: "var(--ink-soft)", fontFamily: "Fraunces, serif", opacity: paragraph, transform: `translateY(${(1 - paragraph) * 10}px)` }}>
        Eight blue-chip equities from the Indonesia Stock Exchange, tokenized 1:1 on Arbitrum. Trade <em className="display-it">BUMIP, BRPTP, BBCAP</em> and others at any hour, settle in seconds, and exit gap risk on the weekend. A custodian holds the underlying; arbitrageurs maintain the peg.
      </p>
    </div>
  );
};

// Port of SwapView's Stat (paper-stack stat card) and MoversList rows.
export const Stat: React.FC<{ label: string; value: string; sub: string }> = ({ label, value, sub }) => (
  <div className="paper-stack" style={{ padding: "16px 18px" }}>
    <div className="eyebrow" style={{ color: "var(--body)" }}>{label}</div>
    <div className="display" style={{ marginTop: 8, fontSize: 30, lineHeight: 1, letterSpacing: "-0.02em" }}>{value}</div>
    <div style={{ marginTop: 6, fontSize: 12, color: "var(--body)" }}>{sub}</div>
  </div>
);

import React from "react";
import { DetailRow } from "./SwapCard";
import { PStockMark } from "./PStockMark";

// Ports of frontend/components/custodian/{CustodianView,MintOrderForm,AttestorsModal,RequestQueue}.tsx.
// Log text is the literal output of http/custodian/pipelineHooks.ts useMintPipeline().

const LABEL: React.CSSProperties = { fontSize: 10, fontWeight: 600, textTransform: "uppercase", letterSpacing: "0.14em", color: "var(--body)" };

export const CustodianHeader: React.FC = () => (
  <div style={{ borderBottom: "1px solid var(--ink)", paddingBottom: 18 }}>
    <div style={{ marginBottom: 12, fontSize: 11, fontWeight: 600, textTransform: "uppercase", letterSpacing: "0.16em", color: "var(--merah)" }}>Horizon Labs · Custodian Console · OPS-MASTER</div>
    <h1 className="display" style={{ margin: 0, fontSize: 56, lineHeight: 1, letterSpacing: "-0.028em" }}>
      The <span className="display-it">custodian bridge</span>.
    </h1>
  </div>
);

const Field: React.FC<{ label: string; children: React.ReactNode }> = ({ label, children }) => (
  <div>
    <div style={{ ...LABEL, marginBottom: 8 }}>{label}</div>
    {children}
  </div>
);

const inputStyle: React.CSSProperties = { background: "var(--canvas)", color: "var(--ink)", border: "1px solid var(--hairline-strong)", padding: 12, fontSize: 14, fontWeight: 500, width: "100%", minHeight: 46 };

export const MintOrderForm: React.FC<{ width: number; quantity: string; preview: boolean; notional: string; output: string; busy: boolean; pressed: number }> = ({ width, quantity, preview, notional, output, busy, pressed }) => (
  <div className="paper-stack" style={{ display: "flex", flexDirection: "column", width }}>
    <div style={{ ...LABEL, display: "flex", justifyContent: "space-between", borderBottom: "1px solid var(--hairline)", padding: "16px 20px" }}>
      <span>01 · New tokenization order</span>
      <span>Mint / burn on fill</span>
    </div>
    <div style={{ display: "flex", flexDirection: "column", gap: 18, padding: 20 }}>
      <Field label="IDX Ticker">
        <div className="mono" style={{ ...inputStyle, display: "flex", justifyContent: "space-between" }}>
          <span>BBCA · Bank Central Asia</span>
          <span style={{ color: "var(--body)" }}>▾</span>
        </div>
      </Field>
      <Field label="Order quantity (lots to buy on IDX)">
        <div className="mono" style={inputStyle}>{quantity || " "}</div>
      </Field>
    </div>
    <div style={{ borderTop: "1px solid var(--hairline)", borderBottom: "1px solid var(--hairline)", background: "var(--canvas-soft)", padding: "16px 20px" }}>
      <div style={{ ...LABEL, marginBottom: 10 }}>02 · Order preview</div>
      {preview ? (
        <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
          <DetailRow k="IDR notional" v={notional} />
          <DetailRow k="Mint output" v={output} hint="1 token = 100 shares" />
        </div>
      ) : (
        <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
          <div style={{ height: 20, width: "100%", background: "var(--hairline)" }} />
          <div style={{ height: 20, width: "80%", background: "var(--hairline)" }} />
        </div>
      )}
    </div>
    <div style={{ padding: 20 }}>
      <div className="btn btn-merah" style={{ display: "flex", width: "100%", alignItems: "center", justifyContent: "center", gap: 10, padding: 16, fontSize: 15, background: busy ? "var(--merah-deep)" : undefined, transform: `translateY(${pressed * 0.5}px)` }}>
        <span style={{ fontSize: 12 }}>{busy ? "◌" : "▶"}</span>
        {busy ? "Executing pipeline…" : "Execute mint pipeline"}
      </div>
      <div style={{ marginTop: 10, textAlign: "center", fontSize: 11, letterSpacing: "0.04em", color: "var(--body)" }}>Operator role required · Multisig 3/5</div>
    </div>
  </div>
);

export type LogLine = { ts: string; level: "INFO" | "OK" | "ERR"; text: string };

// Tractor-feed terminal from MintOrderForm.tsx (.tractor-margin / .tractor-lines in globals.css).
export const OpsTerminal: React.FC<{ width: number; height: number; lines: LogLine[]; cursor: boolean }> = ({ width, height, lines, cursor }) => {
  const margin: React.CSSProperties = { width: 22, flex: "none", backgroundImage: "radial-gradient(circle, #e3ddd2 4px, transparent 4.5px)", backgroundSize: "22px 26px", backgroundPosition: "center 8px" };
  return (
    <div style={{ position: "relative", width, height }}>
      <div style={{ position: "absolute", bottom: -10, left: 10, right: -6, top: 14, transform: "rotate(0.8deg)", border: "1px solid var(--hairline)", background: "#f3eedf" }} />
      <div style={{ position: "relative", display: "flex", height: "100%", border: "1px solid var(--hairline)", background: "#fdfbf4", boxShadow: "0 22px 30px -16px rgba(22,17,14,0.25)" }}>
        <div style={{ ...margin, borderRight: "1px dashed #d9d1c4" }} />
        <div style={{ display: "flex", flex: 1, flexDirection: "column", minWidth: 0 }}>
          <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: 10, borderBottom: "1px solid var(--ink)", padding: "12px 16px" }}>
            <span className="mono" style={{ fontSize: 12, fontWeight: 600, textTransform: "uppercase", letterSpacing: "0.08em" }}>horizon-bridge // ops.go</span>
            <span className="mono" style={{ display: "flex", alignItems: "center", gap: 6, fontSize: 11, color: "var(--positive)" }}>
              <span style={{ height: 6, width: 6, borderRadius: 999, background: "var(--positive)" }} />
              streaming
            </span>
          </div>
          <div className="mono" style={{ flex: 1, overflow: "hidden", padding: "0 16px", fontSize: 12.5, lineHeight: "26px", color: "var(--ink-soft)", backgroundImage: "repeating-linear-gradient(#fdfbf4 0 52px, #eef4ec 52px 104px)" }}>
            {lines.map((l, i) => (
              <div key={i} style={{ display: "flex", gap: 14 }}>
                <span style={{ flex: "none", color: "#9a9286" }}>{l.ts}</span>
                <span style={{ width: 34, flex: "none", fontWeight: l.level === "OK" ? 600 : 400, color: l.level === "OK" ? "var(--positive)" : "var(--body)" }}>{l.level}</span>
                <span style={{ flex: 1, minWidth: 0, overflowWrap: "anywhere" }}>{l.text}</span>
              </div>
            ))}
            {cursor && (
              <div style={{ display: "flex", gap: 14 }}>
                <span style={{ color: "#9a9286" }}>22:31:09.840</span>
                <span style={{ width: 34, color: "var(--body)" }}>...</span>
                <span style={{ marginTop: 6, display: "inline-block", height: 13, width: 7, background: "var(--ink)" }} />
              </div>
            )}
          </div>
        </div>
        <div style={{ ...margin, borderLeft: "1px dashed #d9d1c4" }} />
      </div>
    </div>
  );
};

export type Attestor = { name: string; wallet: string; age: string };

export const AttestorsModal: React.FC<{ reqId: number; ticker: string; attestors: Attestor[]; children?: React.ReactNode }> = ({ reqId, ticker, attestors, children }) => {
  const approvals = attestors.length;
  return (
    <div className="paper-sheaf" style={{ width: 460 }}>
      <div className="sheet">
        <div style={{ display: "flex", alignItems: "flex-start", justifyContent: "space-between", borderBottom: "1px solid var(--hairline)", padding: "20px 24px" }}>
          <div>
            <div style={{ ...LABEL, marginBottom: 4 }}>Multisig attestors</div>
            <div className="display" style={{ fontSize: 20, fontWeight: 500 }}>REQ-{reqId} · {ticker}</div>
          </div>
          <span style={{ height: 30, width: 30, border: "1px solid var(--hairline)", background: "var(--putih)", fontSize: 13, display: "grid", placeItems: "center" }}>✕</span>
        </div>
        <div className="mono" style={{ display: "flex", gap: 20, borderBottom: "1px solid var(--hairline)", background: "var(--canvas-soft)", padding: "10px 24px", fontSize: 12, color: "var(--body)" }}>
          <span><b style={{ color: "var(--positive)" }}>{approvals}</b> approve</span>
          <span><b style={{ color: "var(--merah)" }}>0</b> reject</span>
          <span style={{ marginLeft: "auto" }}>threshold 3/5</span>
        </div>
        <div style={{ display: "flex", gap: 6, borderBottom: "1px solid var(--hairline)", padding: "14px 24px" }}>
          {Array.from({ length: 5 }, (_, i) => {
            const ok = i < approvals;
            const next = !ok && i === approvals && approvals < 3;
            return <span key={i} style={{ height: 8, flex: 1, background: ok ? "var(--positive)" : next ? "var(--hairline)" : "var(--canvas-soft)", outline: next ? "1px dashed var(--positive)" : undefined, outlineOffset: -1 }} />;
          })}
        </div>
        <div>
          {attestors.map((a, i) => (
            <div key={a.name} style={{ display: "flex", alignItems: "center", justifyContent: "space-between", padding: "14px 24px", borderBottom: i < attestors.length - 1 ? "1px solid var(--hairline)" : undefined }}>
              <div>
                <div style={{ fontSize: 13, fontWeight: 600, color: "var(--ink)" }}>{a.name}</div>
                <div className="mono" style={{ marginTop: 3, fontSize: 11, color: "var(--body)" }}>{a.wallet}</div>
              </div>
              <div style={{ display: "flex", alignItems: "center", gap: 14 }}>
                <span style={{ fontSize: 10, fontWeight: 600, textTransform: "uppercase", letterSpacing: "0.14em", color: "var(--positive)" }}>approve</span>
                <span className="mono" style={{ fontSize: 11, color: "var(--body)" }}>{a.age}</span>
              </div>
            </div>
          ))}
        </div>
        {children}
      </div>
    </div>
  );
};

// The requester's row action from RequestQueue.tsx: disabled until 3/5, then Execute Mint, then the status stamp.
export const QueueAction: React.FC<{ approvals: number; executed: boolean; pressed: number }> = ({ approvals, executed, pressed }) => {
  const ready = approvals >= 3;
  const btn: React.CSSProperties = { whiteSpace: "nowrap", fontSize: 12, fontWeight: 600 };
  return (
    <div style={{ borderTop: "1px solid var(--hairline)", padding: "14px 24px", display: "grid", gridTemplateColumns: "32px auto 1fr", gap: 12, alignItems: "center" }}>
      <span style={{ display: "grid", placeItems: "center", height: 32, width: 32, color: "var(--putih)", background: "var(--merah)", boxShadow: "2px 2px 0 #e8b4bd" }}>↑</span>
      <span style={{ display: "flex", flexDirection: "column", gap: 3 }}>
        <span className="mono" style={{ fontSize: 13 }}>REQ-42</span>
        <span style={{ display: "flex", alignItems: "center", gap: 6, fontSize: 11, fontWeight: 700, textTransform: "uppercase", letterSpacing: "0.06em", color: "var(--merah)" }}>
          mint · <PStockMark ticker="BBCAP" size={16} /> BBCAP
        </span>
      </span>
      <span style={{ display: "flex", justifyContent: "flex-end", alignItems: "center", gap: 8 }}>
        {executed ? (
          <span style={{ transform: "rotate(-3deg)", border: "1px solid var(--positive)", color: "var(--positive)", padding: "4px 8px", fontSize: 10, fontWeight: 700, textTransform: "uppercase", letterSpacing: "0.14em" }}>Executed · tokens minted</span>
        ) : ready ? (
          <span style={{ ...btn, background: "var(--merah)", color: "var(--putih)", padding: "7px 14px", boxShadow: "0 3px 0 -1px #fff,0 4px 0 -1px #9a0c24", transform: `translateY(${pressed * 0.5}px)` }}>Execute Mint</span>
        ) : (
          <>
            <span className="mono" style={{ whiteSpace: "nowrap", fontSize: 11, color: "var(--body)" }}>{approvals}/3 approve · 0/3 reject</span>
            <span style={{ ...btn, background: "var(--merah)", color: "var(--putih)", padding: "7px 14px", opacity: 0.4 }}>Execute Mint</span>
          </>
        )}
      </span>
    </div>
  );
};

import React from "react";
import { interpolate, useCurrentFrame } from "remotion";
import { color, font, useLayout } from "../theme";

// HTML copy over the 3D canvas. Shown between `from` and `to` (local frames) with a soft rise/fade.
export const Copy: React.FC<{
  from: number; to?: number; eyebrow?: string; lead?: string; accent?: string; small?: string; dark?: boolean; size?: number;
  align?: "top" | "bottom" | "center"; children?: React.ReactNode;
}> = ({ from, to = 99999, eyebrow, lead, accent, small, dark, size, align = "top", children }) => {
  const frame = useCurrentFrame();
  const { vertical, padTop, padBottom, padX } = useLayout();
  const a = interpolate(frame, [from, from + 10, to - 8, to], [0, 1, 1, 0], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });
  const b = interpolate(frame, [from + 8, from + 18, to - 8, to], [0, 1, 1, 0], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });
  const fs = size ?? (vertical ? 84 : 88);
  const ink = dark ? "#fbfaf7" : color.ink;
  const pos: React.CSSProperties =
    align === "top" ? { top: padTop - (vertical ? 40 : 10) } : align === "bottom" ? { bottom: padBottom - (vertical ? 40 : 10) } : { top: "50%", transform: "translateY(-50%)" };
  return (
    <div style={{ position: "absolute", left: padX, right: padX, ...pos, textAlign: vertical ? "center" : "left", pointerEvents: "none" }}>
      {eyebrow && (
        <div style={{ fontFamily: font.sans, fontWeight: 600, fontSize: vertical ? 26 : 22, letterSpacing: "0.16em", textTransform: "uppercase", color: dark ? "#bcb2a3" : color.body, marginBottom: 18, opacity: a, display: "flex", gap: 12, alignItems: "center", justifyContent: vertical ? "center" : "flex-start" }}>
          <span style={{ width: 10, height: 10, borderRadius: 5, background: color.merah }} />
          {eyebrow}
        </div>
      )}
      {lead && <div style={{ fontFamily: font.display, fontSize: fs, lineHeight: 1.02, letterSpacing: "-0.03em", color: ink, opacity: a, transform: `translateY(${(1 - a) * 24}px)`, maxWidth: vertical ? undefined : 1100 }}>{lead}</div>}
      {accent && <div style={{ fontFamily: font.serif, fontStyle: "italic", fontSize: fs * 1.02, lineHeight: 1.05, color: color.merah, marginTop: 6, opacity: b, transform: `translateY(${(1 - b) * 24}px)`, maxWidth: vertical ? undefined : 1300 }}>{accent}</div>}
      {small && <div style={{ fontFamily: font.mono, fontSize: vertical ? 28 : 24, color: dark ? "#bcb2a3" : color.body, marginTop: 18, opacity: b }}>{small}</div>}
      {children}
    </div>
  );
};

export const Tag: React.FC<{ x: number; y: number; text: string; opacity: number; tone?: "merah" | "ink" | "paper" }> = ({ x, y, text, opacity, tone = "ink" }) => {
  const bg = tone === "merah" ? color.merah : tone === "paper" ? "#fbfaf7" : color.ink;
  const fg = tone === "paper" ? color.ink : "#fbfaf7";
  return (
    <div style={{ position: "absolute", left: x, top: y, transform: "translate(-50%, -50%)", opacity, fontFamily: font.mono, fontWeight: 600, fontSize: 26, padding: "8px 14px", background: bg, color: fg, whiteSpace: "nowrap", boxShadow: "0 4px 0 -1px rgba(251,250,247,.9), 0 5px 0 -1px rgba(22,17,14,.6)" }}>
      {text}
    </div>
  );
};

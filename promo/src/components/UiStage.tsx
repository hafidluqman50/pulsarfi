import React from "react";
import { useIn } from "./motion";

// Renders app UI at its native pixel sizes and enlarges it with CSS zoom (layout-aware, stays crisp).
export const UiStage: React.FC<{ zoom: number; enter?: number; children: React.ReactNode; style?: React.CSSProperties }> = ({ zoom, enter = 0, children, style }) => {
  const p = useIn(enter, 16);
  return (
    <div
      className="app"
      style={{
        zoom,
        position: "relative",
        opacity: p,
        transform: `perspective(2400px) translateY(${(1 - p) * 18}px) rotateX(${(1 - p) * 3}deg)`,
        transformOrigin: "50% 0",
        ...style,
      }}
    >
      {children}
    </div>
  );
};

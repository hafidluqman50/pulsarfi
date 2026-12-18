import React from "react";
import { AbsoluteFill, interpolate, useCurrentFrame, useVideoConfig } from "remotion";
import { useLayout } from "../theme";

// Owns: safe-area padding, caption/UI arrangement per aspect ratio, and the scene's fade in/out.
export const SceneFrame: React.FC<{ caption?: React.ReactNode; children: React.ReactNode; gap?: number }> = ({ caption, children, gap }) => {
  const frame = useCurrentFrame();
  const { durationInFrames } = useVideoConfig();
  const { padTop, padBottom, padX, vertical } = useLayout();
  const fadeIn = interpolate(frame, [0, 6], [0, 1], { extrapolateRight: "clamp" });
  const fadeOut = interpolate(frame, [durationInFrames - 8, durationInFrames], [1, 0], { extrapolateLeft: "clamp" });
  return (
    <AbsoluteFill
      style={{
        padding: `${padTop}px ${padX}px ${padBottom}px`,
        opacity: Math.min(fadeIn, fadeOut),
        transform: `translateY(${(1 - fadeOut) * -24}px)`,
        display: "flex",
        flexDirection: vertical ? "column" : "row",
        justifyContent: "center",
        alignItems: "center",
        gap: gap ?? (vertical ? 60 : 90),
      }}
    >
      {caption ? <div style={{ flex: vertical ? "none" : "0 0 auto" }}>{caption}</div> : null}
      <div style={{ position: "relative", flex: "none" }}>{children}</div>
    </AbsoluteFill>
  );
};

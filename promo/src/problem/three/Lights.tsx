import React from "react";

export const Lights: React.FC<{ warm?: boolean }> = ({ warm }) => (
  <>
    <ambientLight intensity={warm ? 1.1 : 0.55} />
    <directionalLight position={[6, 10, 8]} intensity={warm ? 1.6 : 1.4} />
    <directionalLight position={[-8, 4, -6]} intensity={0.45} color={warm ? "#fdf6e6" : "#c8102e"} />
  </>
);

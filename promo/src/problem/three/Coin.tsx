import React, { useMemo } from "react";
import * as THREE from "three";

// PulsarFi coin: merah body, ink rim, the pulsar rings drawn on both faces (canvas texture, no font needed).
const faceTexture = () => {
  const c = document.createElement("canvas");
  c.width = c.height = 512;
  const g = c.getContext("2d")!;
  g.fillStyle = "#c8102e";
  g.fillRect(0, 0, 512, 512);
  g.strokeStyle = "#fbfaf7";
  g.fillStyle = "#fbfaf7";
  g.lineWidth = 26;
  g.beginPath();
  g.arc(256, 256, 118, 0, Math.PI * 2);
  g.stroke();
  g.beginPath();
  g.arc(256, 256, 190, Math.PI * 0.62, Math.PI * 2.32);
  g.stroke();
  g.beginPath();
  g.arc(256, 256, 54, 0, Math.PI * 2);
  g.fill();
  const t = new THREE.CanvasTexture(c);
  t.colorSpace = THREE.SRGBColorSpace;
  return t;
};

export const Coin: React.FC<{ position?: [number, number, number]; rotation?: [number, number, number]; scale?: number; opacity?: number }> = ({ position = [0, 0, 0], rotation = [Math.PI / 2, 0, 0], scale = 1, opacity = 1 }) => {
  const tex = useMemo(faceTexture, []);
  return (
    <group position={position} rotation={rotation} scale={scale}>
      <mesh>
        <cylinderGeometry args={[1, 1, 0.18, 64]} />
        <meshStandardMaterial attach="material-0" color="#9a0c24" roughness={0.4} metalness={0.2} transparent opacity={opacity} />
        <meshStandardMaterial attach="material-1" map={tex} roughness={0.45} metalness={0.1} transparent opacity={opacity} />
        <meshStandardMaterial attach="material-2" map={tex} roughness={0.45} metalness={0.1} transparent opacity={opacity} />
      </mesh>
      <mesh>
        <torusGeometry args={[1, 0.06, 16, 64]} />
        <meshStandardMaterial color="#16110e" roughness={0.5} transparent opacity={opacity} />
      </mesh>
    </group>
  );
};

import React from "react";
import { ThreeCanvas } from "@remotion/three";
import { useThree } from "@react-three/fiber";
import { useVideoConfig } from "remotion";
import * as THREE from "three";

export type Cam = { position: [number, number, number]; target: [number, number, number]; fov: number };

const Rig: React.FC<{ cam: Cam }> = ({ cam }) => {
  const { camera } = useThree();
  const pc = camera as THREE.PerspectiveCamera;
  pc.position.set(...cam.position);
  pc.fov = cam.fov;
  pc.updateProjectionMatrix();
  pc.lookAt(...cam.target);
  return null;
};

// Full-frame R3F canvas; the camera is set every frame from `cam` so motion stays frame-deterministic.
export const Stage: React.FC<{ cam: Cam; background: string; children: React.ReactNode }> = ({ cam, background, children }) => {
  const { width, height } = useVideoConfig();
  return (
    <ThreeCanvas width={width} height={height} camera={{ fov: cam.fov, position: cam.position, near: 0.1, far: 200 }} gl={{ antialias: true, preserveDrawingBuffer: true }}>
      <color attach="background" args={[background]} />
      <Rig cam={cam} />
      {children}
    </ThreeCanvas>
  );
};

// Project a 3D point to screen pixels with the same camera, so HTML labels sit on 3D objects.
export const project = (p: [number, number, number], cam: Cam, width: number, height: number): [number, number] => {
  const c = new THREE.PerspectiveCamera(cam.fov, width / height, 0.1, 200);
  c.position.set(...cam.position);
  c.lookAt(...cam.target);
  c.updateMatrixWorld();
  const v = new THREE.Vector3(...p).project(c);
  return [((v.x + 1) / 2) * width, ((1 - v.y) / 2) * height];
};

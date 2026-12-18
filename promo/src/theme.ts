// Brand tokens copied from frontend/app/globals.css :root — keep both in sync (AGENTS.md §1.5).
import { loadFont } from "@remotion/fonts";
import { staticFile } from "remotion";
import { useVideoConfig } from "remotion";

export const color = {
  canvas: "#fbfaf7",
  canvasSoft: "#f3f0ea",
  sheet2: "#efebe3",
  ink: "#16110e",
  inkSoft: "#2a231e",
  body: "#6b635c",
  hairline: "#e3ddd2",
  hairlineStrong: "#bcb2a3",
  merah: "#c8102e",
  merahDeep: "#9a0c24",
  merahSoft: "#fbeceb",
  putih: "#ffffff",
  positive: "#1f7a4b",
  ticker: "#7a6f64",
} as const;

// Self-hosted woff2 (from @fontsource, SIL OFL — see public/fonts/LICENSE-*.txt) so renders work offline.
const FACES = [
  { family: "Fraunces", file: "fraunces-latin-400-normal", weight: "400", style: "normal" },
  { family: "Fraunces", file: "fraunces-latin-600-normal", weight: "600", style: "normal" },
  { family: "Instrument Serif", file: "instrument-serif-latin-400-italic", weight: "400", style: "italic" },
  { family: "Inter", file: "inter-latin-400-normal", weight: "400", style: "normal" },
  { family: "Inter", file: "inter-latin-600-normal", weight: "600", style: "normal" },
  { family: "Inter", file: "inter-latin-700-normal", weight: "700", style: "normal" },
  { family: "JetBrains Mono", file: "jetbrains-mono-latin-400-normal", weight: "400", style: "normal" },
  { family: "JetBrains Mono", file: "jetbrains-mono-latin-600-normal", weight: "600", style: "normal" },
];
FACES.forEach((f) => loadFont({ family: f.family, url: staticFile(`fonts/${f.file}.woff2`), weight: f.weight, style: f.style }));

export const font = {
  display: '"Fraunces", "Times New Roman", serif',
  serif: '"Instrument Serif", serif',
  sans: '"Inter", system-ui, sans-serif',
  mono: '"JetBrains Mono", ui-monospace, monospace',
};

// From .paper-toast / .btn-primary in globals.css.
export const paperShadow =
  "0 5px 0 -2px #fbfaf7, 0 6px 0 -2px #e3ddd2, 0 18px 22px -14px rgba(22,17,14,.3)";
export const hardShadow = (n = 8) => `${n}px ${n}px 0 0 ${color.ink}`;

export const isVertical = (w: number, h: number) => h > w;

// Reels overlays: keep copy out of the top 220 px and bottom 380 px on 9:16.
export const useLayout = () => {
  const { width, height } = useVideoConfig();
  const vertical = isVertical(width, height);
  return {
    vertical,
    width,
    height,
    padTop: vertical ? 220 : 90,
    padBottom: vertical ? 380 : 90,
    padX: vertical ? 70 : 120,
  };
};

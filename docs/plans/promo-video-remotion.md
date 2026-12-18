# Promo Video (Remotion)

| | |
|---|---|
| **Version** | 3.2 |
| **Status** | Approved |
| **Date Created** | 2026-12-01 |
| **Last Updated** | 2026-12-02 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-01 | Initial draft |
| 1.1 | 2026-12-01 | Header: Status Draft → Approved after user approval; no content change in §1–§8. |
| 2.0 | 2026-12-01 | MAJOR — scope: scenes now rebuild the real PulsarFi UI from `frontend/` source instead of abstract illustrations (user request). §2 DoD adds UI-fidelity rule. §3.1 storyboard rewritten (Hero/Board/Swap/Quasar/Redeem/End). §3.3 new: UI source map. §4.1 file list replaced (`src/ui/*`, `src/ui/app.css`, self-hosted fonts). §4.2 reuse check rewritten. §4.3 adds illustrative-data label. §5 Code Shape rewritten. §6 wireframes updated. §8 adds side-by-side fidelity check. |
| 2.1 | 2026-12-01 | §3.4 new: sound design (original synthesized BGM + SFX cue sheet). §3.1 Sound line replaced by pointer to §3.4. §4.1 adds `scripts/make_audio.py`, `public/audio/*.wav`, `src/Soundtrack.tsx`. §5.1 adds `Soundtrack` and `CUES` contracts. §8 adds loudness and sync checks. Status of §3.4 work: Draft, awaiting approval. |
| 2.2 | 2026-12-01 | §3.4 heading: "Draft — awaiting approval" → "Approved" after user go-ahead; no content change. |
| 2.3 | 2026-12-01 | §3.4 Mix: final loudness is set by a post-render two-pass `loudnorm` master (`scripts/master.sh`, aims −2 dBTP so AAC lands ≤ −1 dBTP) instead of Remotion volumes alone (raw mix measured −18.1 LUFS / −0.3 dBTP); `type` SFX ships as 3 variants (`type1-3.wav`). §4.1 adds `scripts/master.sh`, npm scripts `audio`, `master`, `render` (render + master). §8 step 7 results: −14.17 LUFS, −1.26 dBTP; click/impact/typing onsets measured on their cue frames. |
| 3.0 | 2026-12-02 | MAJOR — scope: adds the custodian side (user request: mint was missing). §2 DoD: duration 30 s → 43 s (1290 frames). §3.1 storyboard: new scene 3 **Custodian mint** (CustodianView header + MintOrderForm + ops terminal → AttestorsModal 1/5→3/5 → Execute Mint) and scene 4 **Proof of reserve** (ProofOfReserve card); Swap/Quasar/Redeem/End shift. §3.3 source map adds custodian components. §3.4 BGM sections and SFX cue frames retimed; timeline moves to `src/timeline.json`, read by both Remotion and `make_audio.py`. §4.1 adds files. §4.3 adds custodian copy rules. |
| 3.1 | 2026-12-02 | §3.1 scene 8 (End card): status line drops "not investment advice" (user request); now "Live on Arbitrum Sepolia testnet · Illustrative data". |
| 3.2 | 2026-12-08 | §3.4 Mix: `scripts/master.sh` adds `alimiter` (limit −2 dBFS) after `loudnorm` so true peak stays ≤ −1 dBTP after AAC (shared with `promo-video-problem-three.md`). |

---

## 1. Problem Statement

PulsarFi has no reproducible promo video for social channels (X and Instagram Reels). A one-off edit cannot be updated when the product changes (new tickers, new agent features, mainnet). The video should live in the repo as code, use the app's real brand (palette, fonts, logos), and render to MP4 for both a vertical (Reels) and a landscape (X) format from one source.

## 2. Definition of Done

- `promo/` exists as a standalone Remotion project, isolated from `frontend/`, `backend/` and `smart-contract/`.
- Two compositions render from the same scenes:
  - `PromoVertical` — 1080×1920, 30 fps, 43 s (1290 frames) → Reels.
  - `PromoLandscape` — 1920×1080, 30 fps, 43 s (1290 frames) → X.
- All on-screen text is English.
- **UI fidelity:** every app surface shown (NavBar, Masthead, hero, pStocks board, Swap card, Quasar panel, PlanCard, ArmPanel, RedeemModal, paper toast) is a static port of the matching `frontend/` component — same markup structure, class names from `globals.css`, colors, fonts, spacing and copy. Only data hooks, wallet hooks and handlers are removed; values are passed as props.
- `npm run render:vertical` and `npm run render:landscape` produce `promo/out/pulsarfi-promo-9x16.mp4` and `promo/out/pulsarfi-promo-16x9.mp4`.
- Every claim on screen is true for the current V1 state (see §4.3 Content Rules).
- `AGENTS.md` §1 documents the new `promo/` boundary.

## 3. Feature Description

### 3.1 Storyboard (43 s, 1290 frames @ 30 fps; source of truth: `promo/src/timeline.json`)

| # | Frames | Time | Scene | Real UI shown | Caption (promo layer) |
|---|---|---|---|---|---|
| 1 | 0–89 | 0–3 s | **Hero** | `Masthead` + `NavBar` + hero headline typing + swap card, stats, top movers | — |
| 2 | 90–269 | 3–9 s | **Board** | `StocksListView` board, WIB clock after IDX hours, `StockRow` × 5 split-flap | "IDX stocks, tokenized 1:1. Live after the bell." |
| 3 | 270–539 | 9–18 s | **Custodian mint** | Phase A: `CustodianView` header ("The *custodian bridge*.") + `MintOrderForm` (IDX ticker BBCA, quantity typed, Order preview: IDR notional, Mint output "1 token = 100 shares"), "Execute mint pipeline" press, `horizon-bridge // ops.go` terminal streams the real `useMintPipeline` log lines. Phase B: `AttestorsModal` REQ-42 · BBCAP, approvals 1 → 3 of 5 with attestor rows, then the requester's "Execute Mint" → stamp "Executed · tokens minted" + toast "Mint executed" | "Shares bought on IDX. Minted 1:1 by a 3/5 multisig." |
| 4 | 540–659 | 18–22 s | **Proof of reserve** | `ProofOfReserve` card: custody vs pStock supply iso bars rise to equal height, "Shares in custody match *tokens on-chain*." | "Every token backed. Custody vs supply, side by side." |
| 5 | 660–869 | 22–29 s | **Swap** | as 2.0 scene 3 | "Settle in seconds, not days." |
| 6 | 870–1079 | 29–36 s | **Quasar** | as 2.0 scene 4 | "Quasar plans. You arm it. Comet trades inside your cap." |
| 7 | 1080–1199 | 36–40 s | **Redeem** | as 2.0 scene 5 | "Want the real shares back? Redeem through KSEI." |
| 8 | 1200–1289 | 40–43 s | **End card** | as 2.0 scene 6 | testnet · illustrative data |

Sound: see §3.4.

### 3.2 Layout per aspect ratio

One scene component per scene; each reads `useVideoConfig()`. UI components render at their native app pixel sizes inside a `UiStage` that applies `transform: scale(k)` (k ≈ 2.0–2.4) so text stays as crisp and proportioned as in the app. 16:9: caption column left, UI right (mirrors `.grid-2col`). 9:16: caption on top, UI below. Safe areas: 9:16 keeps text out of the top 220 px and bottom 380 px (Reels UI overlays).

### 3.4 Sound design (Approved)

All audio is **original and generated in code** (`promo/scripts/make_audio.py`, numpy + stdlib `wave`, fixed seed → byte-identical output). No samples, loops or tracks from third parties, so there is no licence risk on X / Instagram (no copyright-claim mute). A user-supplied licensed track can replace `bgm.wav` later without code changes.

**BGM — `public/audio/bgm.wav`, 43.0 s (3.0: section boundaries read from `src/timeline.json`; custodian = light groove, proof of reserve = breakdown, swap = full groove + riser into Execute Swap), 48 kHz stereo, 112 BPM (1 bar ≈ 2.14 s)**

| Time | Section | Content |
|---|---|---|
| 0–3 s | Intro | Warm pad (Dm9), soft filtered pluck, no drums — matches the headline typing |
| 3–9 s | Board | Kick on 1 & 3 + closed hats enter; pluck arpeggio Dm9 → Bbmaj7 |
| 9–16 s | Swap | Full groove: 4-on-floor kick, hats, sub bass, sidechain pump; riser into the Execute press (~12.7 s) |
| 16–23 s | Quasar | Same groove, chord move F → C; arpeggio brighter (high-pass opens) |
| 23–27 s | Redeem | Drums thin out (hats only), pad swells |
| 27–30 s | End | Stop on the logo hit, pad + reverb tail to silence by 30.0 s |

**SFX — `public/audio/sfx/*.wav`, placed by frame in `src/Soundtrack.tsx`**

| Cue | Sound | Frames (global) |
|---|---|---|
| `type` | soft key tick, ±pitch jitter | each typed char: hero headline (10–58), swap amount (288–309), Quasar prompt (484–513), redeem amount (716–728), URL (832–855) |
| `flap` | short mechanical clack | each split-flap settle on the board (≈ 92–160), thinned to max 1 per frame |
| `whoosh` | filtered noise sweep, 0.4 s | every scene cut: 88, 268, 478, 688, 808 |
| `pop` | soft paper "tuck" | UI cards entering: swap card (36), board (98), Quasar plan rows (542, 552, 562), redeem modal (696) |
| `click` | button press | Execute Swap (382), Arm & Execute (648), Redeem (782) |
| `success` | two-note chime (A5 → E6) | swap toast (416) |
| `impact` | low hit + shimmer | logo on end card (812) |

**Mix:** BGM −20 dB under SFX; BGM ducks −4 dB for 0.3 s around each `click`/`success`. Final export targets **−14 LUFS integrated, −1 dBTP** (Instagram/X normalisation), measured with `ffmpeg loudnorm`.

### 3.3 UI source map

| Promo component (`promo/src/ui/`) | Ported from (`frontend/`) | Removed |
|---|---|---|
| `NavBar.tsx` | `components/layout/NavBar.tsx` | `ConnectButton`, SIWE, router |
| `Masthead.tsx` | `components/layout/Masthead.tsx` | — |
| `Hero.tsx` | `components/swap/SwapView.tsx` (left column headline + paragraph) + `app/home/ui.tsx` copy | stats hooks, `CoinStack` (three.js) |
| `Board.tsx`, `StockRow.tsx` | `components/stocks/StocksListView.tsx`, `StockRow.tsx` | `useMarketStocks`, router |
| `SplitFlap.tsx` | `components/ui/SplitFlap.tsx` | `setInterval`/random → frame-driven deterministic flip |
| `Sparkline.tsx`, `PStockMark.tsx` | `components/ui/Sparkline.tsx`, `PStockMark.tsx` | — |
| `SwapCard.tsx` | `components/swap/SwapView.tsx` (`SwapField`, `DetailRow`, card shell) | wagmi, quote hooks, `TokenSelectModal`, `Accordion` (rendered open) |
| `Toast.tsx` | `.paper-toast` in `app/globals.css` | sonner |
| `QuasarPanel.tsx`, `PlanCard.tsx`, `ArmPanel.tsx` | `components/agent/QuasarPanel.tsx`, `ChatThread.tsx` (user bubble, composer), `PlanCard.tsx`, `ArmPanel.tsx` + `cardContract.ts` defaults | all hooks; LLM-dynamic labels replaced by `DEFAULT_CARD_CONTRACT` English defaults |
| `RedeemModal.tsx` | `components/ui/RedeemModal.tsx` | state, submit |
| `Custodian.tsx` (`CustodianHeader`, `MintOrderForm`, `OpsTerminal`, `AttestorsModal`, `QueueAction`) | `components/custodian/CustodianView.tsx`, `MintOrderForm.tsx`, `AttestorsModal.tsx`, `RequestQueue.tsx` (Execute Mint button + status stamp); log text from `http/custodian/pipelineHooks.ts` | wagmi, pipeline hooks, portal, select element (rendered as its closed state) |
| `ProofOfReserve.tsx`, `IsoBar.tsx` | `components/stocks/ProofOfReserve.tsx`, `components/ui/IsoBar.tsx` | viewport hook; bar height animated per frame |
| `app.css` | `app/globals.css` (`:root`, `.display`, `.display-it`, `.mono`, `.eyebrow`, `.btn*`, `.paper-*`, `.hairline*`, `.tab`) | Tailwind utilities → inline styles |

## 4. Impacted Files

### 4.1 Files

| Status | Path | Purpose |
|---|---|---|
| [NEW] | `promo/package.json`, `tsconfig.json`, `remotion.config.ts`, `.gitignore` | Remotion project (`remotion`, `@remotion/cli`, `@remotion/fonts` 4.0.548) |
| [NEW] | `promo/src/index.ts`, `Root.tsx`, `Promo.tsx`, `theme.ts` | Entry, two compositions, scene timeline, fonts + layout hook |
| [NEW] | `promo/src/ui/*.tsx`, `promo/src/ui/app.css` | Static ports of app UI (§3.3) |
| [NEW] | `promo/src/scenes/{Hero,Board,Swap,Quasar,Redeem,EndCard}.tsx` | Scene choreography using `src/ui` |
| [NEW] | `promo/src/components/{SceneFrame,UiStage,Caption}.tsx`, `motion.ts` | Fade/safe-area frame, scaled UI stage, promo caption, spring helpers |
| [NEW] | `promo/public/logo*.png`, `public/logos/*.png` | Copies from `frontend/public/` |
| [NEW] | `promo/public/fonts/*.woff2`, `LICENSE-*.txt` | Self-hosted Fraunces / Inter / JetBrains Mono / Instrument Serif (SIL OFL, `@fontsource`) |
| [NEW] | `promo/scripts/make_audio.py` | Deterministic synth of `bgm.wav` + SFX (§3.4) |
| [NEW] | `promo/public/audio/bgm.wav`, `public/audio/sfx/{type,flap,whoosh,pop,click,success,impact}.wav` | Generated audio |
| [NEW] | `promo/src/timeline.json` | Scene offsets/durations + key cue frames shared by `Promo.tsx`, `Soundtrack.tsx`, `make_audio.py` |
| [NEW] | `promo/src/ui/Custodian.tsx`, `src/ui/ProofOfReserve.tsx`, `src/scenes/{Custodian,Reserve}.tsx` | Custodian mint + proof-of-reserve scenes |
| [NEW] | `promo/src/Soundtrack.tsx` | BGM + frame-placed SFX cues, mounted once in `Promo.tsx` |
| [MODIFY] | `AGENTS.md` | §1.5 `promo/` boundary (done in 1.1) |
| [DELETE] | v1 illustrative components: `components/{PaperCard,TickerTape,TokenChip,Arrow}.tsx`, `scenes/{Hook,Problem,HowItWorks,shared}.tsx` | Replaced by real UI |

### 4.2 Reuse check

- **Import `frontend/components` directly?** Checked: every target component imports wagmi/RainbowKit/next-navigation/react-query hooks and Tailwind utility classes. Importing them would pull the app's provider tree and a Tailwind build into Remotion. Rejected; static ports keep markup and styles, drop hooks.
- **Styles:** `globals.css` class rules copied verbatim into `src/ui/app.css`; Tailwind arbitrary-value classes (`px-[20px]`, `text-[36px]`) translated 1:1 into inline styles with the same values.
- **Copy:** UI strings are the app's own (component literals and `DEFAULT_CARD_CONTRACT`), not rewritten.
- **Logos / fonts:** as in 1.2 (copies of `frontend/public/`, self-hosted woff2).

### 4.3 Content Rules

- No price, yield or return figures; no "profit", "earn", "passive income".
- State the network honestly: "Arbitrum Sepolia testnet".
- 1:1 backing is phrased as the model ("1 IDX share in custody → 1 token"), not as an audited proof of reserve (that is V3 in `BUSINESS.md`).
- No regulator / license claims (OJK, KSEI partnership) unless the user confirms them.
- Tickers use the `P` suffix convention (`BBCAP`, `BBRIP`), per `AGENTS.md` §5.
- Custodian copy stays V1-true: the operator console is shown as "Horizon Labs · Custodian Console" exactly as the app renders it; attestor names are generic ("Custodian 01–05"), no real broker-dealer is named; nothing says custodians are licensed third parties (V2 roadmap).
- Proof-of-reserve caption says "custody vs supply", not "on-chain proof of reserve" (V3 roadmap).
- Prices, balances, task id and tx hash inside the UI are illustrative; the end card says "Illustrative data". Prices are kept near real IDX levels so the UI does not look fake, but no performance is claimed.

## 5. Code Shape

### 5.1 New

```ts
// src/components/UiStage.tsx — renders app UI at native px, scaled up for video
export const UiStage: React.FC<{ scale: number; width: number; children: React.ReactNode; enter?: number }>;

// src/components/Caption.tsx — promo caption (Fraunces + Instrument Serif italic accent)
export const Caption: React.FC<{ lead: string; accent?: string; delay: number; align?: "left" | "center" }>;

// src/ui/SplitFlap.tsx — frame-driven port: glyph i settles at startFrame + SETTLE_DELAY + i ticks (TICK = 2 frames ≈ 55 ms @30fps×… ), deterministic pseudo-random glyphs
export const SplitFlap: React.FC<{ text: string; size?: number; color?: string; startFrame?: number }>;

// src/ui/SwapCard.tsx
export const SwapCard: React.FC<{ payAmount: string; receiveAmount: string; pay: TokenView; receive: TokenView; rateSummary: string; details: DetailRowProps[]; cta: string; pressed?: number }>;
// src/ui/PlanCard.tsx / ArmPanel.tsx / QuasarPanel.tsx / RedeemModal.tsx / Board.tsx / NavBar.tsx / Masthead.tsx / Hero.tsx / Toast.tsx
// props = the values the real component reads from hooks; `visibleRows` / `typed` props drive reveal per frame
```

```tsx
// src/Soundtrack.tsx — one <Audio> for BGM, one <Sequence from={f}><Audio src=sfx/></Sequence> per cue
export const CUES: { sfx: "type" | "flap" | "whoosh" | "pop" | "click" | "success" | "impact"; frame: number; volume?: number }[];
export const Soundtrack: React.FC; // <Audio src={staticFile("audio/bgm.wav")} volume={(f) => duck(f)} /> + cues
// `Audio` is exported by remotion@4.0.548 (verified in node_modules/remotion/dist/cjs/index.d.ts)
```

### 5.2 Call flow

```
remotion render <id>
└── Root.tsx → Promo.tsx <Sequence> × 6
    └── scenes/*.tsx (frame → props)
        ├── components/{SceneFrame,UiStage,Caption}
        └── ui/* (static ports) + ui/app.css + theme.ts fonts
```

### 5.3 Deleted

`PaperCard`, `TickerTape`, `TokenChip`, `Arrow`, `Hook`, `Problem`, `HowItWorks`, `scenes/shared` (v1 illustrative layer).

## 6. UI/UX Changes (Lo-Fi)

**9:16 (Reels), scene 3 Swap:**
```
┌──────────────────┐
│   (safe top)     │
│ Settle in        │
│ seconds, not days│
│ ┌──────────────┐ │
│ │Swap        ⚙ │ │
│ │YOU PAY  1,000,000│
│ │        [IDRX▼]│ │
│ │      ⇅       │ │
│ │YOU RECEIVE 1.08│ │
│ │       [BBCAP▼]│ │
│ │LP fee  · 0.30%│ │
│ │Route IDRX›BBCAP│ │
│ │[ Execute Swap ]│ │
│ └──────────────┘ │
│  ✓ Swap executed │
│  (safe bottom)   │
└──────────────────┘
```

**16:9 (X), scene 3 Swap:**
```
┌────────────────────────────────────────────┐
│ Settle in            ┌──────────────────┐  │
│ seconds,             │ Swap           ⚙ │  │
│ not days.            │ YOU PAY  [IDRX▼] │  │
│                      │ YOU RECEIVE[BBCAP]│ │
│                      │ details · route  │  │
│                      │ [ Execute Swap ] │  │
│                      └──────────────────┘  │
└────────────────────────────────────────────┘
```

## 7. Flowchart

```mermaid
flowchart LR
  A[Hero 0-3s] --> B[Board 3-9s] --> C[Swap 9-16s] --> D[Quasar 16-23s] --> E[Redeem 23-27s] --> F[End card 27-30s]
```

## 8. Verification Plan

1. `cd promo && npm i && npx remotion studio` — studio opens, both compositions listed (resolves the `UNVERIFIED` Remotion API marks in §5).
2. Scrub every scene in both compositions: no text in 9:16 safe-area margins, no overflow in 16:9.
3. `npx remotion still PromoVertical --frame=<mid of each scene>` and the same for `PromoLandscape` — 12 stills reviewed by the user.
4. `npm run render:vertical && npm run render:landscape` — both MP4s exist, `ffprobe` shows 1080×1920 / 1920×1080, 30 fps, 30.0 s.
5. Copy check against §4.3: no return/price claims, testnet stated, `P`-suffix tickers.
6. Fidelity: stills of Swap / Board / Quasar / Redeem compared side by side with the component source (structure, copy, colors, font sizes ×scale).
7. Sound: `ffmpeg -af loudnorm=print_format=json` on both MP4s reports ≈ −14 LUFS, true peak ≤ −1 dBTP; spot-check 5 cues (typing, flap, click, success, impact) land on their frames.
8. `git status` shows no changes outside `promo/`, `AGENTS.md` and this plan.

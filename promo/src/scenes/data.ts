import type { BoardStock } from "../ui/Board";
import type { SwapCardProps } from "../ui/SwapCard";

// Illustrative testnet data (end card says so). Format helpers mirror frontend/lib/data.ts.
export const fmtIDRX = (v: number, d = 0) => v.toLocaleString("id-ID", { minimumFractionDigits: d, maximumFractionDigits: d }) + " IDRX";
export const fmtNum = (v: number, max = 4) => v.toLocaleString("en-US", { maximumFractionDigits: max });

const wave = (seed: number, drift: number) => Array.from({ length: 28 }, (_, i) => 100 + drift * i + 4 * Math.sin(i * 0.7 + seed) + 2.5 * Math.sin(i * 1.9 + seed * 2));

export const BOARD: BoardStock[] = [
  { ticker: "BBCAP", name: "Bank Central Asia", sector: "Financials", price: 9175, change: 0.82, spark: wave(1, 0.35) },
  { ticker: "BMRIP", name: "Bank Mandiri", sector: "Financials", price: 5650, change: 1.08, spark: wave(2, 0.45) },
  { ticker: "BBRIP", name: "Bank Rakyat Indonesia", sector: "Financials", price: 4310, change: -0.46, spark: wave(3, -0.25) },
  { ticker: "BUMIP", name: "Bumi Resources", sector: "Energy", price: 142, change: 3.65, spark: wave(4, 0.8) },
  { ticker: "ENRGP", name: "Energi Mega Persada", sector: "Energy", price: 1035, change: -1.43, spark: wave(5, -0.5) },
];

// Swap math mirrors lib/swap.ts buildSwapQuote: gross × (1 − 0.003 LP) × (1 − 20 bps protocol).
export const BBCAP_LOT = 917500; // pool price = IDX price × 100 shares
export const PAY = 1_000_000;
export const RECEIVE = (PAY / BBCAP_LOT) * (1 - 0.003) * (1 - 0.002);

const IDRX = { ticker: "IDRX", name: "Indonesian Rupiah X" };
const BBCAP = { ticker: "BBCAP", name: "Bank Central Asia" };

export const EMPTY_SWAP: SwapCardProps = {
  pay: IDRX, receive: { ticker: "BUMIP", name: "Bumi Resources" }, payAmount: "", receiveAmount: "", payBalance: "0", receiveBalance: "0",
  approx: "0 IDRX", rateSummary: "1 BUMIP = 14.200 IDRX", detailsOpen: 0, cta: "Connect Wallet", pressed: 0,
  details: [],
};

export const swapDetails = () => [
  { k: "Expected output", v: `${fmtNum(RECEIVE, 4)} BBCAP` },
  { k: "Minimum received", v: `${fmtNum(RECEIVE * 0.995, 4)} BBCAP`, hint: "slippage 0.5%" },
  { k: "LP fee", v: `${fmtNum(PAY * 0.003, 4)} IDRX`, hint: "0.30%" },
  { k: "Protocol fee", v: `${fmtNum(PAY * 0.002, 4)} IDRX`, hint: "0.20%" },
];
export const SWAP_BASE = { pay: IDRX, receive: BBCAP, payBalance: "2,500,000", rateSummary: `1 BBCAP = ${fmtIDRX(BBCAP_LOT)}` };

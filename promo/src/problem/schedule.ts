// IDX regular market (continuous session), WIB. Sources in docs/plans/promo-video-problem-three.md §4.
// Mon–Thu 09:00–12:00 & 13:30–15:49:59; Fri 09:00–11:30 & 14:00–15:49:59; Sat–Sun closed.
const MON_THU: [number, number][] = [[9, 12], [13.5, 15 + 50 / 60]];
const FRI: [number, number][] = [[9, 11.5], [14, 15 + 50 / 60]];
export const DAYS = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"];

export const sessions = (day: number): [number, number][] => (day < 4 ? MON_THU : day === 4 ? FRI : []);

// Fraction (0..1) of hour [hour, hour+1) on `day` during which the market trades.
export const openFraction = (day: number, hour: number) =>
  sessions(day).reduce((acc, [a, b]) => acc + Math.max(0, Math.min(b, hour + 1) - Math.max(a, hour)), 0);

export const OPEN_HOURS = Array.from({ length: 7 }, (_, d) => Array.from({ length: 24 }, (_, h) => openFraction(d, h)).reduce((a, b) => a + b, 0)).reduce((a, b) => a + b, 0);
export const CLOSED_HOURS = 168 - OPEN_HOURS; // ≈ 142.33

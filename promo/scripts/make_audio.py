#!/usr/bin/env python3
"""Deterministic synth of the promo soundtrack (docs/plans/promo-video-remotion.md §3.4).

Everything is generated from oscillators and seeded noise: no samples, no third-party audio.
Run from promo/:  python3 scripts/make_audio.py   → public/audio/bgm.wav, public/audio/sfx/*.wav
"""
import os
import json
import wave

import numpy as np

SR = 48000
import sys

# `python3 scripts/make_audio.py` → main promo; `--video problem` → "The Problem" video (src/problem/timeline.json).
VIDEO = sys.argv[sys.argv.index("--video") + 1] if "--video" in sys.argv else "promo"
TL_PATH = {"promo": ("src", "timeline.json"), "problem": ("src", "problem", "timeline.json")}[VIDEO]
TL = json.load(open(os.path.join(os.path.dirname(__file__), "..", *TL_PATH)))
FPS = TL["fps"]
DUR = TL["duration"] / FPS
SEC = {k: v["from"] / FPS for k, v in TL["scenes"].items()}
BPM = 112
BEAT = 60 / BPM
BAR = BEAT * 4
RNG = np.random.default_rng(142)
OUT = os.path.join(os.path.dirname(__file__), "..", "public", "audio")
BGM_OUT = os.path.join(OUT, "bgm.wav") if VIDEO == "promo" else os.path.join(OUT, "problem", "bgm.wav")


def t_of(sec):
    return np.arange(int(sec * SR)) / SR


def note(name):
    names = {"C": -9, "C#": -8, "D": -7, "Eb": -6, "E": -5, "F": -4, "F#": -3, "G": -2, "Ab": -1, "A": 0, "Bb": 1, "B": 2}
    letter, octave = name[:-1], int(name[-1])
    return 440.0 * 2 ** ((names[letter] + 12 * (octave - 4)) / 12)


def onepole_lp(x, cutoff):
    """One-pole low-pass; cutoff may be a scalar or per-sample array (Hz)."""
    c = np.broadcast_to(np.asarray(cutoff, dtype=float), x.shape)
    a = 1 - np.exp(-2 * np.pi * c / SR)
    y = np.empty_like(x)
    acc = 0.0
    for i in range(len(x)):
        acc += a[i] * (x[i] - acc)
        y[i] = acc
    return y


def hp(x, cutoff):
    return x - onepole_lp(x, cutoff)


def add(buf, start_sec, sig, gain=1.0):
    i = int(start_sec * SR)
    if i >= len(buf):
        return
    n = min(len(sig), len(buf) - i)
    buf[i : i + n] += sig[:n] * gain


def env(n, attack, release, total=None):
    total = total or n / SR
    t = np.arange(n) / SR
    a = np.clip(t / max(attack, 1e-4), 0, 1)
    r = np.clip((total - t) / max(release, 1e-4), 0, 1)
    return a * r


# ---------------- instruments ----------------
def kick(len_s=0.42):
    t = t_of(len_s)
    f = 45 + 95 * np.exp(-t * 28)
    ph = 2 * np.pi * np.cumsum(f) / SR
    return np.sin(ph) * np.exp(-t * 7.5) + 0.25 * np.sin(ph * 2) * np.exp(-t * 30)


def hat(len_s=0.05):
    n = RNG.standard_normal(int(len_s * SR))
    return hp(n, 7000) * np.exp(-t_of(len_s) * 70)


def pad_chord(freqs, len_s):
    t = t_of(len_s)
    x = np.zeros_like(t)
    for f in freqs:
        for det in (-0.12, 0.0, 0.13):
            ff = f * 2 ** (det / 12)
            # softened saw: first 6 harmonics
            for h in range(1, 7):
                x += np.sin(2 * np.pi * ff * h * t + h) / (h * 1.4)
    x /= len(freqs) * 3 * 3
    return onepole_lp(x, 1400) * env(len(t), 0.6, 0.8)


def pluck(f, len_s=0.35, bright=1.0):
    t = t_of(len_s)
    x = sum(np.sin(2 * np.pi * f * h * t) * np.exp(-t * (9 + 6 * h)) / h for h in range(1, 5))
    return onepole_lp(x, 2500 * bright) * np.exp(-t * 6)


def sub(f, len_s):
    t = t_of(len_s)
    return np.sin(2 * np.pi * f * t) * env(len(t), 0.01, 0.08)


# ---------------- BGM ----------------
CHORDS = {
    "Dm9": ["D3", "F3", "A3", "C4", "E4"],
    "Bbmaj7": ["Bb2", "D3", "F3", "A3", "C4"],
    "Fadd9": ["F3", "A3", "C4", "G4"],
    "Csus": ["C3", "G3", "C4", "D4", "G4"],
}
ROOT = {"Dm9": "D2", "Bbmaj7": "Bb1", "Fadd9": "F2", "Csus": "C2"}
PROG = ["Dm9", "Bbmaj7", "Fadd9", "Csus"]
END = SEC["end"] + TL["local"]["endLogo"] / FPS  # logo hit


# Musical sections per scene (docs/plans/promo-video-remotion.md §3.4):
# hero=intro, board=light, custodian=groove, reserve=breakdown, swap/quasar=full groove, redeem=thin, end=tail.
SECTION_OF = {
    "promo": {"hero": "intro", "board": "board", "custodian": "custodian", "reserve": "reserve", "swap": "swap", "quasar": "quasar", "redeem": "redeem", "end": "end"},
    # problem: tension (closed week, overnight news, locked out) → full groove on the PulsarFi reveal.
    "problem": {"week": "intro", "news": "board", "locked": "reserve", "solution": "swap", "end": "end"},
}[VIDEO]


def section(sec):
    if sec >= END:
        return "end"
    current = "intro"
    for name, start in sorted(SEC.items(), key=lambda kv: kv[1]):
        if sec >= start:
            current = SECTION_OF[name]
    return current


def bgm():
    L = int(DUR * SR)
    pads, drums, bass, arp = (np.zeros(L) for _ in range(4))
    n_bars = int(np.ceil(DUR / BAR))
    for b in range(n_bars):
        start = b * BAR
        if start >= END:
            break
        ch = PROG[b % 4]
        length = min(BAR + 0.6, END - start + 2.5)
        add(pads, start, pad_chord([note(n) for n in CHORDS[ch]], length), 2.6)
        if section(start) in ("custodian", "swap", "quasar"):
            add(bass, start, sub(note(ROOT[ch]), min(BAR, END - start)), 0.5)
        # 16th arpeggio
        tones = CHORDS[ch]
        for s in range(16):
            ts = start + s * BEAT / 4
            if ts >= END:
                break
            sec = section(ts)
            if sec in ("intro", "reserve") and s % 4:
                continue
            bright = 1.6 if sec == "quasar" else 1.0
            f = note(tones[(s * 2 + b) % len(tones)]) * 2
            add(arp, ts, pluck(f, bright=bright), 0.16 if sec != "intro" else 0.3)
    # drums
    n_beats = int(DUR / BEAT) + 1
    for k in range(n_beats):
        ts = k * BEAT
        if ts >= END:
            break
        sec = section(ts)
        if sec in ("board", "custodian") and k % 2 == 0:
            add(drums, ts, kick(), 0.55 if sec == "board" else 0.65)
        if sec in ("swap", "quasar"):
            add(drums, ts, kick(), 0.7)
        if sec in ("board", "custodian", "swap", "quasar", "redeem"):
            add(drums, ts + BEAT / 2, hat(), 0.22)
            if sec in ("swap", "quasar"):
                add(drums, ts + BEAT / 4, hat(0.03), 0.09)
                add(drums, ts + 3 * BEAT / 4, hat(0.03), 0.09)
    # sidechain pump on pads/bass/arp during groove
    t = np.arange(L) / SR
    phase = (t % BEAT) / BEAT
    pump = 1 - 0.45 * np.exp(-phase * 9)
    groove = np.array([section(x) in ("custodian", "swap", "quasar") for x in t[:: SR // 100]])
    groove = np.repeat(groove, SR // 100)[:L].astype(float)
    groove = onepole_lp(groove, 4)
    duck = 1 - groove * (1 - pump)
    music = pads * duck + bass * duck + arp * (0.6 + 0.4 * duck) + drums
    # riser into the Execute Swap press
    r1 = SEC["swap"] + TL["local"]["swapExecute"] / FPS if VIDEO == "promo" else SEC["solution"]
    r0 = r1 - 2.1
    rl = r1 - r0
    rt = t_of(rl)
    noise = RNG.standard_normal(len(rt))
    riser = hp(onepole_lp(noise, 300 + 6000 * (rt / rl) ** 2), 200) * (rt / rl) ** 2 * 0.35
    sweep = np.sin(2 * np.pi * np.cumsum(220 + 660 * (rt / rl) ** 2) / SR) * (rt / rl) ** 3 * 0.08
    add(music, r0, riser + sweep)
    # simple stereo widening + room (two short delays)
    left = music + 0.18 * np.roll(music, int(0.023 * SR)) + 0.1 * np.roll(music, int(0.061 * SR))
    right = music + 0.18 * np.roll(music, int(0.031 * SR)) + 0.1 * np.roll(music, int(0.047 * SR))
    st = np.stack([left, right], 1)
    fade = np.clip((DUR - t) / 0.4, 0, 1)[:, None] * np.clip(t / 0.05, 0, 1)[:, None]
    return st * fade


# ---------------- SFX ----------------
def sfx_type(seed):
    r = np.random.default_rng(seed)
    t = t_of(0.045)
    n = hp(r.standard_normal(len(t)), 2500) * np.exp(-t * 160)
    tone = np.sin(2 * np.pi * (1800 + 400 * seed) * t) * np.exp(-t * 220) * 0.4
    return (n * 0.6 + tone) * 0.9


def sfx_flap():
    t = t_of(0.05)
    n = onepole_lp(RNG.standard_normal(len(t)), 3500) * np.exp(-t * 120)
    body = np.sin(2 * np.pi * 1150 * t) * np.exp(-t * 90) * 0.5
    return (n + body) * 0.8


def sfx_whoosh():
    L = 0.5
    t = t_of(L)
    n = RNG.standard_normal(len(t))
    cut = 400 + 5000 * np.sin(np.pi * t / L) ** 2
    bell = np.sin(np.pi * t / L) ** 2
    return hp(onepole_lp(n, cut), 150) * bell * 0.6


def sfx_pop():
    t = t_of(0.09)
    f = 300 + 420 * np.exp(-t * 60)
    return np.sin(2 * np.pi * np.cumsum(f) / SR) * np.exp(-t * 45) * 0.8


def sfx_click():
    t = t_of(0.06)
    a = hp(RNG.standard_normal(len(t)), 1800) * np.exp(-t * 260)
    b = np.sin(2 * np.pi * 2100 * t) * np.exp(-t * 140) * 0.5
    c = np.zeros_like(t)
    off = int(0.022 * SR)
    c[off:] = (hp(RNG.standard_normal(len(t) - off), 1200) * np.exp(-t[: len(t) - off] * 300)) * 0.5
    return a + b + c


def bell(f, len_s):
    t = t_of(len_s)
    return (np.sin(2 * np.pi * f * t) + 0.35 * np.sin(2 * np.pi * f * 2.76 * t) * np.exp(-t * 6)) * np.exp(-t * 4.5) * env(len(t), 0.004, 0.05)


def sfx_success():
    out = np.zeros(int(1.0 * SR))
    add(out, 0.0, bell(note("A5"), 0.9), 0.5)
    add(out, 0.09, bell(note("E6"), 0.9), 0.5)
    return out


def sfx_impact():
    L = 2.4
    t = t_of(L)
    f = 38 + 70 * np.exp(-t * 18)
    boom = np.sin(2 * np.pi * np.cumsum(f) / SR) * np.exp(-t * 2.2)
    shimmer = hp(RNG.standard_normal(len(t)), 6000) * np.exp(-t * 3.0) * 0.12
    chord = sum(bell(note(n), L) for n in ("D5", "A5", "E6")) * 0.12
    return boom * 0.9 + shimmer + chord


# ---------------- write ----------------
def write(path, sig, peak_db=-1.0):
    sig = np.asarray(sig, dtype=float)
    if sig.ndim == 1:
        sig = np.stack([sig, sig], 1)
    peak = np.max(np.abs(sig)) or 1.0
    sig = sig / peak * 10 ** (peak_db / 20)
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with wave.open(path, "wb") as w:
        w.setnchannels(2)
        w.setsampwidth(2)
        w.setframerate(SR)
        w.writeframes((sig * 32767).astype("<i2").tobytes())
    print("wrote", os.path.relpath(path), f"{len(sig) / SR:.2f}s")


if __name__ == "__main__":
    write(BGM_OUT, bgm(), -1.0)
    if VIDEO != "promo":
        sys.exit(0)
    for i in range(3):
        write(os.path.join(OUT, "sfx", f"type{i + 1}.wav"), sfx_type(i), -3.0)
    write(os.path.join(OUT, "sfx", "flap.wav"), sfx_flap(), -3.0)
    write(os.path.join(OUT, "sfx", "whoosh.wav"), sfx_whoosh(), -3.0)
    write(os.path.join(OUT, "sfx", "pop.wav"), sfx_pop(), -3.0)
    write(os.path.join(OUT, "sfx", "click.wav"), sfx_click(), -1.0)
    write(os.path.join(OUT, "sfx", "success.wav"), sfx_success(), -1.0)
    write(os.path.join(OUT, "sfx", "impact.wav"), sfx_impact(), -1.0)

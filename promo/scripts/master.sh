#!/usr/bin/env bash
# Loudness master for social: −14 LUFS integrated, −1 dBTP after AAC (loudnorm aims −2 dBTP for codec headroom; two-pass EBU R128 loudnorm). Video stream is copied.
set -euo pipefail
for f in "$@"; do
  m=$(ffmpeg -hide_banner -i "$f" -af loudnorm=I=-14:TP=-2:LRA=11:print_format=json -f null - 2>&1 | sed -n '/^{/,/^}/p')
  get() { echo "$m" | sed -n "s/.*\"$1\" : \"\(.*\)\".*/\1/p"; }
  tmp="${f%.mp4}.tmp.mp4"
  ffmpeg -hide_banner -loglevel error -y -i "$f" -c:v copy -c:a aac -b:a 192k -ar 48000 \
    -af "loudnorm=I=-14:TP=-2:LRA=11:measured_I=$(get input_i):measured_TP=$(get input_tp):measured_LRA=$(get input_lra):measured_thresh=$(get input_thresh):offset=$(get target_offset):linear=true,alimiter=limit=0.794:level=disabled:attack=1:release=50" \
    "$tmp"
  mv "$tmp" "$f"
  echo "mastered $f"
done

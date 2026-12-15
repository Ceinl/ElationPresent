#!/bin/sh
# The input is a complete, unmodified sequence of native Elation exposures.
set -eu
if [ "$#" -ne 2 ]; then
  echo 'Usage: ./package.sh FRAME_DIRECTORY OUTPUT.mp4' >&2
  exit 2
fi
case "${SHOT:-pop}" in
 pop) count=120 ;;
 dance) count=96 ;;
 *) echo 'SHOT must be pop or dance' >&2; exit 1 ;;
esac
i=0
while [ "$i" -lt "$count" ]; do
  test -s "$1/$(printf '%04d' "$i").png" || { echo "Missing exposure $i" >&2; exit 1; }
  i=$((i+1))
done
ffmpeg -hide_banner -loglevel error -n -framerate 30 -start_number 0 \
  -i "$1/%04d.png" -frames:v "$count" -an -c:v libx264 -preset slow -crf 16 \
  -pix_fmt yuv420p -movflags +faststart "$2"

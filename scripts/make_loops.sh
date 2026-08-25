#!/bin/bash
# Seamless 1080p30 loops from mixkit sources for SANJAYA backgrounds.
FF=/home/user/bin/ffmpeg
IN=/tmp/vids
OUT=/home/user/SANJAYA-v10/site/assets/video
mkdir -p "$OUT"
set -e

gen() { # name src cap
  local name="$1" src="$2" cap="$3"
  local dur body off
  dur=$(ffprobe -v error -show_entries format=duration -of csv=p=0 "$src" 2>/dev/null || /home/user/bin/ffprobe -v error -show_entries format=duration -of csv=p=0 "$src")
  dur=$(python3 -c "print(min($cap, $dur))")
  body=$(python3 -c "print(max(4, $dur - 2))")
  off=$(python3 -c "print($body - 2)")
  echo "== $name (cap ${dur}s, body ${body}s, offset ${off}s)"
  $FF -y -loglevel error -i "$src" -t "$dur" -an \
    -filter_complex "[0:v]scale=1920:1080:force_original_aspect_ratio=increase,crop=1920:1080,fps=30,format=yuv420p,settb=AVTB,split[b][h];\
[b]trim=start=2,setpts=PTS-STARTPTS,fps=30[body];\
[h]trim=duration=2,setpts=PTS-STARTPTS,fps=30[head];\
[body][head]xfade=transition=fade:duration=2:offset=$off[out]" \
    -map "[out]" -c:v libx264 -crf 27 -preset medium -profile:v high -pix_fmt yuv420p \
    -movflags +faststart "$OUT/$name.mp4"
  echo "   -> $OUT/$name.mp4 $(du -h $OUT/$name.mp4 | cut -f1)"
}

gen hero   "$IN/hero.mp4"   14
gen m01    "$IN/m01.mp4"    24
gen m02    "$IN/m02.mp4"    20
gen m03    "$IN/m03.mp4"    13
gen m04    "$IN/m04.mp4"    6
gen m05    "$IN/m05.mp4"    20
gen cases  "$IN/cases.mp4"  14
echo "ALL_LOOPS_DONE"
du -sh "$OUT"

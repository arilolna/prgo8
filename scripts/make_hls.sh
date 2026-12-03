#!/usr/bin/env sh
# Генерує HLS у каталозі hls/. Використання:
#   ./scripts/make_hls.sh [input.mp4]
# Без аргументу створюється 15-секундний тестовий ролик.
set -e
mkdir -p hls
if [ -n "$1" ]; then
  ffmpeg -y -i "$1" -c:v copy -c:a copy -hls_time 3 -hls_list_size 0 \
    -hls_segment_filename "hls/segment_%03d.ts" hls/playlist.m3u8
else
  ffmpeg -y -f lavfi -i "testsrc=duration=15:size=640x360:rate=25" \
    -f lavfi -i "sine=frequency=440:duration=15" \
    -c:v libx264 -pix_fmt yuv420p -g 75 -keyint_min 75 -sc_threshold 0 -c:a aac \
    -hls_time 3 -hls_list_size 0 \
    -hls_segment_filename "hls/segment_%03d.ts" hls/playlist.m3u8
fi

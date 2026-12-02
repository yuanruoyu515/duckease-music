#!/bin/sh
# Render the README notice banner (assets/brand/notice.html) to 2x PNGs,
# one per language and theme, with a transparent background.
set -eu
cd "$(dirname "$0")/.."
chrome="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
page="file://$(pwd)/assets/brand/notice.html"
for v in zh-light zh-dark en-light en-dark; do
	"$chrome" --headless=new --disable-gpu --hide-scrollbars --allow-file-access-from-files \
		--force-device-scale-factor=2 --default-background-color=00000000 \
		--window-size=1280,100 --virtual-time-budget=2000 \
		--screenshot="assets/brand/notice-$v.png" "$page#$v" 2>/dev/null
done
ls -l assets/brand/notice-*.png

#!/usr/bin/env bash
# Genera versiones recortadas y redimensionadas (webp/avif + fallback) de assets/ en static/img/.
# Los originales de assets/ no se tocan. Requiere ImageMagick 7 (magick) y avifenc.
set -euo pipefail
cd "$(dirname "$0")/.."
out=static/img
mkdir -p "$out"

# nombre  recorte(WxH+X+Y, "-" = sin recorte)  anchos  fallback
gen() {
  local name=$1 crop=$2 widths=$3 fb=$4 src
  src=$(ls assets/"$name".* | head -1)
  for w in $widths; do
    local base="$out/$name-$w" tmp
    tmp=$(mktemp --suffix=.png)
    if [ "$crop" = "-" ]; then
      magick "$src" -resize "${w}x" -strip "$tmp"
    else
      magick "$src" -crop "$crop" +repage -resize "${w}x" -strip "$tmp"
    fi
    magick "$tmp" -quality 80 -define webp:alpha-quality=90 "$base.webp"
    avifenc -q 60 -s 6 "$tmp" "$base.avif" >/dev/null
    if [ "$w" = "${widths%% *}" ]; then
      case $fb in
        jpg) magick "$tmp" -quality 78 -interlace Plane "$base.jpg" ;;
        png) magick "$tmp" -colors 255 -define png:compression-level=9 -define png:exclude-chunks=date,time "$base.png" ;;
      esac
    fi
    rm -f "$tmp"
  done
}

# Ambos gatos comparten exactamente el mismo recorte para poder superponerlos.
gen gato-ojos-abiertos        1293x1399+609+55 "400 800"  png
gen gato-ojos-cerrados        1293x1399+609+55 "400 800"  png
gen gato-con-chispita-bufanda 974x1419+879+48  "360 720"  png
gen muneco-nieve-bufanda      872x1405+908+54  "360 720"  png
gen arbol-con-nieve           1241x1394+709+58 "360 720"  png
gen Regalos                   2569x639+43+462  "800 1600" png
gen trineo                    1276x873+717+338 "400 800"  png
gen montana-fondo             -                "704 1408" jpg
gen logo                      1965x813+41+617  "80 160"   png

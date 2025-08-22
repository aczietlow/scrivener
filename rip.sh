#!/usr/bin/env bash

OUTPUT_DIR="${HOME}/Videos/srv"
DESTINATION_DIR="${HOME}/Videos/Rips"

# Check if tray is closed and disk has loaded
if findmnt -n /dev/sr0 >/dev/null; then
  echo "Ripping MKV container"
  DISCNAME=$(makemkvcon -r info disc:0 | grep DRV:0 | cut -d',' -f6 | tr -d '"')
  mkdir -p "$DESTINATION_DIR/$DISCNAME"
  # ignore non-english audio channels, and only rip the main title
  makemkvcon mkv disc:0 all "$DESTINATION_DIR/$DISCNAME" --minlength=1800 --progress=-stdout

  # TODO: get makemkv conf file ~/.MakeMKV/settings.conf

  eject

  # Optional: rename & move into Jellyfin library with FileBot
  echo "Renaming with filebot"

  filebot -script fn:amc $DESTINATION_DIR \
  --output $OUTPUT_DIR \
  --action move \
  --conflict auto -non-strict \
  --def movieFormat="Movies/{n} ({y})/{n} ({y})" \
        seriesFormat="TV Shows/{n}/Season {s.pad(2)}/{n} - S{s.pad(2)}E{e.pad(2)} - {t}" \
  --def clean=y \
  --def unsorted=y

else
  echo "No disc is mounted, please check the cd tray"
fi


### demo AMC command
# filebot -script fn:amc ~/Videos/Rips \
# --output ~/Videos/srv \
# --action move \
# --conflict auto \
# --def movieFormat="Movies/{n} ({y})/{n} ({y})" \
#       seriesFormat="TV Shows/{n}/Season {s.pad(2)}/{n} - S{s.pad(2)}E{e.pad(2)} - {t}" \
  # --def clean=y \
  # --def unsorted=y


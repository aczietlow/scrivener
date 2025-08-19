#!/usr/bin/env bash

OUTPUT_DIR="${HOME}/Videos/srv"

DISCNAME=$(makemkvcon -r info disc:0 | grep DRV:0 | cut -d',' -f6 | tr -d '"')
mkdir -p "${HOME}/Videos/Rips/$DISCNAME"
# ignore non-english audio channels, and only rip the main title
makemkvcon mkv disc:0 all "${HOME}/Videos/Rips/$DISCNAME" --minlength=1800 --progress=-stdout

# TODO: get makemkv conf file ~/.MakeMKV/settings.conf

eject

# Optional: rename & move into Jellyfin library with FileBot
# TODO: change the action to "move"
if command -v filebot >/dev/null 2>&1; then
  echo "Renaming with filebot"
  filebot -script fn:amc ~/Videos/Rips \
  --output $OUTPUT_DIR \
  --action move \
  --conflict auto -non-strict \
  --def movieFormat="Movies/{n} ({y})/{n} ({y})" \
        seriesFormat="TV Shows/{n}/Season {s.pad(2)}/{n} - S{s.pad(2)}E{e.pad(2)} - {t}"

else
  echo "==> FileBot not installed; cleaned files...."
fi

### demo AMC command
# filebot -script fn:amc ~/Videos/Rips \
# --output ~/Videos/srv \
# --action move \
# --conflict auto \
# --def movieFormat="Movies/{n} ({y})/{n} ({y})" \
#       seriesFormat="TV Shows/{n}/Season {s.pad(2)}/{n} - S{s.pad(2)}E{e.pad(2)} - {t}"


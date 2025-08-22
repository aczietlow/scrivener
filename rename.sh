#!/usr/bin/env bash


OUTPUT_DIR="${HOME}/Videos/srv"
UNSORTED_DIR="${HOME}/Videos/srv/Unsorted"


echo "Renaming with filebot"

filebot -script fn:amc $UNSORTED_DIR \
--output $OUTPUT_DIR \
--action move \
--conflict auto -non-strict \
--def movieFormat="Movies/{n} ({y})/{n} ({y})" \
      seriesFormat="TV Shows/{n}/Season {s.pad(2)}/{n} - S{s.pad(2)}E{e.pad(2)} - {t}" \
--def clean=y


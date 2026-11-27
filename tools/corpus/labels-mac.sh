#!/bin/sh
# Etykiety numeracji według Worda dla macOS (czarna skrzynka): dla dokumentów próbnych z docx/testdata/probes/numbering
# zapisuje obok pliki *.labels.txt, z którymi porównuje się TestNumberingAgainstWord. Praca idzie przez kontener
# Worda, bo piaskownica nie pozwala mu czytać skądinąd bez pytania.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
dir="$root/docx/testdata/probes/numbering"
box="$HOME/Library/Group Containers/UBF8T346G9.Office/godocxgo-labels"
rm -rf "$box"
mkdir -p "$box"
cp "$dir"/*.docx "$box/"
xattr -c "$box"/*
version=$(osascript "$here/labels-mac.applescript" "$box")
cp "$box"/*.labels.txt "$dir/"
printf 'Word for Mac %s, %s\n' "$version" "$(date +%Y-%m-%d)" > "$dir/labels.log"
rm -rf "$box"

#!/bin/sh
# Etykiety numeracji według Worda dla macOS (czarna skrzynka): dla dokumentów próbnych z docx/testdata/probes/numbering
# i dla dokumentów korpusu własnego zapisuje obok pliki *.labels.txt (wiersz „etykieta<TAB>tekst” na akapit),
# z którymi porównują się TestNumberingAgainstWord i TestCorpusLabelsAgainstWord. Praca idzie przez kontener Worda,
# bo piaskownica nie pozwala mu czytać skądinąd bez pytania. Przed uruchomieniem Word nie może mieć otwartych
# dokumentów o tych samych nazwach.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
box="$HOME/Library/Group Containers/UBF8T346G9.Office/godocxgo-labels"
version=""
for dir in docx/testdata/probes/numbering testdata/corpus/word-win testdata/corpus/word-mac testdata/corpus/libreoffice; do
  rm -rf "$box"
  mkdir -p "$box"
  cp "$root/$dir"/*.docx "$box/"
  xattr -c "$box"/*
  version=$(osascript "$here/labels-mac.applescript" "$box")
  for f in "$box"/*.labels.txt; do
    # znaczniki końca komórki i wiersza tabeli (U+0007) oraz znaki CR z treści nie należą do etykiet
    tr -d '\007\r' < "$f" > "$root/$dir/$(basename "$f")"
  done
  printf 'Word for Mac %s, %s\n' "$version" "$(date +%Y-%m-%d)" > "$root/$dir/labels.log"
done
rm -rf "$box"

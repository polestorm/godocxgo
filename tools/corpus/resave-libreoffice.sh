#!/bin/sh
# Wariant „LibreOffice”: dokumenty z testdata/corpus/word-win otwarte i zapisane ponownie jako DOCX przez
# LibreOffice bez okna, z osobnym, pustym profilem (żadnych danych użytkownika, żadnego wpływu na jego ustawienia).
set -eu
root=$(cd "$(dirname "$0")/../.." && pwd)
out="$root/testdata/corpus/libreoffice"
profile=$(mktemp -d)
trap 'rm -rf "$profile"' EXIT
mkdir -p "$out"
soffice "-env:UserInstallation=file://$profile" --headless --norestore \
  --convert-to 'docx:MS Word 2007 XML' --outdir "$out" "$root"/testdata/corpus/word-win/*.docx >/dev/null
printf '%s, %s\n' "$(soffice --version | head -1)" "$(date +%Y-%m-%d)" > "$out/build.log"

#!/bin/sh
# Wariant „Word dla macOS”: otwiera dokumenty z testdata/corpus/word-win i zapisuje je ponownie Wordem na Macu
# do testdata/corpus/word-mac. Praca idzie przez kontener Worda, bo piaskownica nie pozwala mu pisać gdzie indziej.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
box="$HOME/Library/Group Containers/UBF8T346G9.Office/godocxgo-corpus"
rm -rf "$box"
mkdir -p "$box/in" "$box/out" "$root/testdata/corpus/word-mac"
cp "$root"/testdata/corpus/word-win/*.doc[xm] "$box/in/"
xattr -c "$box"/in/*
osascript "$here/resave-mac.applescript" "$box/in" "$box/out" > "$box/version.txt"
cp "$box"/out/*.doc[xm] "$root/testdata/corpus/word-mac/"
xattr -c "$root"/testdata/corpus/word-mac/*
printf 'Word for Mac %s, %s\n' "$(cut -d: -f1 "$box/version.txt")" "$(date +%Y-%m-%d)" > "$root/testdata/corpus/word-mac/build.log"
rm -rf "$box"

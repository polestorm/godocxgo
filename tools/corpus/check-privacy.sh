#!/bin/sh
# Sprawdza, czy pliki korpusu nie niosą danych osobowych autora: nazwy konta, identyfikatora konta Microsoft,
# ścieżek katalogu domowego. Dodatkowe zakazane napisy (np. własne nazwisko) podaje się w zmiennej
# GODOCXGO_FORBIDDEN jako wyrażenie regularne; nie wpisujemy ich do repozytorium.
# Dozwoleni autorzy: Autor Testowy, Anna Przykładowa, Jan Testowy, Autor (po usunięciu danych osobistych).
set -eu
root=$(cd "$(dirname "$0")/../.." && pwd)
bad=0
pattern='providerId="(Windows Live|AD)"|/Users/|\\\\Mac\\|C:\\Users|live\.com|@[a-z0-9-]+\.(pl|com)'
[ -n "${GODOCXGO_FORBIDDEN:-}" ] && pattern="$pattern|$GODOCXGO_FORBIDDEN"
for f in "$root"/testdata/corpus/*/*.doc[xm]; do
  unzip -Z1 "$f" | grep -E '\.(xml|rels)$' | grep -v 'Content_Types' | while read -r part; do
    if unzip -p "$f" "$part" | LC_ALL=C grep -a -qiE "$pattern"; then echo "DANE OSOBOWE? $f: $part"; fi
  done
  authors=$(unzip -p "$f" 'word/*.xml' 'docProps/core.xml' 2>/dev/null |
    LC_ALL=C grep -a -oE '(w:author|w15:author)="[^"]*"|<(dc:creator|cp:lastModifiedBy)>[^<]+' |
    sed -E 's/^[^"]*"//; s/"$//; s/^<[^>]*>//' | sort -u |
    grep -vxE 'Autor Testowy|Anna Przykładowa|Jan Testowy|Autor' || true)
  [ -n "$authors" ] && echo "NIEZNANY AUTOR w $f: $authors"
done | tee /dev/stderr | grep -q . && bad=1
[ "$bad" -eq 0 ] && echo "korpus: brak danych osobowych" || exit 1

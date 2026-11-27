#!/usr/bin/env python3
"""Buduje testdata/sources.json: listy plików DOCX z publicznych zbiorów, przypięte commitem albo sumą.

Uruchamiane ręcznie przy zmianie przypięć (python3 -I tools/fetch/gen-manifest.py, z katalogu głównego).
Sumy SHA-256 plików już zapisane w manifeście zostają; nowe dopisuje `fetch -record` przy pierwszym pobraniu.
Pyta publiczne API GitHuba (bez logowania, kilkanaście zapytań) i API Sejmu.
"""
import http.client
import json
import os
import time
import urllib.error
import urllib.parse
import urllib.request

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
MANIFEST = os.path.join(ROOT, "testdata", "sources.json")
EXT = (".docx", ".docm", ".dotx", ".dotm")

# (nazwa, repozytorium, commit, katalogi, licencja i uwagi)
GITHUB = [
    ("open-xml-sdk", "dotnet/Open-XML-SDK", "431ab05cf160248cc3885a4a766026d4f8243792",
     ["test/DocumentFormat.OpenXml.Tests.Assets/assets"],
     "Zasoby testów Open XML SDK. Licencja repozytorium: MIT (.NET Foundation and Contributors); pliki Microsoftu."),
    ("open-xml-powertools", "OfficeDev/Open-Xml-PowerTools", "vNext", ["TestFiles"],
     "Pliki testowe Open-Xml-PowerTools (repozytorium zarchiwizowane). Licencja repozytorium: MIT; pochodzenie "
     "pojedynczych plików nieopisane."),
    ("python-docx", "python-openxml/python-docx", "e45454602b53e8e572b179ccf1c91093ec9f4ed7",
     ["tests/test_files", "features/steps/test_files"],  # podkatalogi: tests, steps
     "Pliki testowe python-docx. Licencja: MIT (Steve Canny). Bierzemy tylko dokumenty; kodu nie czytamy."),
    ("apache-poi", "apache/poi", "f63b77bb7497d950073969f9d418f2270dd87edd", ["test-data/document"],
     "Dokumenty testowe Apache POI. Licencja repozytorium: Apache 2.0; pliki z numerami zgłoszeń to załączniki "
     "użytkowników. Tylko do odporności (K5), bez wzorców wyniku. Zawiera pliki celowo uszkodzone."),
    ("apache-tika", "apache/tika", "bc502d9c81ae0cfea8c223bb907c5b61c4bc2133",
     ["tika-parsers/tika-parsers-standard/tika-parsers-standard-modules/tika-parser-microsoft-module/"
      "src/test/resources/test-documents"],
     "Dokumenty testowe Apache Tika (moduł Microsoft). Licencja repozytorium: Apache 2.0; pochodzenie plików "
     "nieopisane. Jedyne źródło z wynikiem WPS Office. Tylko do odporności."),
    ("libreoffice", "LibreOffice/core", "d4620e97689856a7cdecd6bcf649cc89a6849128",
     ["sw/qa/extras/ooxmlexport/data", "sw/qa/extras/ooxmlimport/data"],
     "Dokumenty testowe LibreOffice Writer (import i eksport OOXML). Licencja repozytorium: MPL 2.0; większość "
     "plików to załączniki zgłoszeń. Tylko do odporności."),
]

# Pojedyncze pliki urzędowe: adres bez wersji, więc przypięte sumą; mogą zniknąć.
SINGLE = [
    ("gov-pl", "Formularze i instrukcje z gov.pl: materiały urzędowe (art. 4 prawa autorskiego). Adresy bez wersji.", [
        ("wniosek-o-dofinansowanie.docx", "https://www.gov.pl/attachment/139e2613-61f5-40b2-a995-ff88d9f8fafc",
         "7aa0d9f38021c055f36b7870b6af5c7ac161edf0096cb545c2af2b6ba8e5501d"),
        ("wniosek-wykaz-prac-legislacyjnych.docx", "https://www.gov.pl/attachment/5007767c-600e-43e5-866c-5bfe2c983fbb",
         "5cad2f93f366814d72d6d4ceeae32b81a837fa1a6f638b4f8d01efa7ec23a592"),
        ("wniosek-wymiana-zaswiadczenia.docx", "https://www.gov.pl/attachment/ae2c02e9-52aa-4e0d-a212-9d40535d82ec",
         "ea0e7d49efaa7083d8d2e10bc55748f1cd7134440cd4d1e1d69f473e0fa6a3a8"),
        ("instrukcja-e-uslugi.docx", "https://www.gov.pl/attachment/a723e426-2e1b-45ed-b560-b9702a1dd0c8",
         "0ebc007bf8c9e0413d2c487cc7a59ec84341e5ebfd33572bfdc877d1697f4948"),
    ]),
    ("fedramp", "Szablony FedRAMP (rząd USA). Adresy bez wersji, zmieniały się.", [
        ("ssp-baseline.docx", "https://www.fedramp.gov/resources/templates/"
         "FedRAMP-High-Moderate-Low-LI-SaaS-Baseline-System-Security-Plan-(SSP).docx",
         "e05d7fb0021cf42f7fe15eed5c21362e99a0182ccb6f428b1015babc59226c48"),
        ("sap-template.docx", "https://www.fedramp.gov/resources/templates/"
         "FedRAMP-Security-Assessment-Plan-(SAP)-Template.docx",
         "4d2f79e0577cb52a34e2eff1aad0290585c6e0af1ac1f6468d6ef0cba7fc6aae"),
        ("ssp-appendix-a-high.docx", "https://www.fedramp.gov/resources/templates/"
         "SSP-Appendix-A-High-FedRAMP-Security-Controls.docx",
         "c1b93b66d8109b761490a849030d83b8415f4401512edbea6b8f780c098993c5"),
    ]),
]

SEJM_TERM = 10
SEJM_SAMPLE = 150  # co k-ty załącznik .docx, równo po całej kadencji


def get_json(url):
    headers = {"User-Agent": "testdata-fetch", "Accept": "application/json"}
    # Bez logowania GitHub pozwala na 60 zapytań na godzinę; GITHUB_TOKEN podnosi limit (tylko dla api.github.com).
    if url.startswith("https://api.github.com/") and os.environ.get("GITHUB_TOKEN"):
        headers["Authorization"] = "Bearer " + os.environ["GITHUB_TOKEN"]
    for attempt in range(4):
        try:
            req = urllib.request.Request(url, headers=headers)
            with urllib.request.urlopen(req, timeout=120) as r:
                return json.load(r)
        except (http.client.HTTPException, urllib.error.URLError, TimeoutError) as e:
            if isinstance(e, urllib.error.HTTPError) or attempt == 3:
                raise SystemExit(f"{url}: {e}")
            time.sleep(3 * (attempt + 1))


def safe(path):
    return path and "\\" not in path and ":" not in path and not any(p in ("", ".", "..") for p in path.split("/"))


def main():
    old = {}
    if os.path.exists(MANIFEST):
        with open(MANIFEST, encoding="utf-8") as f:
            for s in json.load(f).get("sets", []):
                for fl in s.get("files", []):
                    old[(s["name"], fl["path"], fl["urls"][0])] = fl.get("sha256", "")
                if s.get("kind") != "files":
                    old[s["name"]] = s

    def entry(name, path, url, sha=""):
        return {"path": path, "urls": [url], "sha256": sha or old.get((name, path, url), "")}

    sets = []
    for name, repo, ref, dirs, note in GITHUB:
        commit = get_json(f"https://api.github.com/repos/{repo}/commits/{ref}")["sha"]
        files = []
        for d in dirs:
            tree = get_json(f"https://api.github.com/repos/{repo}/git/trees/{commit}:{urllib.parse.quote(d)}?recursive=1")
            if tree.get("truncated"):
                raise SystemExit(f"{repo}:{d}: tree truncated")
            # przy kilku katalogach podkatalogiem jest przedostatni składnik ścieżki (ostatni bywa wspólny: data)
            sub = d.split("/")[-2] if len(dirs) > 1 else ""
            for t in tree["tree"]:
                if t["type"] != "blob" or not t["path"].lower().endswith(EXT):
                    continue
                rel = (sub + "/" if sub else "") + t["path"]
                if not safe(rel):
                    print(f"pominięto (nazwa): {repo}:{d}/{t['path']}")
                    continue
                url = f"https://raw.githubusercontent.com/{repo}/{commit}/" + urllib.parse.quote(f"{d}/{t['path']}")
                files.append(entry(name, rel, url))
        files.sort(key=lambda e: e["path"])
        sets.append({"name": name, "kind": "files", "dest": f"testdata/fetched/{name}",
                     "note": f"{note} Źródło: github.com/{repo}, commit {commit}.", "files": files})
        print(f"{name}: {len(files)} plików")

    prints = get_json(f"https://api.sejm.gov.pl/sejm/term{SEJM_TERM}/prints")
    att = []
    for p in sorted(prints, key=lambda p: (len(p["number"]), p["number"])):
        for a in p.get("attachments", []):
            if a.lower().endswith(".docx") and safe(a):
                att.append((p["number"], a))
    step = max(1, len(att) // SEJM_SAMPLE)
    files = [entry("sejm", f"{n}/{a}",
                   f"https://api.sejm.gov.pl/sejm/term{SEJM_TERM}/prints/{urllib.parse.quote(n)}/{urllib.parse.quote(a)}")
             for n, a in att[::step]]
    sets.append({"name": "sejm", "kind": "files", "dest": "testdata/fetched/sejm",
                 "note": f"Druki Sejmu RP {SEJM_TERM}. kadencji z api.sejm.gov.pl: materiały urzędowe (art. 4 prawa "
                         f"autorskiego). Próba: co {step}. z {len(att)} załączników .docx. Adresy bez wersji.",
                 "files": files})
    print(f"sejm: {len(files)} z {len(att)}")

    for name, note, items in SINGLE:
        sets.append({"name": name, "kind": "files", "dest": f"testdata/fetched/{name}", "note": note,
                     "files": [entry(name, p, u, sha) for p, u, sha in items]})

    ecma = old.get("ecma-376-1") or {
        "name": "ecma-376-1", "kind": "zip-docx", "dest": "testdata/fetched/ecma-376-1",
        "note": "ECMA-376 wydanie 1 (2006) w DOCX: 5 części normy, w tym część 4 (ponad 5000 stron). Prawa Ecma: "
                "wolno kopiować bez zmian z notą; pobieramy z witryny Ecma, nie rozprowadzamy.",
        "url": "https://ecma-international.org/wp-content/uploads/ECMA-376_1st_edition_december_2006.zip",
        "sha256": "c8b695305ef2d6acf277af04e4eeac8453ff4c7b4f70a33fb28f6465001458f7",
    }
    sets.append(ecma)

    xsd = old.get("ecma-376-4-xsd") or {
        "name": "ecma-376-4-xsd", "kind": "zip-xsd", "dest": "testdata/fetched/ecma-376-4-xsd",
        "note": "Schematy XSD ECMA-376 wydanie 5 (2016), część 4 (Transitional): źródło inwentarza elementów "
                "(tools/inventory). Prawa Ecma jak wyżej: pobieramy z witryny Ecma, nie rozprowadzamy.",
        "url": "https://ecma-international.org/wp-content/uploads/ECMA-376-4_5th_edition_december_2016.zip",
        "sha256": "",
    }
    sets.append(xsd)

    out = {"note": "Publiczne zbiory DOCX pobierane narzędziem tools/fetch do testdata/fetched/ (poza repozytorium). "
                   "Plik buduje tools/fetch/gen-manifest.py; opis i licencje: testdata/README.md.",
           "sets": sets}
    with open(MANIFEST, "w", encoding="utf-8") as f:
        json.dump(out, f, ensure_ascii=False, indent=2)
        f.write("\n")


if __name__ == "__main__":
    main()

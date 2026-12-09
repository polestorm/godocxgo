# Test log

A record of releases, fuzzing campaigns and test-corpus runs, newest last. Entries are appended, never corrected; a
later entry says what changed. Earlier short fuzzing runs on a workstation (2026-11-29 and 2026-11-30) are in the
journal of [fuzzing.md](fuzzing.md) (in Polish), which also lists every fuzzer and what it checks.

Core hours are the wall-clock time of a fuzzer multiplied by its worker processes, each with a core of its own.

## Releases

None yet. The first release, v0.1.0, waits for a fuzzing campaign without failures on the release candidate
(acceptance criterion K5: 24 hours in total) and for a trial by a first consumer.

## Fuzzing campaigns

### 2026-12-03, commit `09ec6de`, station M6

Apple M6 (12 cores: 6 performance, 6 efficiency), darwin/arm64, Go 1.26. Three fuzzers at once, 2 worker processes
each, planned 8 h 10 min each (`tools/fuzz/run.sh`); binaries built with `-fuzz=Fuzz`, every log starts with
"gathering baseline coverage".

| Fuzzer | From | To | Wall clock | Processes | Core hours | Executions | New inputs | Result |
|---|---|---|---|---|---|---|---|---|
| `FuzzRead` (`docx`) | 2026-12-03 13:11 | 2026-12-03 21:21 | 8 h 10 min | 2 | 16.3 | 305,060,889 | 2,401 | ok |
| `FuzzZipPackage` (`internal/opc`) | 2026-12-03 13:11 | 2026-12-03 21:21 | 8 h 10 min | 2 | 16.3 | 1,482,791,001 | 468 | ok |
| `FuzzWrite` (`mdwriter`) | 2026-12-03 13:11 | 2026-12-03 14:46 | 1 h 35 min | 2 | 3.2 | 14,795,987 | 1,130 | **failure** |

Failure: the Markdown contained the control character U+007F, taken unchanged from the level text of a numbering
definition (`w:lvlText w:val="\x7f"`) written as a label. Input kept as a regression case:
`mdwriter/testdata/fuzz/FuzzWrite/244a9ecf9a1d4db8`. Fixed after the campaign: a control character in a label is
written as a space, like in paragraph text (requirement MD-003). The campaign does not count towards K5, because the
fix changes the library; a new campaign runs on the fixed commit.

### 2026-12-05, commit `8619229`, station M5 Pro

Apple M5 Pro (15 cores), darwin/arm64, Go 1.26. Three fuzzers at once, 2 worker processes each, 8 h 10 min each
(`tools/fuzz/run.sh`); binaries built with `-fuzz=Fuzz`, every log starts with "gathering baseline coverage". The
library code is the same as in the release candidate; the campaign counts towards K5 (24.5 hours in total).

| Fuzzer | From | To | Wall clock | Processes | Core hours | Executions | New inputs | Result |
|---|---|---|---|---|---|---|---|---|
| `FuzzRead` (`docx`) | 2026-12-05 13:42 | 2026-12-05 21:52 | 8 h 10 min | 2 | 16.3 | 277,747,855 | 2,350 | ok |
| `FuzzZipPackage` (`internal/opc`) | 2026-12-05 13:42 | 2026-12-05 21:52 | 8 h 10 min | 2 | 16.3 | 1,108,594,425 | 504 | ok |
| `FuzzWrite` (`mdwriter`) | 2026-12-05 13:42 | 2026-12-05 21:52 | 8 h 10 min | 2 | 16.3 | 127,468,968 | 1,779 | ok |

No failures. In total 24.5 hours of wall clock and 49 core hours; the longest wall-clock run of one fuzzer is
8 h 10 min.

### 2026-12-08, commit `f33228d`, station M5 Pro

Apple M5 Pro (15 cores), darwin/arm64, Go 1.26. Three fuzzers at once, 2 worker processes each, 8 h 10 min each
(`tools/fuzz/run.sh`); binaries built with `-fuzz=Fuzz`, every log starts with "gathering baseline coverage". The
campaign repeats K5 after a change of the library (a symbol character `w:sym` in an ordinary font read as Unicode);
the library code is the same as in the release candidate, so it counts towards K5 (24.5 hours in total).

| Fuzzer | From | To | Wall clock | Processes | Core hours | Executions | New inputs | Result |
|---|---|---|---|---|---|---|---|---|
| `FuzzRead` (`docx`) | 2026-12-08 03:17 | 2026-12-08 11:27 | 8 h 10 min | 2 | 16.3 | 293,881,330 | 2,290 | ok |
| `FuzzZipPackage` (`internal/opc`) | 2026-12-08 03:17 | 2026-12-08 11:27 | 8 h 10 min | 2 | 16.3 | 1,122,027,636 | 478 | ok |
| `FuzzWrite` (`mdwriter`) | 2026-12-08 03:17 | 2026-12-08 11:27 | 8 h 10 min | 2 | 16.3 | 125,343,629 | 1,795 | ok |

No failures. In total 24.5 hours of wall clock and 49 core hours; the longest wall-clock run of one fuzzer is
8 h 10 min.

## Corpus runs

The comparison with pandoc on the public sets and the own corpus, dated and with the commit of each run, is in
[testing.md](testing.md) (in Polish); raw results in [results/](results/).

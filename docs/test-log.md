# Test log

A record of releases, fuzzing campaigns and test-corpus runs, newest last. Entries are appended, never corrected; a
later entry says what changed. Earlier short fuzzing runs on a workstation (2026-11-29 and 2026-11-30) are in the
journal of [fuzzing.md](fuzzing.md) (in Polish), which also lists every fuzzer and what it checks.

Core hours are the wall-clock time of a fuzzer multiplied by its worker processes, each with a core of its own.

## Releases

| Version | Date | Library code fuzzed on | Fuzzing on that code | Notes |
|---|---|---|---|---|
| v0.1.0 | 2026-12-15 | `d42f49f` (the same library code as the tagged commit) | 148.7 core hours without failures: darwin/arm64 (2026-12-12), linux/arm64 and linux/amd64 (2026-12-13 to 2026-12-14) | the first release; tag signed. A trial by a first consumer is a condition of 1.0, not of 0.x versions (decision record 0008) |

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

### 2026-12-12, commit `d42f49f`, stations M5 Pro and M6

The campaign repeats K5 after a change of the library (an element of the WordprocessingML namespace outside the
inventory reported as `unknown-element`). From this campaign on, K5 counts core hours: the wall clock of a run times
its worker processes, each with a core of its own. The campaign does the same work as the earlier ones (about
49 core hours) spread over more cores and both stations, so it took 2 h 45 min instead of 8 h 10 min. Go 1.26,
darwin/arm64; binaries built with `-fuzz=Fuzz`, every log starts with "gathering baseline coverage"; jobs built by
the family job builder (`mkjob.sh`). The library code is the same as in the release candidate; the campaign counts
towards K5 (49.5 core hours).

| Fuzzer | Station | From | To | Wall clock | Processes | Core hours | Executions | New inputs | Result |
|---|---|---|---|---|---|---|---|---|---|
| `FuzzRead` (`docx`) | M5 Pro (15 cores) | 2026-12-12 11:34 | 2026-12-12 14:19 | 2 h 45 min | 4 | 11.0 | 140,238,716 | 2,094 | ok |
| `FuzzRead` (`docx`) | M6 (12 cores) | 2026-12-12 11:34 | 2026-12-12 14:19 | 2 h 45 min | 2 | 5.5 | 35,765,199 | 1,598 | ok |
| `FuzzZipPackage` (`internal/opc`) | M5 Pro (15 cores) | 2026-12-12 11:34 | 2026-12-12 14:19 | 2 h 45 min | 4 | 11.0 | 463,561,261 | 487 | ok |
| `FuzzZipPackage` (`internal/opc`) | M6 (12 cores) | 2026-12-12 11:34 | 2026-12-12 14:19 | 2 h 45 min | 2 | 5.5 | 359,205,389 | 442 | ok |
| `FuzzWrite` (`mdwriter`) | M5 Pro (15 cores) | 2026-12-12 11:34 | 2026-12-12 14:19 | 2 h 45 min | 4 | 11.0 | 70,145,107 | 1,614 | ok |
| `FuzzWrite` (`mdwriter`) | M6 (12 cores) | 2026-12-12 11:34 | 2026-12-12 14:19 | 2 h 45 min | 2 | 5.5 | 34,293,788 | 1,368 | ok |

No failures. In total 49.5 core hours, 16.5 for each fuzzer; the longest wall-clock run of one fuzzer is 2 h 45 min.

### 2026-12-13, commit `0812b58`, station pgx1

Lenovo ThinkStation PGX (NVIDIA GB10: 10 fast and 10 slower cores), linux/arm64, Go 1.26. The library code is the
same as in `d42f49f`, so K5 is already met; this campaign runs the same fuzzers on another platform. Three fuzzers at
once, 6 worker processes each; binaries built with `-fuzz=Fuzz`, every log starts with "gathering baseline coverage";
job built by the family job builder (`mkjob.sh`). Only the 10 fast cores count: with 18 processes in the campaign,
core hours are the wall clock times the processes of a fuzzer times 10/18.

| Fuzzer | From | To | Wall clock | Processes | Core hours | Executions | New inputs | Result |
|---|---|---|---|---|---|---|---|---|
| `FuzzRead` (`docx`) | 2026-12-13 20:53 | 2026-12-14 01:50 | 4 h 57 min | 6 | 16.5 | 486,375,956 | 2,477 | ok |
| `FuzzZipPackage` (`internal/opc`) | 2026-12-13 20:53 | 2026-12-14 01:50 | 4 h 57 min | 6 | 16.5 | 1,222,204,706 | 469 | ok |
| `FuzzWrite` (`mdwriter`) | 2026-12-13 20:53 | 2026-12-14 01:50 | 4 h 57 min | 6 | 16.5 | 99,237,657 | 1,749 | ok |

No failures. In total 49.5 core hours on linux/arm64.

### 2026-12-13 to 2026-12-14, commit `0812b58`, stations E16 and P16

The same fuzzers on linux/amd64, Go 1.26; binaries built with `-fuzz=Fuzz`, every log starts with "gathering baseline
coverage"; job built by the family job builder (`mkjob.sh`). Three fuzzers at once, 3 worker processes each (9 in the
campaign). The job started on E16 (Lenovo ThinkPad E16, Core Ultra 7 155H, Ubuntu in WSL2; 5 cores count, so core
hours are multiplied by 5/9) and was moved to P16 (Lenovo ThinkPad P16, i9-13980HX; 8 fast cores count, so core hours
are multiplied by 8/9). A run of 1 h 47 min on E16 on 2026-12-13 stopped when the station went offline without
writing the job journal; it is not counted, and the job repeated that time.

| Fuzzer | Station | From | To | Wall clock | Processes | Core hours | Executions | New inputs | Result |
|---|---|---|---|---|---|---|---|---|---|
| `FuzzRead` (`docx`) | E16 | 2026-12-13 22:33, 2026-12-14 08:20 | 2026-12-14 08:24 | 3 min 55 s | 3 | 0.1 | 1,335,801 | 26 | ok |
| `FuzzRead` (`docx`) | P16 | 2026-12-14 08:24 | 2026-12-14 14:35 | 6 h 11 min | 3 | 16.5 | 256,762,158 | 867 | ok |
| `FuzzZipPackage` (`internal/opc`) | E16 | 2026-12-13 22:33, 2026-12-14 08:20 | 2026-12-14 08:24 | 3 min 54 s | 3 | 0.1 | 3,497,800 | 6 | ok |
| `FuzzZipPackage` (`internal/opc`) | P16 | 2026-12-14 08:24 | 2026-12-14 14:35 | 6 h 11 min | 3 | 16.5 | 623,047,605 | 53 | ok |
| `FuzzWrite` (`mdwriter`) | E16 | 2026-12-13 22:33, 2026-12-14 08:20 | 2026-12-14 08:24 | 3 min 54 s | 3 | 0.1 | 272,435 | 27 | ok |
| `FuzzWrite` (`mdwriter`) | P16 | 2026-12-14 08:24 | 2026-12-14 14:35 | 6 h 11 min | 3 | 16.5 | 50,638,155 | 676 | ok |

No failures. In total 49.8 core hours on linux/amd64, 16.6 for each fuzzer; the longest wall-clock run of one fuzzer is
6 h 11 min.

## Corpus runs

The comparison with pandoc on the public sets and the own corpus, dated and with the commit of each run, is in
[testing.md](testing.md) (in Polish); raw results in [results/](results/).

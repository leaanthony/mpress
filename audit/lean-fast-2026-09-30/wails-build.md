# Wails v3 build performance

23 December 2026 · M-Press baseline `7fe94acd36c3a23fa937f607989e8fbc1d648935`

The ten-language production build took **6.75 seconds from scratch** and **1.19 seconds with unchanged sources** on the unrestricted host. On a single logical CPU the same builds took 28.33 and 2.68 seconds. A fresh CI worker should budget for a cold build unless it restores the project cache and runs the same M-Press binary.

## Measurements

Each row reports three independent CLI processes per revision. Times are elapsed seconds including startup, staging and replacement of any previous site. The CPU column sums user and system seconds. RSS is peak resident memory in MiB. Each summary uses the median of the corresponding measurement.

| Available CPUs | Workload | Baseline wall | Optimised wall | Speedup | CPU seconds before → after | Peak MiB before → after |
|---|---|---:|---:|---:|---:|---:|
| 1 | Cold | 45.45 | 28.33 | 1.60× | 43.26 → 28.04 | 740 → 713 |
| 1 | Warm | 13.61 | 2.68 | 5.08× | 11.71 → 2.46 | 946 → 305 |
| 4 | Cold | 17.41 | 9.71 | 1.79× | 43.29 → 32.42 | 750 → 833 |
| 4 | Warm | 8.43 | 1.35 | 6.24× | 9.92 → 2.60 | 927 → 303 |
| 32 | Cold | 13.68 | 6.75 | 2.03× | 52.14 → 53.53 | 780 → 797 |
| 32 | Warm | 7.81 | 1.19 | 6.56× | 10.91 → 3.62 | 945 → 313 |
| 32 | French FAQ edit | 10.18 | 3.81 | 2.67× | 14.14 → 13.48 | 937 → 1,045 |

**Tradeoff.** More parallel work can raise peak memory during a knowledge rebuild. The largest median increase was 108 MiB on the edited site. The unrestricted cold build also used slightly more aggregate CPU. Each warm build still renders and publishes a complete site. The knowledge cache occupies about 34 MiB on disk for this workload, in addition to the existing 109 MiB parse cache.

### Wall time samples

| CPUs | Workload | Baseline seconds | Optimised seconds |
|---|---|---|---|
| 1 | Cold | 45.45, 45.20, 47.49 | 29.46, 27.82, 28.33 |
| 1 | Warm | 13.61, 15.59, 11.47 | 2.71, 2.46, 2.68 |
| 4 | Cold | 17.21, 17.41, 18.73 | 9.57, 9.71, 9.82 |
| 4 | Warm | 7.99, 8.43, 8.63 | 1.50, 1.28, 1.35 |
| 32 | Cold | 15.01, 12.54, 13.68 | 6.34, 7.99, 6.75 |
| 32 | Warm | 7.81, 7.38, 8.90 | 1.10, 1.19, 1.24 |
| 32 | French FAQ edit | 12.36, 10.18, 9.95 | 4.51, 3.79, 3.81 |

Linux amd64, AMD Ryzen 9 3950X with 16 cores and 32 hardware threads, 64 GB RAM, Go 1.27.5. The 1 and 4 CPU runs used Linux CPU affinity. The unrestricted process could use all 32 logical CPUs. These are local measurements on a shared machine. The edit comparison ran separately under higher host load. Compare each row across revisions. A later single verification run of the final binary under load measured 14.12 → 11.23 seconds cold, 9.13 → 1.45 warm and 8.98 → 4.69 after an edit. The three-run series preceded a cache-directory alias guard and a portability fix for Linux path parsing in tests.

## Where the time went

The unrestricted baseline CPU profile attributed 47% of cold CPU samples to D2 diagram rendering. The corpus contained 130 distinct diagrams. Renderers now reuse glyph measurements exclusively within a worker, and the queue interleaves languages to spread heavy chapters across workers. The median parse stage fell from 5.11 to 3.69 seconds. The embedded Dagre layout engine remains the largest cold CPU cost.

Knowledge generation took 5.36 CPU seconds in the initial warm profile. Section extraction, contiguous posting ranges, independent JSON encodes and separate gzip streams can now run concurrently. Results are assembled in page and term order. Finalisation fell from 6.15 to 2.40 seconds cold and from 6.17 to 0.51 seconds warm. The latter includes output replacement.

The knowledge cache retains one complete bundle up to 128 MiB. Its key covers the configuration revision and each published page's build, parser, language, path and source digest. Editorial overrides bypass it. A missing or damaged slot causes regeneration. Any published page change rebuilds the full knowledge bundle because inserting a section can shift later posting positions. Cache entries stay under `.mpress/cache/knowledge`. No generated artifacts are reused from the published site.

Without CSS purging, the builder minifies assets during preparation and updates version strings in render buffers. This removes a full HTML reread and rewrite that allocated about 1.1 GiB per baseline run. Purged builds still wait for the complete token set. Link localisation copies only changed spans. The video audit reopens only pages that may contain video plus unclassified files. Sampled cumulative allocations fell from 23.52 to 21.11 GiB cold and from 4,930 to 763 MiB warm. These are allocation totals, distinct from peak RSS.

### Component checks

Go benchmarks used four Go execution slots and three samples of three iterations each. The mixed English and Japanese fixture has 96 pages with 16 sections each. Index generation fell from 21.26 to 4.77 ms and from 11.46 to 7.10 MB allocated per operation. Generating the complete fixture fell from 62.60 to 23.41 ms. In the existing 201-page benchmark with CSS purging, warm allocations fell from 255.33 to 49.26 MB. The three-fence D2 microbenchmark saved 8.58 MB per operation, with no clear wall-time improvement (229 vs 230 ms).

## Reproduce

Use a Wails checkout containing commit `85b6a71c97b753d536720da4909ab5d3ec536ef4`. Its root configuration and documentation tree matched Wails master `0d7f62588040279d91b2c9a076fbe365873a7aec` at verification. The script extracts only tracked documentation and configuration into a temporary directory. All cache deletion and edits happen there.

```sh
scratch=$(mktemp -d)
git worktree add --detach "$scratch/base" 7fe94acd36c3a23fa937f607989e8fbc1d648935
(cd "$scratch/base" && go build -o "$scratch/baseline" ./cmd/mpress)
go build -o "$scratch/candidate" ./cmd/mpress
python3 scripts/bench-wails.py ../wails "$scratch/baseline" "$scratch/candidate" \
  --cpus 1,4,auto --runs 3 --edit > "$scratch/measurements.jsonl"
git worktree remove "$scratch/base"
go test -p 1 -run '^$' -bench 'Benchmark(BuildCold|BuildWarm|KnowledgeBuild|D2Fences)$' \
  -benchmem -benchtime=3x -count=3 -cpu=4 ./internal/knowledge ./internal/content ./internal/site
```

The production command is `mpress build --strict --no-purge-css --json`. Cold clears project cache and output between samples. Warm runs immediately after cold with the same binary, cache and output. The OS filesystem cache remains enabled. The edit case changes one French FAQ paragraph while preserving its timestamp. The script checks a SHA-256 fingerprint over sorted paths and file contents after each run, outside the timer. Use separate builds with `--cpuprofile` and `--memprofile` for profiling. Compilation, translation audit, link checking, site validation and deployment are outside the build measurements.

## Correctness

The site contains 211 pages per language across English, Simplified and Traditional Chinese, Japanese, Korean, Russian, French, Portuguese, German and Indonesian. Baseline and candidate produced identical bytes across all 2,290 files (368,185,315 bytes), including the 404 page and gzip artifacts. All three French edits also matched their respective baselines. Wails' site validator found zero errors across 2,111 HTML files and eight redirects. M-Press found no broken links or assets.

The affected packages passed vet and the race detector with the MCP HTTP transport test excluded. The unrestricted Go suite encountered denied loopback socket creation in seven packages. The suite passed with 88 socket-dependent tests filtered out. Linux cgroup tests cover simulated v1, v2, fractional and parent quotas. Single-CPU runs used Linux affinity on the same host. The final binary matched baseline output on one CPU with and without a populated cache. The default CSS-purging build also matched its own baseline.

## Separate translation audit

Wails runs `check_translations.py` before invoking the builder. The script invokes a local M-Press audit for each of nine languages. Profiling the original French audit attributed 49% of CPU samples to resolving Markdown fragments. Validation re-extracted both documents, including their D2 diagrams. The audit now reuses freshly parsed Markdown, checks independent file pairs concurrently when possible, and merges findings and reviewer inputs in source order. One-CPU audits take the direct loop. Remote review calls are unchanged.

For French, one timed comparison of 212 files and 14,575 segments took 17.42 → 3.26 seconds unrestricted and 18.92 → 8.97 seconds on one CPU. Peak RSS for the unrestricted comparison went from 72 to 135 MiB. The full nine-language script took **30.16 seconds** median after optimisation (27.76, 30.16, 31.12). These measurements are separate from the site build. The Python site validator and the separate link check still add time in CI.

The Wails script passed with zero coverage errors and **2,565 existing warnings**. The warnings included 1,296 protected-content differences, 683 untranslated segments, 423 missing segments, 117 glossary issues, 27 structure issues and 19 requirement-language warnings. No translation was modified. The original French CLI returned a failing audit status for 234 errors and 100 warnings. The updated CLI returned the same findings in the same order on one and many CPUs. Wails treats audit findings as warnings by default.

The original validator sometimes quoted a different token for the same protected-content finding. Two baseline French runs differed on 15 such examples. The new validator selects a consistent example for each mismatch. Comparing the full Wails report before and after the audit change, all language, file, segment and finding codes matched in order. All three optimised reports were byte-identical. The translation package passed race tests with the same socket exclusions as the wider suite.

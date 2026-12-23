#!/usr/bin/env python3
"""Benchmark Wails v3 in a disposable checkout. Linux, GNU time, taskset, Git.

Example: python3 scripts/bench-wails.py ../wails /tmp/base /tmp/candidate
Each stdout line is a JSON measurement. Summaries go to stderr.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import statistics
import subprocess
import sys
import tempfile


def fingerprint(site):
    digest = hashlib.sha256()
    for path in sorted(site.rglob("*")):
        if path.is_file():
            digest.update(path.relative_to(site).as_posix().encode() + b"\0")
            digest.update(hashlib.sha256(path.read_bytes()).digest())
    return digest.hexdigest()


def measure(root, binary, cpus, scenario, run):
    timing = root / "time.txt"
    command = ["/usr/bin/time", "-o", str(timing), "-f", "%e %U %S %M"]
    if cpus != "auto":
        available = sorted(os.sched_getaffinity(0))
        count = int(cpus)
        if not 1 <= count <= len(available):
            raise ValueError(f"Requested {cpus} CPUs, available {len(available)}")
        command += ["taskset", "-c", ",".join(map(str, available[:count]))]
    command += [str(binary), "build", "--strict", "--no-purge-css", "--json"]
    result = json.loads(subprocess.check_output(command, cwd=root, env=dict(os.environ, LC_ALL="C")))
    wall, user, system, rss = timing.read_text().split()
    return dict(binary=str(binary), cpus=cpus, scenario=scenario, run=run,
                wall_s=float(wall), user_s=float(user), system_s=float(system),
                peak_kib=int(rss), build=result)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("wails", type=Path)
    parser.add_argument("binaries", type=Path, nargs="+")
    parser.add_argument("--ref", default="85b6a71c97b753d536720da4909ab5d3ec536ef4")
    parser.add_argument("--cpus", default="auto", help="comma separated, e.g. 1,4,auto")
    parser.add_argument("--runs", type=int, default=3)
    parser.add_argument("--edit", action="store_true", help="also change one French page")
    args = parser.parse_args()
    expected = {}
    with tempfile.TemporaryDirectory(prefix="mpress-wails-") as tmp:
        root = Path(tmp)
        archive = root / "docs.tar"
        subprocess.run(["git", "-C", args.wails, "archive", "-o", archive,
                        args.ref, "mpress.yaml", "docs/mpress"], check=True)
        subprocess.run(["tar", "-xf", archive, "-C", root], check=True)
        docs = root / "docs/mpress"
        site = docs / "site"
        page = docs / "content/fr/faq.md"
        original = page.read_bytes()
        stamp = page.stat().st_mtime_ns
        for cpus in args.cpus.split(","):
            for binary in args.binaries:
                results = {}
                for run in range(1, args.runs + 1):
                    for path in [root / ".mpress", site]:
                        if path.exists():
                            shutil.rmtree(path)
                    scenarios = ["cold", "warm"]
                    if args.edit:
                        scenarios.append("edit")
                    for scenario in scenarios:
                        if args.edit:
                            extra = b"\n\nModification de test.\n" if scenario == "edit" else b""
                            page.write_bytes(original + extra)
                            os.utime(page, ns=(stamp, stamp))
                        row = measure(root, binary.resolve(), cpus, scenario, run)
                        checksum = fingerprint(site)
                        row["site_sha256"] = checksum
                        print(json.dumps(row), flush=True)
                        key = "edit" if scenario == "edit" else "original"
                        if checksum != expected.setdefault(key, checksum):
                            raise RuntimeError(f"Different site output for {binary} {cpus} {scenario}")
                        results.setdefault(scenario, []).append(row["wall_s"])
                for scenario, seconds in results.items():
                    print(binary, cpus, scenario, "median", statistics.median(seconds),
                          "s", file=sys.stderr)


if __name__ == "__main__":
    main()

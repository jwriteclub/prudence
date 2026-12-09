#!/usr/bin/env python3
# Copyright 2026 Christopher O'Connell
# SPDX-License-Identifier: Apache-2.0
"""Build sanytrace with tables generated from the supplied grammar."""

import argparse
import json
from pathlib import Path
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--jigo", default="jigo", help="jigo executable")
    parser.add_argument("grammar", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="sanytrace-") as directory:
        work = Path(directory)
        tables = work / "tables.go"
        bindings = Path(__file__).with_name("lexical.json")
        header = Path(__file__).with_name("tables_header.go.txt")
        subprocess.run([args.jigo, "generate-lexer", "--bindings-file=" + str(bindings),
                        "--runtime-import-prefix=github.com/jwriteclub/prudence/internal",
                        "--header-file=" + str(header),
                        str(args.grammar), str(tables)], check=True)
        overlay = work / "overlay.json"
        overlay.write_text(json.dumps({"Replace": {str(ROOT / "internal/generated/sany/tables.go"): str(tables)}}))
        subprocess.run(["go", "build", "-p", "1", "-overlay", str(overlay),
                        "-o", str(args.output.resolve()), "./cmd/sanytrace"], cwd=ROOT, check=True)


if __name__ == "__main__":
    main()

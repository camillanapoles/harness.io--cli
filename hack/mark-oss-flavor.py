#!/usr/bin/env python3
"""Mark the active harness profile as flavor: oss.

Reads ~/.harness/config.yaml (or $1), inserts `flavor: oss` under the first
profile if absent, and prints the result. Idempotent.
"""
import pathlib
import re
import sys

cfg = pathlib.Path(sys.argv[1] if len(sys.argv) > 1 else pathlib.Path.home() / ".harness" / "config.yaml")
if not cfg.exists():
    print(f"(no config at {cfg})")
    sys.exit(0)

text = cfg.read_text()
if "flavor:" not in text:
    # Insert under the first profile block: "profiles:\n  <name>:\n"
    text = re.sub(r"(profiles:\n\s+\S+:\n)", r"\1    flavor: oss\n", text, count=1)
    cfg.write_text(text)
print(text[:400])

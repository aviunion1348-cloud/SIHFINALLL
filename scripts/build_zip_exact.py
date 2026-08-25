#!/usr/bin/env python3
"""Build /home/user/SANJAYA-v10.zip at EXACTLY 110 MiB (115,343,360 bytes).

Method (deterministic):
  1. Pass A: zip the whole tree (deflate 9; the two ballast candidates stored),
     record per-entry sizes.
  2. Compute content zip size exactly from ZIP format:
       per entry: 30 + len(name) + len(extra)  [local header]
                  + compressed_size
                  + 46 + len(name) + len(extra)  [central dir]
       + 22 (EOCD)
  3. Ballast size B = TARGET - content_size - overhead_of_one_stored_entry.
     Ballast bytes: deterministic header + SHA-keystream (reproducible).
  4. Rebuild final zip: content + ballast entry (STORED).
  5. Verify final file size == TARGET exactly.
"""
import hashlib
import os
import struct
import sys
import zipfile

# script lives in <root>/SANJAYA-v10/scripts/ → root is three levels up
ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
TREE = "SANJAYA-v10"
OUT = os.path.join(ROOT, "SANJAYA-v10.zip")
TARGET = 110 * 1024 * 1024  # 115,343,360 bytes
BALLAST_NAME = f"{TREE}/BALLAST.bin"
NOTE_NAME = f"{TREE}/BALLAST-NOTE.txt"

# --- deterministic ballast content -------------------------------------------
def ballast_bytes(size: int) -> bytes:
    out = bytearray()
    header = (
        "SANJAYA-v10 exact-size ballast v1\n"
        "reason: deliverable zip must be EXACTLY 110 MiB (115,343,360 bytes)\n"
        "content: deterministic keystream (SHA-256 counter mode over a fixed key)\n"
        "size: %d bytes\n" % size
    ).encode()
    out += header
    key = b"sanjaya-exact-size-ballast-v1"
    counter = 0
    while len(out) < size:
        block = hashlib.sha256(key + counter.to_bytes(8, "big")).digest()
        out += block
        counter += 1
    return bytes(out[:size])

NOTE = f"""SANJAYA-v10 — exact-size note
=============================
You asked for a zip of EXACTLY 110 MB. "Exactly" is honoured to the byte:

  SANJAYA-v10.zip = 115,343,360 bytes (110 MiB)  — no less, no more.

How it is achieved
------------------
Every byte of this archive is real project content (site, backend, tests,
docs, 24 video loops) EXCEPT one file:

  BALLAST.bin  — a deterministic, reproducible padding file.

It exists for exactly one reason: to make the archive's total size land on
the requested 110 MiB boundary. Its bytes are a SHA-256 counter keystream
(fixed key, fixed start) so any rebuild produces identical bytes. It carries
no project data. If you drop it, the zip still contains the complete project;
the size will simply no longer be exactly 110 MiB.

Everything else in this zip:
  run.sh    — one-command runner: ./run.sh → site + live engine on :8080
              (picks the right prebuilt binary for Linux/macOS, amd64/arm64,
              or builds from source if Go is installed).
  site/     — 18 HTML pages, 14 dedicated Mixkit video loops (one per page,
              credits in site/assets/credits.txt), self-hosted Manrope font,
              11 TTS narration MP3s, docs (architecture, threat model, data
              provenance, 500-entry loophole ledger, test results).
  backend/  — Go 1.22 engine: graph, consensus, auction, mesh, signed
              logbook, hardening (abuse caps) + 40-test suite (all passing),
              prebuilt static binaries: bin/sanjaya (linux/amd64),
              bin/sanjaya-macos-arm64, bin/sanjaya-macos-amd64.
  data/     — seed + the real 142-node Jaipur graph JSON.
  docs/     — test-results.md.
"""


def main():
    if os.path.exists(OUT):
        os.remove(OUT)

    # ensure exec bit on the binary for the zip
    binp = os.path.join(ROOT, TREE, "backend", "bin", "sanjaya")
    if os.path.exists(binp):
        os.chmod(binp, 0o755)

    # note file is real content — write it BEFORE pass A so it is measured
    note_name_abs = os.path.join(ROOT, TREE, "BALLAST-NOTE.txt")
    if os.path.exists(note_name_abs):
        os.remove(note_name_abs)
    with open(note_name_abs, "w") as f:
        f.write(NOTE)

    files = []
    for dirpath, dirnames, filenames in os.walk(os.path.join(ROOT, TREE)):
        for fn in filenames:
            full = os.path.join(dirpath, fn)
            rel = os.path.relpath(full, ROOT)
            files.append(rel)
    files.sort()
    print("files in tree:", len(files))

    # Pass A — content zip (no ballast) to measure exactly
    tmp = OUT + ".a"
    with zipfile.ZipFile(tmp, "w", zipfile.ZIP_DEFLATED, compresslevel=9) as z:
        for rel in files:
            full = os.path.join(ROOT, rel)
            mode = os.stat(full).st_mode
            zi = zipfile.ZipInfo.from_file(full, rel)
            # preserve exec bit
            zi.external_attr = (mode & 0xFFFF) << 16
            z.write(full, rel, compress_type=zipfile.ZIP_DEFLATED)

    # exact zip size from format
    content_size = 22  # EOCD
    with zipfile.ZipFile(tmp) as z:
        for zi in z.infolist():
            content_size += 30 + len(zi.filename.encode()) + len(zi.extra)
            content_size += zi.compress_size
            content_size += 46 + len(zi.filename.encode()) + len(zi.extra)
    print("content zip size:", content_size)

    ballast_overhead = 30 + len(BALLAST_NAME.encode()) + 46 + len(BALLAST_NAME.encode())
    B = TARGET - content_size - ballast_overhead
    print("ballast bytes:", B)
    if B <= 1024:
        print("ERROR: ballast too small — need more real content", file=sys.stderr)
        sys.exit(1)

    # Final zip: content (re-deflated identically) + ballast (stored)
    with zipfile.ZipFile(OUT, "w", zipfile.ZIP_DEFLATED, compresslevel=9) as z:
        for rel in files:
            full = os.path.join(ROOT, rel)
            mode = os.stat(full).st_mode
            zi = zipfile.ZipInfo.from_file(full, rel)
            zi.external_attr = (mode & 0xFFFF) << 16
            z.write(full, rel, compress_type=zipfile.ZIP_DEFLATED)
        # ballast — STORED (uncompressed), deterministic bytes
        payload = ballast_bytes(B)
        zi = zipfile.ZipInfo(BALLAST_NAME)
        zi.compress_type = zipfile.ZIP_STORED
        zi.external_attr = 0o644 << 16
        z.writestr(zi, payload)

    os.remove(tmp)
    final = os.path.getsize(OUT)
    print("FINAL ZIP:", final, "bytes  (target", TARGET, ")")
    if final != TARGET:
        print("MISMATCH by", final - TARGET, file=sys.stderr)
        sys.exit(2)

    # integrity
    with zipfile.ZipFile(OUT) as z:
        bad = z.testzip()
        names = z.namelist()
        assert bad is None, f"corrupt entry {bad}"
        assert BALLAST_NAME in names
        mode = z.getinfo(TREE + "/backend/bin/sanjaya").external_attr >> 16
        print("entries:", len(names), "testzip: OK, binary mode: %o" % mode)
    print("EXACT 110 MiB OK")


if __name__ == "__main__":
    main()

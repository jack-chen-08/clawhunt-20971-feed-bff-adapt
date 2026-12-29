#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""校验 source-manifest.json：逐文件存在 + SHA256 一致。"""
import hashlib
import json
import os
import sys

HERE = os.path.dirname(os.path.abspath(__file__))


def sha(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 16), b""):
            h.update(chunk)
    return h.hexdigest()


def main():
    man = json.load(open(os.path.join(HERE, "source-manifest.json"), encoding="utf-8"))
    bad = 0
    for rel, digest in man["files"].items():
        p = os.path.join(HERE, rel)
        if not os.path.exists(p):
            print("MISSING", rel)
            bad += 1
        elif sha(p) != digest:
            print("SHA_MISMATCH", rel)
            bad += 1
    print("checked=%d bad=%d" % (len(man["files"]), bad))
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main())

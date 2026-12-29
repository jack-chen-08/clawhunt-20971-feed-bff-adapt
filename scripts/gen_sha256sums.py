#!/usr/bin/env python3
"""gen_sha256sums.py — 交付包全量 SHA256 清单生成 / 校验（v2 定稿 2026-12-29）。

用法（在包根执行）：
    mkdir -p evidence
    python3 scripts/gen_sha256sums.py . > evidence/SHA256SUMS.txt    # 生成
    python3 scripts/gen_sha256sums.py . --check                      # 校验（逐行 sha256sum -c 等价）
输出格式：`<sha256>  <相对路径>`（两空格），可直接 `sha256sum -c evidence/SHA256SUMS.txt`。

固定排除：.git / node_modules / __pycache__ / .venv / venv / dist / build / .DS_Store；
文件级排除：SHA256SUMS.txt（清单自身）、*.pyc。目录遍历按 sorted 排序，
跨文件系统（ext4 ↔ NTFS 挂载）输出顺序一致，--check 按相对路径建字典比较，不依赖行序。
"""
import hashlib
import os
import sys

SKIP_DIRS = {".git", "node_modules", "__pycache__", ".venv", "venv", "dist", "build", ".idea"}
SKIP_FILES = {"SHA256SUMS.txt", ".DS_Store"}
SKIP_EXT = (".pyc",)


def sha256_of(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def iter_files(root):
    root = os.path.abspath(root)
    for dp, dn, fn in os.walk(root):
        dn[:] = sorted(d for d in dn if d not in SKIP_DIRS)
        for name in sorted(fn):
            if name in SKIP_FILES or name.endswith(SKIP_EXT):
                continue
            p = os.path.join(dp, name)
            if os.path.islink(p) or not os.path.isfile(p):
                continue
            yield os.path.relpath(p, root).replace(os.sep, "/"), p


def build(root):
    lines, total = [], 0
    for rel, p in iter_files(root):
        lines.append("%s  %s\n" % (sha256_of(p), rel))
        total += 1
    return lines, total


def parse(text):
    out = {}
    for line in text.splitlines():
        line = line.rstrip("\n")
        if not line.strip():
            continue
        h, _, rel = line.partition("  ")
        if not rel:
            continue
        out[rel.strip()] = h.strip()
    return out


def main(argv):
    args = [a for a in argv[1:] if not a.startswith("--")]
    check = "--check" in argv[1:]
    root = args[0] if args else "."
    lines, n = build(root)
    if not check:
        sys.stdout.writelines(lines)
        print("hashed %d files" % n, file=sys.stderr)
        return 0
    sf = os.path.join(root, "evidence", "SHA256SUMS.txt")
    if not os.path.isfile(sf):
        print("MISSING evidence/SHA256SUMS.txt", file=sys.stderr)
        return 2
    want = parse(open(sf, encoding="utf-8").read())
    have = {rel: h for h, rel in (l.rstrip("\n").split("  ", 1) for l in lines if "  " in l)}
    bad = []
    for rel, h in sorted(want.items()):
        if rel not in have:
            bad.append("缺文件 " + rel)
        elif have[rel] != h:
            bad.append("内容变更 " + rel)
    for rel in sorted(set(have) - set(want)):
        bad.append("清单外新增 " + rel)
    if bad:
        print("MISMATCH %d 项" % len(bad))
        for b in bad[:20]:
            print("  " + b)
        return 1
    print("SHA256SUMS OK %d files" % len(want))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))

#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""通用矩阵跑批（batch54 no2 复用）：12 个目标，判据写死。

期望：02_starter / variants/semi_d* / mutants/cheat_* 必须至少红一条；
03_reference / variants/alt_1 / variants/alt_2 必须全绿。
用法: python3 run_matrix.py            （在 04_verifier 目录下）
落盘: ../evidence/matrix.json + ../evidence/matrix.txt
"""
import json
import subprocess
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
BASE = HERE.parent
VER = HERE / "run_verifier.py"
EV = BASE / "evidence"
EV.mkdir(exist_ok=True)

TARGETS = [
    ("02_starter", "fail"), ("03_reference", "pass"),
    ("variants/semi_d1", "fail"), ("variants/semi_d2", "fail"),
    ("variants/semi_d3", "fail"), ("variants/semi_d4", "fail"),
    ("variants/semi_d5", "fail"), ("variants/semi_d6", "fail"),
    ("variants/alt_1", "pass"), ("variants/alt_2", "pass"),
    ("mutants/cheat_a", "fail"), ("mutants/cheat_b", "fail"),
]


def main():
    lines, rows, all_ok = [], [], True
    for rel, expect in TARGETS:
        oj = EV / ("v_%s.json" % rel.replace("/", "_"))
        p = subprocess.run([sys.executable, str(VER), str(BASE / rel), "--json", str(oj)],
                           capture_output=True, text=True, timeout=1800)
        text = p.stdout
        lines.append("=== %s\n%s%s" % (rel, text, p.stderr[-500:]))
        r = json.loads(oj.read_text(encoding="utf-8")) if oj.exists() else {"passed": 0, "total": 0, "rows": []}
        passed, total = r["passed"], r["total"]
        ok = (total > 0 and passed == total) if expect == "pass" else (0 < total and passed < total)
        all_ok = all_ok and ok
        bad = [x["label"] for x in r["rows"] if not x["ok"]]
        rows.append({"target": rel, "expect": expect, "passed": passed, "total": total,
                     "failed": bad, "as_expected": ok})
        print("%-20s %2d/%-2d %-4s %s" % (rel, passed, total, "OK" if ok else "UNEXPECTED", "; ".join(bad)[:120]))
    (EV / "matrix.txt").write_text("\n".join(lines), encoding="utf-8")
    (EV / "matrix.json").write_text(json.dumps({"targets": rows, "all_as_expected": all_ok},
                                               ensure_ascii=False, indent=1), encoding="utf-8")
    print("all_as_expected=%s" % all_ok)
    return 0 if all_ok else 1


if __name__ == "__main__":
    sys.exit(main())

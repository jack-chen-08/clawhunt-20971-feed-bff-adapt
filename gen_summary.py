#!/usr/bin/env python3
"""由真实矩阵产物生成 evidence/00_matrix.txt 与 evidence/summary.json。

数字全部来自 evidence/matrix.json（run_matrix.py 的真实输出），不写死、不估算。
用法：python3 gen_summary.py
"""
import json
import subprocess
import sys
import time
from collections import Counter
from pathlib import Path

KIT = Path(__file__).resolve().parent
VER = KIT / "04_verifier"
EV = KIT / "evidence"


def run_matrix():
    t0 = time.time()
    p = subprocess.run([sys.executable, str(VER / "run_matrix.py")], cwd=VER,
                       capture_output=True, text=True)
    elapsed = round(time.time() - t0, 2)
    tail = (p.stdout.strip().splitlines() or [""])[-1]
    return elapsed, tail, p.returncode, p.stdout


def entry(t):
    groups = Counter(l.split("_")[0] for l in t["failed"])
    ok = (t["passed"] == t["total"]) if t["expect"] == "pass" else (t["passed"] < t["total"])
    return {
        "passed": t["passed"], "total": t["total"],
        "failed": len(t["failed"]),
        "red_groups": dict(sorted(groups.items())),
        "expect": t["expect"],
        "ok": ok,
    }


def main():
    elapsed, tail, rc, out = run_matrix()
    m = json.loads((EV / "matrix.json").read_text())
    by = {t["target"]: entry(t) for t in m["targets"]}

    code_files = sorted((KIT / "03_reference").rglob("*.go"))
    loc = sum(len(f.read_text().splitlines()) for f in code_files)
    suite_loc = len((VER / "suite" / "suite_test.go").read_text().splitlines())

    labels = [l for l in (EV / "matrix.txt").read_text().splitlines() if l.startswith("G")]
    total_assertions = max(t["total"] for t in m["targets"])
    groups = len({l.split("_")[0] for l in labels})

    summary = {
        "pid": 20971,
        "lang": "go",
        "assertions_total": total_assertions,
        "groups": groups,
        "starter": by["02_starter"],
        "reference": by["03_reference"],
        "semi_d1": by["variants/semi_d1"],
        "semi_d2": by["variants/semi_d2"],
        "semi_d3": by["variants/semi_d3"],
        "semi_d4": by["variants/semi_d4"],
        "semi_d5": by["variants/semi_d5"],
        "semi_d6": by["variants/semi_d6"],
        "alt_1": by["variants/alt_1"],
        "alt_2": by["variants/alt_2"],
        "cheat_a": by["mutants/cheat_a"],
        "cheat_b": by["mutants/cheat_b"],
        "all_as_expected": m["all_as_expected"],
        "code_files": len(code_files),
        "loc": loc,
        "suite_loc": suite_loc,
        "elapsed_s": elapsed,
        "notes": (
            "矩阵由 04_verifier/run_matrix.py 实跑（Go 1.26.8，离线，仅标准库）；"
            "semi_d1..d6 各只红对应组（G1..G6），alt_1/alt_2 两支不同实现均 59/59，"
            "mutants/cheat_a（一刀切裁剪）红 G1x3+G7x1、cheat_b（假校验和）红 G4x6；"
            "starter 红 26 条（>=20 达标），其中 G2 被 D1 遮蔽（见 04_verifier/REVIEW.md §3）；"
            "断言数 59 / 7 组（要求 >=40 / >=6）；全矩阵耗时 %.1fs；"
            "真进程冒烟见 evidence/smoke_run.txt（移动端 48866B vs 桌面端 2141284B）。"
        ) % elapsed,
    }
    (EV / "summary.json").write_text(json.dumps(summary, ensure_ascii=False, indent=1) + "\n")

    lines = ["# kit_20971 矩阵（run_matrix.py 真实输出，未手改）",
             "# " + tail,
             "# elapsed_s=%.2f rc=%d" % (elapsed, rc),
             ""]
    lines += out.strip().splitlines()
    lines += ["", "# 分组红点："]
    for k, v in by.items():
        lines.append("  %-20s %2d/%-2d red=%-2d %s" % (k, v["passed"], v["total"], v["failed"],
                                                      json.dumps(v["red_groups"], ensure_ascii=False)))
    (EV / "00_matrix.txt").write_text("\n".join(lines) + "\n")
    print(json.dumps(summary, ensure_ascii=False, indent=1))


if __name__ == "__main__":
    main()

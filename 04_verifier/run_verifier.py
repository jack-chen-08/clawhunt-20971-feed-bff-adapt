#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""通用验收器（batch54 no2 复用）— 语言无关，靠 suite 自己打结果行。

用法: python3 run_verifier.py <target_dir> [--json out.json]

同目录 kit_conf.json:
{
  "lang": "go|node|python",
  "cmd": ["go","test","./...","-run","TestSuite","-v","-count=1"],
  "suite_src": "suite/suite_test.go",     # 04_verifier 下的相对路径
  "suite_dst": "pkg/suite_test.go",       # 拷进 target 副本后的相对路径
  "timeout": 600
}

契约：suite 每条断言打印一行 `RESULT <label> ok` 或 `RESULT <label> FAIL`，
末行打印 `TOTAL <passed>/<total>`。本脚本只采信这些行，不看退出码判分，
但退出码非 0 且没有任何 RESULT 行时判为「跑不起来」（TOTAL 0/0）。
全绿 = passed==total 且 total>0 且 rc==0。退出码 0 表示全绿。
"""
import json
import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
RESULT_PREFIX = "RESULT "


def run(target: Path, conf: dict):
    tmp = Path(tempfile.mkdtemp(prefix="kv_"))
    dst = tmp / "t"
    shutil.copytree(target, dst, ignore=shutil.ignore_patterns(".git", "__pycache__", "node_modules", "*.pyc"))
    if conf.get("suite_src"):
        src = HERE / conf["suite_src"]
        out = dst / conf["suite_dst"]
        out.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(src, out)
    env = dict(os.environ)
    env.update(conf.get("env") or {})
    try:
        p = subprocess.run(conf["cmd"], cwd=str(dst), capture_output=True, text=True,
                           timeout=int(conf.get("timeout", 600)), env=env)
        out, err, rc = p.stdout, p.stderr, p.returncode
    except subprocess.TimeoutExpired as e:
        out, err, rc = (e.stdout or ""), (e.stderr or "") + "\n[TIMEOUT]", 124
    except Exception as e:  # noqa
        out, err, rc = "", "[RUNNER-ERROR] %r" % (e,), 125
    finally:
        pass
    shutil.rmtree(tmp, ignore_errors=True)
    rows = []
    for line in out.splitlines():
        line = line.strip()
        if line.startswith(RESULT_PREFIX):
            parts = line[len(RESULT_PREFIX):].split()
            if len(parts) >= 2:
                rows.append({"label": parts[0], "ok": parts[1] == "ok"})
    passed = sum(1 for r in rows if r["ok"])
    total = len(rows)
    return {"rows": rows, "passed": passed, "total": total, "rc": rc,
            "tail": (out + "\n" + err)[-4000:]}


def main(argv):
    if len(argv) < 2:
        print(__doc__)
        return 2
    target = Path(argv[1])
    out_json = None
    if "--json" in argv:
        out_json = Path(argv[argv.index("--json") + 1])
    conf = json.loads((HERE / "kit_conf.json").read_text(encoding="utf-8"))
    r = run(target, conf)
    for row in r["rows"]:
        print("%-28s %s" % (row["label"], "ok" if row["ok"] else "FAIL"))
    bad = [x["label"] for x in r["rows"] if not x["ok"]]
    print("TOTAL %d/%d rc=%d" % (r["passed"], r["total"], r["rc"]))
    if bad:
        print("FAILED: " + "; ".join(bad[:12]))
    if r["total"] == 0:
        print("NO-RESULT-LINES (跑不起来) tail:\n" + r["tail"][-1200:])
    if out_json:
        out_json.write_text(json.dumps({"target": str(target), "rc": r["rc"], "rows": r["rows"],
                                        "passed": r["passed"], "total": r["total"]},
                                       ensure_ascii=False, indent=1), encoding="utf-8")
    return 0 if (r["total"] > 0 and r["passed"] == r["total"] and r["rc"] == 0) else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv))

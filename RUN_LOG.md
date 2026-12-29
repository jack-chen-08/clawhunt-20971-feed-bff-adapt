# RUN_LOG · 20971 Go BFF 跨端适配与弱网优化（跨端适配·Go 微服务·专家）

环境：Go 1.26.8（linux/amd64，`go.mod` go 1.22，零 require、纯标准库、离线）/ Python 3.13.18；实测见 `evidence/local_env.txt`。

## 时间线（2026-12-29，落位 `~/work/b5/won/20971/pkg`）
| 步 | 动作 | 结果 |
| --- | --- | --- |
| 1 | 读盘：deliver12/BRIEF12.md + REQ_FULL_20971.md + 母版 won/20183 | 完成 |
| 2 | `cp -a third/batch54/kit_20971 won/20971/pkg`；删 `build_src/`；证据目录统一改 `evidence/`（`smoke.sh`、`run_matrix.py`、README/REVIEW/gen_summary 同步），`evidence/` 为唯一证据目录（`05-evidence/` 已删除） | 完成 |
| 3 | `python3 run_20971.py`：12 目标逐个 `04_verifier/run_verifier.py --json`；每条落 `evidence/verifier_*.txt`（`date -Is` + 命令 + 全量输出 + `[exit N]`） | 11 目标 rc 符合预期；reference/alt_1/alt_2 全绿 |
| 4 | `bash 04_verifier/smoke.sh`：真二进制 `127.0.0.1:18099` 探活 + 体积取数 | exit 0，见 `evidence/smoke_run.txt` |
| 5 | `python3 seal_20971.py`：重算 `source-manifest.json`、跑 `verify_sources.py` | checked=bad=0 |

## 四态实跑（`evidence/mutant_matrix.txt`，all_as_expected=True）
| 目标 | 读数 | 期望 |
| --- | --- | --- |
| `02_starter` | 33/59 红 26（G1×5 G3×5 G4×10 G5×3 G6×3） | fail ✓ |
| `03_reference` | 59/59 全绿 | pass ✓ |
| `variants/alt_1` | 59/59 全绿（结构体投影 + 计数器重试） | pass ✓ |
| `variants/alt_2` | 59/59 全绿（map 存块 + Pool 复用 gzip） | pass ✓ |
| `variants/semi_d1` | 54/59 红 5（G1） | 只红 D1 ✓ |
| `variants/semi_d2` | 53/59 红 6（G2） | 只红 D2 ✓ |
| `variants/semi_d3` | 54/59 红 5（G3） | 只红 D3 ✓ |
| `variants/semi_d4` | 49/59 红 10（G4） | 只红 D4 ✓ |
| `variants/semi_d5` | 56/59 红 3（G5） | 只红 D5 ✓ |
| `variants/semi_d6` | 56/59 红 3（G6） | 只红 D6 ✓ |
| `mutants/cheat_a` | 55/59 红 4（G1×3 + G7×1） | 规避不改语义 v2 ✓ |
| `mutants/cheat_b` | 53/59 红 6（G4×6） | 假校验和 ✓ |

## 真进程读数（`evidence/smoke_run.txt`，reference）
- `/healthz` 200 `{"status":"ok"}`；
- `X-Client-Tier: mobile` `size=50` → **48,866 B**（预算 48 KiB 内）、`truncated` 按预算置位；
- 桌面端同请求 → **2,141,284 B**（`starter` 移动端 2,141,281 B，即断点 1 的实测基线）；
- `?format=txt` 导出 200 `text/plain` 5,220 B；`Accept-Encoding: gzip` 后 `ce=gzip` 1,595 B（`starter` 为 `ce=` 2,141,281 B）。

## 复跑命令
```bash
cd ~/work/b5/won/20971/pkg/04_verifier
python3 run_verifier.py ../03_reference           # 期望 TOTAL 59/59 rc=0
python3 run_matrix.py | tail -3                   # 期望 all_as_expected=True
bash smoke.sh                                     # 真进程探活 + 体积取数
```
全程无 `--go`、无对外 POST、无网络依赖（假上游为进程内 `httptest.NewServer`，端口仅绑 127.0.0.1）。

## 已知坑
- `smoke.sh` 与 `run_matrix.py` 默认写 `../evidence/`（`05-evidence/` 已删，勿再建）。
- `G3` 组读墙钟（测退避间隔）；容差 0.7×/1.4×/1.6× 已放宽，三次重跑一致。

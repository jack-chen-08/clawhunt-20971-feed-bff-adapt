# REVIEW — 20971 verifier 自审

## 1. 覆盖对照（客户单四句要求）

| 客户单要求 | 落地 | 证据 |
|------------|------|------|
| 任务说明、初始 workspace、参考解、verifier 齐全 | `01_requirement/{REQ,AC}`、`02_starter`、`03_reference`、`04_verifier` | 目录树 + `README.md` |
| 环境能独立启动并稳定复现 | `go run ./cmd/api`（`/healthz`）、离线纯标准库、无随机数 | `evidence/smoke_run.txt`（真进程 200 / 移动端 48,866 / 桌面端 2,141,284）、`G7_03` 逐字节确定性 |
| verifier 覆盖功能与回归、含正确性 | 功能 G1–G6；回归：两端字段集对照 `G1_05..07`、桌面端首屏体量 `G7_01`、identity 不回归 `G5_05`、桌面端分页不回归 `G6_06/07`；正确性：`G4_02/03/04/05/11` 用独立计算的 sha256 核对 | 59 条 / 7 组 |
| 不完整实现与规避测试不通过 | 6 个半成品各红对应组；`cheat_a` 一刀切裁剪红 G1×3+G7×1；`cheat_b` 假校验红 G4×6 | `evidence/matrix.txt`、`verifier_mutants_cheat_*.txt` |
| 不同正确实现均通过 | `alt_1`（结构体投影 + 计数器重试）、`alt_2`（map 存块 + gzip Pool）各 59/59 | `verifier_variants_alt_*.txt` |

## 2. 隔离性实测（每组只被自己的缺陷打红）

| 目标 | 分 | 红在哪组 |
|------|----|----------|
| `variants/semi_d1` | 54/59 | G1×5 |
| `variants/semi_d2` | 53/59 | G2×6 |
| `variants/semi_d3` | 54/59 | G3×5 |
| `variants/semi_d4` | 49/59 | G4×10 |
| `variants/semi_d5` | 56/59 | G5×3 |
| `variants/semi_d6` | 56/59 | G6×3 |

前两版曾出现跨组污染（`G1_09` 要求恰好 3 条、`G5_02` 要求恰好 20 条、`G7_02` 要求恰好 2 条），
在 D1 未裁剪时移动端被预算截到 1 条 → 误红 G5/G7。已改成「按 min 长度对齐比较」「与 identity 逐字节相同」
「至少 1 条」，再跑三轮隔离干净。

## 3. 已知遮蔽（如实记录，不算漏检）

`02_starter` 在 G2 不红：D1（不裁剪）让移动端拿到的仍是全字段 `Item`，`image.srcset` 本来就是全字段里的字段，
所以 G2 断言被 D1 遮住。G2 的有效性由 `variants/semi_d2`（只留 D2）证明：53/59，红 6 条全在 G2。
starter 红 26 条（要求 ≥20）：G1×5 + G3×5 + G4×10 + G5×3 + G6×3。

## 4. 规避面分析（哪些捷径拿不到分）

- **只让移动端变小、不管两端规则** → `cheat_a`：`G1_05/06/07` + `G7_01` 红（桌面端首屏 < 1.5MB）。
- **按固定条数截断（写死 30 条之类）** → 与字节预算 `G6_01`（≤48KiB）或 `G6_03/G6_08`（条数随 size 联动）冲突；
  `G6_06/07` 还要求桌面端 50 条 / 5 条满页不截。
- **校验和只回显声明值** → `cheat_b`：`G4_03/04/05/08/09/11` 红。
- **只认 header 不认 query，或只认字面量** → `G1_04`、`G1_08`。
- **把 gzip 只挂在文本、或对 identity 也返回 Content-Encoding** → `G5_01/05`。
- **重试只写死次数、不退避** → `G3_02/03`；**退避不封顶** → `G3_06`；**4xx 也重试** → `G3_07`。

未覆盖（明确写出边界）：不校验 HTTP 层面的超时/取消语义、不做并发写同一 upload 的竞态压测、
不校验 CORS/ETag/缓存头、不校验真实上游的 TLS。这些不在客户单口径内。

## 5. 稳定性与代价

- 全套矩阵（12 目标）耗时 12.9s（`/usr/bin/time`），单目标 ~1s；三次重跑结果一致。
- 时间敏感断言仅 G3，容差：`≥0.7×Base`、`≥1.4×上一条`、`≤1.6×Max`；`Attempts=4, Base=40ms, Max=80ms`
  理论间隔 40/80/80ms，实测稳定。
- 内存：数据集 60×41KiB ≈ 2.4MiB，桌面端 50 条响应 2.1MiB（一次 marshal），测试进程 <200MiB。
- 断言数 59 ≥ 40，组数 7 ≥ 6。

## 6. 复现命令

```bash
cd 04_verifier && python3 run_matrix.py | tail -3      # all_as_expected=True
python3 run_verifier.py ../02_starter | tail -1         # TOTAL 33/59, rc=1
python3 run_verifier.py ../03_reference | tail -1       # TOTAL 59/59, rc=0
```

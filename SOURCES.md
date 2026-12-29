# 来源说明（SOURCES.md · pid 20971 · B5 模板 v2）

## 位置映射（四件在包根，01–05 编号不动；证据目录统一为 `evidence/`）

| 提法 | 本包实际位置 |
|---|---|
| 需求原文 | `01_requirement/需求说明.md` 第一部分「需求题面」（原 `REQ.md`） |
| 验收判据 | `01_requirement/需求说明.md` 第二部分「验收判据」（原 `AC.md`，59 条 / 7 组） |
| 平台 AC 逐条对照 | `01_requirement/需求说明.md` 末尾「平台 AC 逐条对照」表（AC1–AC5） |
| 起始 workspace | `02_starter/`（6 个缺陷 D1–D6，`go build` 可过、可起服务） |
| 参考解 | `03_reference/`（`FIX_LOG.md` + `starter_to_reference.diff`） |
| 半成品 / 正确实现 / 反例 | `variants/semi_d1..d6`、`variants/alt_1`、`variants/alt_2`、`mutants/cheat_a`、`mutants/cheat_b` |
| verifier | `04_verifier/run_verifier.py`、`run_matrix.py`、`suite/suite_test.go`、`kit_conf.json`、`REVIEW.md`、`smoke.sh` |
| 许可 | `05_license/LICENSE`（MIT）+ `05_license/授权说明.md` |
| 原始实跑输出 | `evidence/`（29 个：`verifier_*.txt`、`v_*.json`、`matrix_summary.json`、`mutant_matrix.txt`、`00_matrix.txt`、`local_env.txt`、`smoke_run.txt`） |

## 各 AC 的来源支撑

| AC | 要求 | 证据文件 |
|---|---|---|
| AC1 | 任务说明 + 初始 workspace + 参考解 + verifier 齐全 | `evidence/verifier_02_starter.txt`（33/59）、`evidence/verifier_03_reference.txt`（59/59，rc=0） |
| AC2 | 环境能独立启动并稳定复现 | `evidence/local_env.txt`（Go 1.26.8 / Python 3.13.18）、`evidence/smoke_run.txt`（healthz 200；移动端 48,866 B / 桌面端 2,141,284 B） |
| AC3 | verifier 覆盖功能 + 回归 + 正确性 | `evidence/verifier_*.txt`、`04_verifier/REVIEW.md` |
| AC4 | 半成品与规避不通过、不同正确实现均通过 | `evidence/mutant_matrix.txt`（`all_as_expected=True`）、`evidence/matrix_summary.json` |
| AC5 | 来源与授权说明 | 本文件、`RIGHTS.md`、`05_license/`、`PROVENANCE.md` |

## 数据与素材来历

- 数据集：`02_starter/internal/feed/data.go`、`03_reference/internal/feed/data.go` 内确定性生成（60 条，body 40,000 字节），
  无外部抓取、无第三方数据。
- 上游依赖：进程内 `httptest` 假上游（重试/退避、4xx 不重试均在进程内验证，不联网、无墙钟写进响应体）。
- 缺陷清单与行为契约：本单需求原文（`01_requirement/需求说明.md` 第一部分），**未改动题目口径**。
- 全部数字（59 条断言、12 目标矩阵、字节数）均来自 `evidence/` 内实跑输出，未手填。

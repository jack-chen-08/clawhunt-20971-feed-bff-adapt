# 范围复核（scope review）· pid 20971 · 2026-12-29

- 复核人：梁文倩（no3）
- 对象：`20971/pkg` 交付包全量（01_requirement / 02_starter / 03_reference / 04_verifier / 05_license / variants / mutants / evidence / 包根四件）
- 结论：**PASS** — 范围与母版四态 v2 一致，题面/AC/starter/参考解/等价实现/半成品/规避版/verifier 八者互相咬合，无范围外承诺、无墙上耗时硬断言（G3 时间容差已在 REVIEW.md 写明）。

## 逐项

| # | 复核项 | 结果 | 依据 |
|---|---|---|---|
| 1 | 题面与平台 AC 一致，5 条 AC 均有落点 | 通过 | `01_requirement/需求说明.md` 末节「平台 AC 逐条对照」5 行全填，落点列指向包内真实路径 |
| 2 | 题面 6 个缺陷 D1..D6 与 verifier 组一一对应 | 通过 | D1→G1(10)、D2→G2(7)、D3→G3(8)、D4→G4(12)、D5→G5(7)、D6→G6(10)，另 G7 反规避(5)，共 59 条 |
| 3 | 判据口径化：预算按最终序列化字节数（48KiB / 2.5MiB），重试间隔带容差（≥0.7×Base、≥1.4×上一条、≤1.6×Max） | 通过 | `04_verifier/REVIEW.md` 第 5 节「稳定性与代价」；G6_01 / G3_02 / G3_03 / G3_06 |
| 4 | 四态数值与断言口径相符 | 通过 | `evidence/mutant_matrix.txt` 12 行 `all_as_expected=True`：starter 33/59（红 26）、reference 59/59、alt_1 59/59、alt_2 59/59、semi_d1..d6 54/53/54/49/56/56（红 5/6/5/10/3/3，互不相同）、cheat_a 55/59、cheat_b 53/59 |
| 5 | 依赖与离线：仅 Go 标准库 + python3 标准库，零 require，不起外部服务 | 通过 | `02_starter/go.mod`、`03_reference/go.mod` 无 require 行；`evidence/local_env.txt`（Go 1.26.8 / Python 3.13.18） |
| 6 | 文件命名与母版硬要求一致（`01_requirement/需求说明.md`、`README.md`、`RUN_LOG.md`、`evidence/`、包根四件） | 通过 | 本包目录树；包根 `.dockerignore` 已按 `deliv4_templates/.dockerignore_模板` 补入 |
| 7 | 证据可回放：每条 PASS 断言有 evidence 文件 + locator | 通过 | `evidence/manifest.json` 12 条 criteria 均 `PASS` 且带 observed_result / evidence.path（盘上存在）+ locator |
| 8 | 已知遮蔽已如实记录（starter 在 G2 不红，由 semi_d2 单独证明 G2 有效） | 通过 | `04_verifier/REVIEW.md` 第 3 节「已知遮蔽」；`evidence/mutant_matrix.txt` semi_d2 行 |

## 已知缺口 / 未做

- G7 以外不校验 CORS/ETag/缓存头、不做并发写同一 upload 的竞态压测、不校验真实上游 TLS；这些不在客户单口径内，已在 `04_verifier/REVIEW.md` 明确写出边界。
- 未执行 `POST /solution`（本轮禁止），仅做只读 `check_four.py` 检查。

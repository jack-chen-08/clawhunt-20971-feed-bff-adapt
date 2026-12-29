# 权利与隐私复核（rights & privacy review）· pid 20971 · 2026-12-29

- 复核人：梁文倩（no3）
- 对象：`20971/pkg` 全量文本与代码、`evidence/` 原始输出
- 结论：**PASS** — 无第三方代码/题库数据、无凭证与个人信息、许可为 MIT 且覆盖 AI 训练与评测。

## 逐项

| # | 复核项 | 结果 | 依据 |
|---|---|---|---|
| 1 | 来源性质声明：本单原创合成（`RIGHTS.md` 仅勾 B 一行） | 通过 | `RIGHTS.md` 第 5 行 `[x]` 勾选块恰好 1 项（F6 = 1 项） |
| 2 | 无第三方代码/库：Go 与 python3 均只用标准库，`go.mod` 零 require | 通过 | `02_starter/go.mod`、`03_reference/go.mod`、`variants/*/go.mod`、`mutants/*/go.mod` 无 require 行 |
| 3 | 语料为程序合成（60 条示例商品由 `internal/feed/data.go` 确定性生成，固定种子），不含真实数据 | 通过 | `来源说明.md`、`PROVENANCE.md`、`05_license/授权说明.md` 第 2 节 |
| 4 | 无凭证、令牌、内网地址、个人信息；图片与上游一律保留域名/本地假上游 | 通过 | 全包 grep 无 key/token/password/内网 IP/邮箱；上游为进程内 `httptest`，图片域 `cdn.example.invalid`；`evidence/local_env.txt` 仅 Go/python 版本与本机内核串 |
| 5 | 许可 MIT 且授权覆盖 AI 训练与评测、允许改写与再分发 | 通过 | `05_license/LICENSE`（第 1 行 MIT License）、`05_license/授权说明.md`、`SOURCES.md` 授权小节 |
| 6 | 无外部题库/他人材料引用 | 通过 | `SOURCES.md` 与 `来源说明.md` 逐条落点全部指向包内自产文件；无外链 |

## 备注

- `evidence/` 内 `.txt` 为实跑原始输出（含 `date -Is` 与 exit 码），属本机实测留痕，不含敏感值。
- `evidence/manifest.json` 与 `evidence/SHA256SUMS.txt` 为自引用对，不写入 `source-manifest.json`，各自由 `verify_manifest.py` / `gen_sha256sums.py --check` 校验。

# kit_20971 · B5 跨端适配 · Go 微服务 · 专家

> 题目：**Go BFF 对移动端的载荷裁剪与弱网适配**。起始态有七处断点（列表一次回全字段 → 移动端首屏 2MB、
> 图片无响应式来源、重试无退避无上限、断点续传缺区段校验、压缩只覆盖文本、载荷上限不执行），
> 要求按端标记（`X-Client-Tier` / `?tier=`）决定字段集与载荷上限，dev 到参考解 59 条断言 / 7 组全绿。

## 30 秒验收

```bash
cd 04_verifier && python3 run_matrix.py | tail -3
# 期望：all_as_expected=True
# 实测：
# 02_starter            33/59  red 26 条（≥20 达标）
# 03_reference          59/59  全绿
# variants/semi_d1..d6  各只红自己那一组（G1/G2/G3/G4/G5/G6）
# variants/alt_1, alt_2 59/59  全绿（两支不同实现）
# mutants/cheat_a       55/59  （一刀切裁剪 → G1×3 + G7×1）
# mutants/cheat_b       53/59  （假校验和 → G4×6）
```

环境：Go 1.26.8（实测）/ `go.mod` 声明 1.22，**离线、只用标准库、`go get` 不许用**。全矩阵 12.9s。

## 目录

| 路径 | 内容 |
|------|------|
| `01_requirement/需求说明.md` | 需求题面（七处断点、行为契约）+ 59 条断言逐条判据 + 矩阵达标表 |
| `02_starter/` | 起始 workspace（6 个缺陷）+ `FIX_LOG.md` + `starter_to_reference.diff` |
| `03_reference/` | 参考解（`go build ./...` 通过、`go run ./cmd/api` 可起）+ `FIX_LOG.md` |
| `variants/semi_d1..d6/` | 只留第 N 个缺陷（每组都附 `variant_to_reference.diff`）→ 验证「每组断言只被自己的缺陷打红」 |
| `variants/alt_1, alt_2/` | 不同实现的正确解（结构体投影 + 计数器重试 / map 存块 + gzip Pool） |
| `mutants/cheat_a, cheat_b/` | 规避式实现（一刀切裁剪 / 假校验和） |
| `04_verifier/` | `run_verifier.py`、`run_matrix.py`（与 `../_harness/` 逐字节一致）、`kit_conf.json`、`suite/suite_test.go`、`README.md`、`REVIEW.md`、`smoke.sh` |
| `evidence/` | `matrix.json/txt`、`v_*.json`、`verifier_*.txt`、`smoke_run.txt`、`00_matrix.txt`、`summary.json` |
| `05_license/` | `LICENSE`(MIT) + `授权说明.md` |
| `build.py` / `build_src/` | 由参考解确定性派生 starter / semi / alt / mutant |
| `PROVENANCE.md` | 来源、无第三方依赖、无凭证、无真实数据、许可 |

## 起服务（不依赖矩阵）

```bash
cd 03_reference && PORT=8088 go run ./cmd/api
curl -s localhost:8088/healthz
curl -s -H 'X-Client-Tier: mobile' 'localhost:8088/api/v1/feed?size=50' | head -c 300   # ~48KB、32 条、truncated=true
curl -s 'localhost:8088/api/v1/feed?size=50' -o /dev/null -w '%{size_download}\n'        # 2141284（桌面端全字段）
```

## 主要接口

- `GET /api/v1/feed?size=&offset=`：列表，端标记决定字段集（移动端 5 字段 / 桌面端 8 字段）与载荷上限（48KiB / 2.5MiB），
  超限丢尾条 + `truncated=true` + `next_offset` 续拉。
- `GET /api/v1/feed/detail?id=ITEM-nnnn`：代理上游，5xx 指数退避重试且封顶，4xx 不重试。
- `PUT /api/v1/upload/{id}?offset=&total=` + `GET /api/v1/upload/{id}`：断点续传，逐段 `X-Chunk-SHA256` 校验与留痕、整体 digest。
- `GET /api/v1/feed/export?format=txt`：文本导出；`Accept-Encoding: gzip` 时 JSON 与文本都压。
- `GET /healthz`。

## 许可

MIT（`05_license/LICENSE`）；允许 AI 训练与评测、改写加工、再分发（`05_license/授权说明.md`）。

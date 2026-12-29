# PROVENANCE — kit_20971

| 字段 | 值 |
|------|-----|
| pid | 20971 |
| 题型 | B5 跨端适配 · Go 微服务 · 专家（载荷裁剪 + 弱网适配 BFF） |
| 需求来源 | 本机 `batch54/REQ_FULL_20971.md`（ClawHunt 单 20971，客户代发，`acceptance_criteria` 5 条） |
| 生产日期 | 2026-12-29 |
| 生产者 | no2（Hermes Agent 子任务；出题包与断言套自研） |
| 语言 / 栈 | Go 1.22+（实测 go1.26.8），仅标准库；验证器 Python 3（标准库） |
| 第三方代码 | 无（`go.mod` 无 require；未复制任何外部仓库） |
| 数据来源 | 程序内确定性生成（`internal/feed/data.go`），示例域名 `cdn.example.invalid`；无真实生产数据/隐私 |
| 凭证 | 无。全程离线，未 `go get`，未调用任何外部 API，未发出任何 POST |
| 结构范式 | 参考同批次本机自研 kit_20732 的目录分层与矩阵脚本约定（非第三方素材） |
| 许可 | MIT，见 `05_license/LICENSE`；授权范围见 `05_license/授权说明.md` |
| 可复现性 | `python3 build.py` 由 `03_reference` + `build_src/` 确定性重建全部 variants/mutants；`python3 04_verifier/run_matrix.py` 重建矩阵证据 |

## 关键设计取舍（可追溯）

1. **七处断点 → 六个缺陷**：断点 4（重试无退避）与 5（重试无上限）同属重试策略，合成 D3，
   与「6 个缺陷 / semi_d1..semi_d6」的交付契约对齐；映射表见 `01_requirement/需求说明.md` §1。
2. **验证器不启端口**：断言套经 `httptest.NewRecorder` 直接驱动 `feed.NewHandler(feed.Config)`，
   进程内假上游由 `httptest.NewServer` 提供，因此 12 目标全矩阵 12.9s 且无端口冲突；
   真实二进制独立启动链路由 `04_verifier/smoke.sh` 单独取证（`evidence/smoke_run.txt`）。
3. **只测导出 API**：断言套只 import `example.com/feedbff/internal/feed` 的 `NewHandler` 与常量，
   不触碰内部函数名，故 `alt_1`/`alt_2` 可以整体重写 `tier.go`/`retry.go`/`upload.go`/`gzip.go` 仍能全绿。
4. **反规避落在桌面端回归**：`G7_01` 用「桌面端 size=50 响应 ≥1.5MB 且含 body（实测 2,141,284 字节）」
   堵住「一刀切裁剪」这条最省事的捷径。

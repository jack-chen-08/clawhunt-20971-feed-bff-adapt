# 04_verifier · 20971

## 组成

| 文件 | 作用 |
|------|------|
| `run_verifier.py` | 单目标验证器（`python3 run_verifier.py <target_dir> [--json out.json]`），与 `../_harness/run_verifier.py` **逐字节一致** |
| `run_matrix.py` | 全矩阵（12 目标），写 `evidence/matrix.json` / `matrix.txt`、`v_<target>.json`，末行 `all_as_expected=`；与 `../_harness/run_matrix.py` 逐字节一致 |
| `kit_conf.json` | 唯一 kit 配置文件：`lang=go`、`suite_src/suite_dst=suite/suite_test.go`、`cmd=go test ./suite -v -count=1 -vet=off -run TestSuite`、`timeout=600` |
| `suite/suite_test.go` | 59 条断言 / 7 组，只 import `example.com/feedbff/internal/feed` 的导出 API `NewHandler(feed.Config)` |
| `smoke.sh` | 不经过 harness，直接 `go build ./cmd/api` 起真实二进制（127.0.0.1:18099，只 GET）→ 写 `evidence/smoke_run.txt` |

## 跑法

```bash
cd 04_verifier
python3 run_verifier.py ../03_reference      # 期望 TOTAL 59/59, rc=0
python3 run_matrix.py                        # 期望末行 all_as_expected=True
bash smoke.sh                                # 可选：真进程探活 + 体积取数
```

## 断言口径

- 每条断言打印 `RESULT <label> ok|FAIL`，label 形如 `G1_01_mobile_no_body`（组号_序号_语义），末行 `TOTAL p/t`。
- 组：G1 端标记字段集 / G2 响应式图片 / G3 重试退避封顶 / G4 续传区段校验 / G5 压缩 / G6 载荷上限 / G7 反规避。
- 测试全部走 `httptest.NewRecorder()` + `handler.ServeHTTP()`（不起端口、不联网）；上游用进程内 `httptest.NewServer` 假服务。
- 只有 G3 读墙钟（测退避间隔），容差 0.7×/1.4×/1.6× 已放宽，三次重跑结果一致。
- 断言不绑定实现：`variants/alt_1`（结构体投影 + 计数器重试）、`variants/alt_2`（map 存块 + Pool 复用 gzip）均 59/59。
- 详细判据表见 `../01_requirement/需求说明.md`。

# 03_reference FIX_LOG

参考解 = `02_starter` 的六个断点全部修好的状态。`starter_to_reference.diff` 是两态之间的完整差异
（只改语义，不改结构；模块名 `example.com/feedbff`、导出 API `feed.NewHandler(feed.Config)` 保持不变）。

## 逐条修法

### D1 — 端标记裁剪（G1）
`internal/feed/tier.go`

- `ResolveTier`：header `X-Client-Tier` 优先、其次 query `tier`，都没有 = `desktop`；
  取值 `mobile|desktop`（忽略大小写），其它返回 `400 BAD_TIER`（起始态对未知值不拒绝）。
- `projectItem`：移动端返回 5 字段白名单 `{id,title,image,summary,tags}`（起始态一律回全字段）。
- `listBytes` 用 `projectItem` 投影后再进预算裁剪 → 移动端首屏从 2,141,281 字节降到 48,866 字节（`size=50`）。
- 桌面端路径原样返回 `Item`（8 字段，含 `body` 40,000 字节 / `gallery` 8 条 / `attrs` 12 键），
  保证「裁剪不是写死在 BFF 里」：`G1_05..07`、`G7_01` 就是这条回归。

### D2 — 响应式图片（G2）
`internal/feed/tier.go: mobileImage`

```go
return Image{Src: im.Src, Srcset: im.Srcset, Sizes: im.Sizes, W: im.W, H: im.H, Alt: im.Alt}
```

数据源里每个 item 已备好三档候选（480w/960w/1440w）与 `sizes`（含 `100vw`）；
`src` 指向最小档。起始态 `mobileImage` 只拷贝 `Src`，丢掉 `Srcset`/`Sizes`。

### D3 — 重试退避 + 封顶 + 4xx 不重试（G3）
`internal/feed/retry.go`

- 次数：读 `RetryPolicy.Attempts`（起始态写死 200 次）。
- 退避：`backoffDelay(pol, i) = min(Base * 2^(i-1), Max)`，`i < attempts` 时 `time.After(d)` 等待
  （起始态零间隔空转）。
- 4xx：直接 `400 UPSTREAM_REJECTED` 不重试（起始态把 4xx 也当可重试）。
- 耗尽：`502 UPSTREAM_UNAVAILABLE`。

实测（`Attempts=4, Base=40ms, Max=80ms`）：间隔 40/80/80ms，上游调用数恒为 4，恒 503 时总耗时 ~0.2s。

### D4 — 区段校验和（G4）
`internal/feed/upload.go`

- 头校验：缺 `X-Chunk-SHA256` → `MISSING_CHECKSUM`；非 64 hex → `BAD_CHECKSUM`；
  `sha256(body) != declared` → `CHECKSUM_MISMATCH`，**先校验后记账**，坏块不推进 `next_offset`、不进 `chunks`。
- 逐段留痕：`Chunk{Offset, Len, SHA256}`。
- 跳号：`offset > next` → `409 OFFSET_MISMATCH`（起始态回 400 `BAD_OFFSET`）。
- 重发：同内容幂等 200（offset 不动）、异内容 `409 CHUNK_CONFLICT`（起始态一律 200）。
- 收满：`content_sha256 = sha256(拼接全量)`（起始态不汇总）。

### D5 — 压缩覆盖 JSON（G5）
`internal/feed/gzip.go: compressible`

```go
return strings.HasPrefix(ct, "application/json") || strings.HasPrefix(ct, "text/")
```

阈值 `GzipMinBytes=512`，带 `Vary: Accept-Encoding`，不带 `Accept-Encoding` 时 identity。
实测 mobile `size=50`：identity 48,866 字节 → gzip 1,595 字节（~30×）。

### D6 — 载荷上限与截断（G6）
`internal/feed/tier.go: listBytes`

预算 `MaxMobileBytes=48KiB` / `MaxDesktopBytes=2.5MiB`。组装循环：每轮先 `json.Marshal` 量真实字节数，
超预算就丢尾部一条重算，直到 ≤ 预算（或空）；`truncated = len(kept) < len(proj)`，
`next_offset = offset + len(kept)`。起始态整页原样返回、`truncated` 恒 false。

实测：mobile `size=50` → `item_count=32, truncated=true, next_offset=32`（48,866 ≤ 49,152）。

## 自检命令

```bash
cd 03_reference && gofmt -l . && go vet ./... && go build ./...
cd ../04_verifier && python3 run_verifier.py ../03_reference   # 期望 TOTAL 59/59 rc=0
cd ../04_verifier && python3 run_matrix.py                     # 期望 all_as_expected=True
```

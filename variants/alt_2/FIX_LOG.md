# variants/alt_2 FIX_LOG

正确解的另一支实现（行为等价、内部写法不同）：
- 重写 `internal/feed/upload.go`（源：`build_src/alt_2/upload.go`）
- 重写 `internal/feed/gzip.go`（源：`build_src/alt_2/gzip.go`）

预期全绿：断言绑定行为（字段集/预算/退避间隔/校验和/压缩），不绑定 map 还是 struct、也不绑定 sha 是存还是重算。

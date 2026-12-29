# mutants/cheat_b FIX_LOG（规避：假校验和）

续传只校验 `X-Chunk-SHA256` 的格式（64 位 hex），不重算内容摘要：
声明值合法就采信并记进 chunks，坏块照样推进 offset。G4 会红（坏块被拒、offset 不推进、
chunks 只有 1 条、冲突重发 409、整体 digest 对得上）。

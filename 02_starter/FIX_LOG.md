# 02_starter FIX_LOG（待修）

起始态：`03_reference` 的六个断点全部回退，服务可启动、列表/详情/上传/导出都能回 200，
但移动端首屏 2MB、图片无 srcset、重试无退避无上限、续传不校验区段、压缩漏 JSON、载荷上限不执行。

## 断点 → 断言组

- D1：端标记失效：移动端回全字段（首屏 ~2MB），未知 tier 不拒绝 → G1
- D2：图片无响应式来源：移动端丢 srcset/sizes，只回单一 src → G2
- D3：弱网重试：零间隔、次数不封顶（固定 200 次）、4xx 也重试 → G3
- D4：断点续传：不比对区段校验和、不逐段留痕、跳过 offset 只回 400 → G4
- D5：压缩只覆盖 text/*，application/json 走 identity → G5
- D6：载荷上限不执行：整页原样返回、truncated 恒 false → G6

修法见 `03_reference/`（参考解）与 `03_reference/starter_to_reference.diff`。

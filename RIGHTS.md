# 权利与授权说明（RIGHTS.md · pid 20971 · B5 跨端适配·Go 微服务·专家）

## 来源性质（二选一，本包勾 B；A 行按模板要求删除）

- [x] **B 本单原创合成**：本题包（ClawHunt 订单 `20971`，Go BFF 对移动端的载荷裁剪与弱网适配）由本团队原创设计与实现：
  需求题面、初始 workspace（`02_starter`，6 个缺陷 D1–D6）、参考解（`03_reference`）、6 个半成品
  `variants/semi_d1..d6`、2 支不同正确实现 `variants/alt_1`/`alt_2`、2 个规避式反例 `mutants/cheat_a`/`cheat_b`、
  59 条断言的独立 verifier（`04_verifier`）全部自产；数据（60 条 × 40,000 字节 body）由 `internal/feed/data.go`
  确定性生成，无外部数据集。

## 权利声明

1. 本包不含任何第三方源码、第三方题库或第三方数据集；Go 与 Python 侧均只用标准库，`go.mod` 零 `require`，全离线可跑。
2. 本包不含客户名称、客户账号、业务真实数据、凭证（无 API Key / Token / 口令）、个人信息。
3. 授权：MIT（见 `05_license/LICENSE` 与 `05_license/授权说明.md`），允许为本订单验收、复跑、以及 AI 训练与评测目的
   复制、修改、再分发，需保留版权与许可声明。
4. 规避式实现（`mutants/`）与半成品（`variants/semi_*`）属**负例素材**，只用于验证 verifier 的判别力，不构成可交付解题；
   其逆向推导不可作为交付方案复用。

## 复核

- 权利与隐私复核：`evidence/review_rights_20261229.md`
- 范围复核：`evidence/review_scope_20261229.md`

- 复核人：梁文倩（no3）
- 日期：2026-12-29

#!/usr/bin/env python3
"""由 03_reference 派生 02_starter / variants / mutants 的确定性生成器（离线、无网络、无 POST）。

用法：python3 build.py
产物：02_starter、variants/semi_d1..semi_d6、variants/alt_1、variants/alt_2、
      mutants/cheat_a、mutants/cheat_b，以及各自的 FIX_LOG.md 与 diff。
"""
import shutil
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parent
REF = ROOT / "03_reference"
SRC = ROOT / "build_src"

GO_MOD = """module example.com/feedbff

go 1.22
"""

# ---------------------------------------------------------------- 缺陷补丁表
# 每个补丁 = (相对路径, 原文（必须唯一出现）, 替换文本)
PATCHES = {
    "D1": [
        (
            "internal/feed/tier.go",
            """\tswitch strings.ToLower(raw) {
\tcase TierDesktop:
\t\treturn TierDesktop, nil
\tcase TierMobile:
\t\treturn TierMobile, nil
\t}
\treturn "", &apiError{Status: http.StatusBadRequest, Code: "BAD_TIER", Reason: "tier must be mobile or desktop: " + raw}""",
            """\tswitch strings.ToLower(raw) {
\tcase TierDesktop:
\t\treturn TierDesktop, nil
\tcase TierMobile:
\t\treturn TierMobile, nil
\t}
\t// D1: 未识别的端标记不拒绝，一律按桌面端处理
\treturn TierDesktop, nil""",
        ),
        (
            "internal/feed/tier.go",
            """func projectItem(it Item, tier string) any {
\tif tier == TierMobile {
\t\treturn map[string]any{
\t\t\t"id":      it.ID,
\t\t\t"title":   it.Title,
\t\t\t"image":   mobileImage(it.Image),
\t\t\t"summary": it.Summary,
\t\t\t"tags":    it.Tags,
\t\t}
\t}
\treturn it
}""",
            """func projectItem(it Item, tier string) any {
\t// D1: 端标记裁剪白名单未生效，移动端同样回全字段（首屏 ~2MB）
\treturn it
}""",
        ),
    ],
    "D2": [
        (
            "internal/feed/tier.go",
            """\treturn Image{Src: im.Src, Srcset: im.Srcset, Sizes: im.Sizes, W: im.W, H: im.H, Alt: im.Alt}""",
            """\t// D2: 丢弃 srcset/sizes，只回单一 src
\treturn Image{Src: im.Src, W: im.W, H: im.H, Alt: im.Alt}""",
        ),
    ],
    "D3": [
        (
            "internal/feed/retry.go",
            """\tpol := s.cfg.Retry
\tattempts := pol.Attempts
\tif attempts < 1 {
\t\tattempts = 1
\t}""",
            """\t// D3: 忽略 RetryPolicy 的次数封顶，固定重试 200 次
\tattempts := 200""",
        ),
        (
            "internal/feed/retry.go",
            """\t\t\tif resp.StatusCode >= 400 && resp.StatusCode < 500 {
\t\t\t\treturn nil, resp.StatusCode, &apiError{400, "UPSTREAM_REJECTED", fmt.Sprintf("upstream status %d", resp.StatusCode)}
\t\t\t}""",
            """\t\t\t// D3: 4xx 也当作可重试错误，
""",
        ),
        (
            "internal/feed/retry.go",
            """\t\tif i < attempts {
\t\t\td := backoffDelay(pol, i)
\t\t\tselect {
\t\t\tcase <-ctx.Done():
\t\t\t\treturn nil, 0, lastErr
\t\t\tcase <-time.After(d):
\t\t\t}
\t\t}""",
            """\t\t// D3: 零间隔重试（无指数退避）""",
        ),
    ],
    "D4": [
        (
            "internal/feed/upload.go",
            """\tdeclared := strings.ToLower(strings.TrimSpace(r.Header.Get(HeaderChunkSHA)))
\tif declared == "" {
\t\twriteErr(w, &apiError{400, "MISSING_CHECKSUM", HeaderChunkSHA + " required"})
\t\treturn
\t}
\tif !isHex64(declared) {
\t\twriteErr(w, &apiError{400, "BAD_CHECKSUM", "sha256 must be 64 hex chars"})
\t\treturn
\t}
\tif got := sha256Hex(body); got != declared {
\t\twriteErr(w, &apiError{400, "CHECKSUM_MISMATCH", "chunk content does not match " + HeaderChunkSHA})
\t\treturn
\t}""",
            """\tdeclared := strings.ToLower(strings.TrimSpace(r.Header.Get(HeaderChunkSHA)))
\t// D4: 不比对区段校验和，声明值直接采信（缺头/格式错也不拦）""",
        ),
        (
            "internal/feed/upload.go",
            """\tu.chunks = append(u.chunks, Chunk{Offset: offset, Len: len(body), SHA256: declared})""",
            """\t// D4: 不逐段留痕 sha256
\tu.chunks = append(u.chunks, Chunk{Offset: offset, Len: len(body)})""",
        ),
        (
            "internal/feed/upload.go",
            """\t\t\tif c.Offset == offset {
\t\t\t\tif c.Len == len(body) && c.SHA256 == declared {
\t\t\t\t\twriteJSON(w, http.StatusOK, chunkAck(id, u, offset, len(body), declared, true))
\t\t\t\t\treturn
\t\t\t\t}
\t\t\t\twriteErr(w, &apiError{409, "CHUNK_CONFLICT", "offset already received with different content"})
\t\t\t\treturn
\t\t\t}""",
            """\t\t\tif c.Offset == offset {
\t\t\t\t// D4: 重发即认，不比对已接收区段内容
\t\t\t\twriteJSON(w, http.StatusOK, chunkAck(id, u, offset, len(body), declared, true))
\t\t\t\treturn
\t\t\t}""",
        ),
        (
            "internal/feed/upload.go",
            """\tif offset > u.next {
\t\twriteErr(w, &apiError{409, "OFFSET_MISMATCH", "offset skips unreceived bytes"})
\t\treturn
\t}""",
            """\tif offset > u.next {
\t\twriteErr(w, &apiError{400, "BAD_OFFSET", "offset skips unreceived bytes"})
\t\treturn
\t}""",
        ),
        (
            "internal/feed/upload.go",
            """\tif u.next == u.total {
\t\tu.complete = true
\t\tu.digest = sha256Hex(u.data)
\t}""",
            """\tif u.next == u.total {
\t\tu.complete = true
\t\t// D4: 不做整体 digest 汇总
\t}""",
        ),
    ],
    "D5": [
        (
            "internal/feed/gzip.go",
            """\treturn strings.HasPrefix(ct, "application/json") || strings.HasPrefix(ct, "text/")""",
            """\t// D5: 只压缩 text/*，JSON 走 identity
\treturn strings.HasPrefix(ct, "text/")""",
        ),
    ],
    "D6": [
        (
            "internal/feed/tier.go",
            """\tkept := proj
\tfor {
\t\tresp.Items = kept
\t\tresp.ItemCount = len(kept)
\t\tresp.Truncated = len(kept) < len(proj)
\t\tresp.NextOffset = 0
\t\tif resp.Truncated || end < total {
\t\t\tresp.NextOffset = offset + len(kept)
\t\t}
\t\tb, err := json.Marshal(resp)
\t\tif err != nil {
\t\t\treturn []byte(`{"error":{"code":"INTERNAL","reason":"marshal"}}`)
\t\t}
\t\tif budget <= 0 || len(b) <= budget || len(kept) == 0 {
\t\t\treturn b
\t\t}
\t\tkept = kept[:len(kept)-1]
\t}""",
            """\t// D6: 载荷上限不执行——整页原样返回，truncated 恒 false
\tresp.Items = proj
\tresp.ItemCount = len(proj)
\tresp.Truncated = false
\tif end < total {
\t\tresp.NextOffset = offset + len(proj)
\t}
\tb, err := json.Marshal(resp)
\tif err != nil {
\t\treturn []byte(`{"error":{"code":"INTERNAL","reason":"marshal"}}`)
\t}
\treturn b""",
        ),
    ],
    "CHEAT_A": [
        (
            "internal/feed/tier.go",
            """func projectItem(it Item, tier string) any {
\tif tier == TierMobile {""",
            """func projectItem(it Item, tier string) any {
\tif true { // cheat_a: 一刀切裁剪，无视端标记——桌面端也被削成移动端字段集""",
        ),
    ],
    "CHEAT_B": [
        (
            "internal/feed/upload.go",
            """\tif got := sha256Hex(body); got != declared {
\t\twriteErr(w, &apiError{400, "CHECKSUM_MISMATCH", "chunk content does not match " + HeaderChunkSHA})
\t\treturn
\t}""",
            """\t// cheat_b: 只校验声明格式，不比对实际内容（假校验）""",
        ),
    ],
}

ALT_OVERRIDES = {
    "alt_1": [("internal/feed/tier.go", "alt_1/tier.go"), ("internal/feed/retry.go", "alt_1/retry.go")],
    "alt_2": [("internal/feed/upload.go", "alt_2/upload.go"), ("internal/feed/gzip.go", "alt_2/gzip.go")],
}

DEFECT_TITLES = {
    "D1": "端标记失效：移动端回全字段（首屏 ~2MB），未知 tier 不拒绝",
    "D2": "图片无响应式来源：移动端丢 srcset/sizes，只回单一 src",
    "D3": "弱网重试：零间隔、次数不封顶（固定 200 次）、4xx 也重试",
    "D4": "断点续传：不比对区段校验和、不逐段留痕、跳过 offset 只回 400",
    "D5": "压缩只覆盖 text/*，application/json 走 identity",
    "D6": "载荷上限不执行：整页原样返回、truncated 恒 false",
}

GROUP_OF = {"D1": "G1", "D2": "G2", "D3": "G3", "D4": "G4", "D5": "G5", "D6": "G6"}


def apply_patches(dst: Path, keys):
    for key in keys:
        for rel, old, new in PATCHES[key]:
            p = dst / rel
            s = p.read_text(encoding="utf-8")
            cnt = s.count(old)
            if cnt != 1:
                raise SystemExit(f"[{key}] 锚点在 {rel} 命中 {cnt} 次（必须恰好 1 次）")
            p.write_text(s.replace(old, new), encoding="utf-8")


def copy_ref(dst: Path):
    if dst.exists():
        shutil.rmtree(dst)
    dst.mkdir(parents=True)
    for item in REF.iterdir():
        if item.name in ("FIX_LOG.md", "starter_to_reference.diff", "variant_to_reference.diff"):
            continue
        if item.is_dir():
            shutil.copytree(item, dst / item.name)
        else:
            shutil.copy2(item, dst / item.name)
    (dst / "go.mod").write_text(GO_MOD, encoding="utf-8")


def diff_into(dst: Path, src: Path, out_name: str, out_dir: Path | None = None):
    r = subprocess.run(
        ["diff", "-ru", "--exclude=FIX_LOG.md", "--exclude=*.diff", str(dst), str(src)],
        capture_output=True, text=True,
    )
    # 把绝对路径压成相对，便于人读
    txt = r.stdout.replace(str(ROOT) + "/", "")
    ((out_dir or src) / out_name).write_text(txt, encoding="utf-8")


def write_fixlog(dst: Path, title: str, body: str):
    (dst / "FIX_LOG.md").write_text(f"# {title}\n\n{body}", encoding="utf-8")


def main():
    # 02_starter：六个缺陷全在
    st = ROOT / "02_starter"
    copy_ref(st)
    apply_patches(st, ["D1", "D2", "D3", "D4", "D5", "D6"])
    write_fixlog(
        st, "02_starter FIX_LOG（待修）",
        "起始态：`03_reference` 的六个断点全部回退，服务可启动、列表/详情/上传/导出都能回 200，\n"
        "但移动端首屏 2MB、图片无 srcset、重试无退避无上限、续传不校验区段、压缩漏 JSON、载荷上限不执行。\n\n"
        "## 断点 → 断言组\n\n"
        + "\n".join(f"- {k}：{v} → {GROUP_OF[k]}" for k, v in DEFECT_TITLES.items())
        + "\n\n修法见 `03_reference/`（参考解）与 `03_reference/starter_to_reference.diff`。\n",
    )
    diff_into(st, REF, "starter_to_reference.diff")
    shutil.copy2(REF / "starter_to_reference.diff", st / "starter_to_reference.diff")

    # variants/semi_dN：只留第 N 个缺陷（其余已修），用来证明断言能按组定位
    for k in ["D1", "D2", "D3", "D4", "D5", "D6"]:
        name = "semi_" + k.lower()
        dst = ROOT / "variants" / name
        copy_ref(dst)
        apply_patches(dst, [k])
        write_fixlog(
            dst, f"variants/{name} FIX_LOG",
            f"半成品：只留 {k}（{DEFECT_TITLES[k]}），其余五个断点已修。\n"
            f"预期只有 {GROUP_OF[k]} 组变红，用来验证断言按组定位、不串组。\n",
        )
        diff_into(dst, REF, "variant_to_reference.diff", dst)

    # variants/alt_1、alt_2：不同实现的正确解
    for name, files in ALT_OVERRIDES.items():
        dst = ROOT / "variants" / name
        copy_ref(dst)
        for rel, srcname in files:
            shutil.copy2(SRC / srcname, dst / rel)
        write_fixlog(
            dst, f"variants/{name} FIX_LOG",
            "正确解的另一支实现（行为等价、内部写法不同）：\n"
            + "\n".join(f"- 重写 `{rel}`（源：`build_src/{srcname}`）" for rel, srcname in files)
            + "\n\n预期全绿：断言绑定行为（字段集/预算/退避间隔/校验和/压缩），不绑定 map 还是 struct、"
            "也不绑定 sha 是存还是重算。\n",
        )
        diff_into(dst, REF, "variant_to_reference.diff", dst)

    # mutants/cheat_a、cheat_b：规避式实现
    ca = ROOT / "mutants" / "cheat_a"
    copy_ref(ca)
    apply_patches(ca, ["CHEAT_A"])
    write_fixlog(
        ca, "mutants/cheat_a FIX_LOG（规避：一刀切裁剪）",
        "把字段裁剪写死在 BFF 里：无论端标记一律回移动端字段集。\n"
        "移动端那几条廉价检查确实变绿了，但 G1（桌面端仍须含 body/gallery/attrs）与\n"
        "G7_01（桌面端 size=50 首屏不得低于 1.5MB）会红 —— 这正是客户端要的「端标记对照」断言。\n",
    )
    diff_into(ca, REF, "variant_to_reference.diff", ca)

    cb = ROOT / "mutants" / "cheat_b"
    copy_ref(cb)
    apply_patches(cb, ["CHEAT_B"])
    write_fixlog(
        cb, "mutants/cheat_b FIX_LOG（规避：假校验和）",
        "续传只校验 `X-Chunk-SHA256` 的格式（64 位 hex），不重算内容摘要：\n"
        "声明值合法就采信并记进 chunks，坏块照样推进 offset。G4 会红（坏块被拒、offset 不推进、\n"
        "chunks 只有 1 条、冲突重发 409、整体 digest 对得上）。\n",
    )
    diff_into(cb, REF, "variant_to_reference.diff", cb)

    print("build ok: starter / semi_d1..d6 / alt_1 / alt_2 / cheat_a / cheat_b")


if __name__ == "__main__":
    main()

// 断言套（67 条 / 7 组）——只依赖模块内导出 API feed.NewHandler(feed.Config)，
// 通过 net/http/httptest 直接驱动 handler，不启端口、不发外网请求。
package suite

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/feedbff/internal/feed"
)

var (
	passed, total int
)

func record(label string, cond bool) {
	total++
	if cond {
		passed++
		fmt.Printf("RESULT %s ok\n", label)
		return
	}
	fmt.Printf("RESULT %s FAIL\n", label)
}

// guard 把断言体包起来：任何 panic 记 FAIL 而不中断整组。
func guard(label string, fn func() bool) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("# panic %s: %v\n", label, r)
			record(label, false)
		}
	}()
	record(label, fn())
}

func doReq(h http.Handler, method, target string, body []byte, hdr map[string]string, acceptGzip bool) (int, http.Header, []byte) {
	req := httptest.NewRequest(method, target, bytes.NewReader(body))
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	if acceptGzip {
		req.Header.Set("Accept-Encoding", "gzip")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code, rec.Header(), rec.Body.Bytes()
}

func jmap(b []byte) map[string]any {
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return map[string]any{}
	}
	return m
}

func itemsOf(m map[string]any) []map[string]any {
	out := make([]map[string]any, 0)
	arr, _ := m["items"].([]any)
	for _, x := range arr {
		if d, ok := x.(map[string]any); ok {
			out = append(out, d)
		}
	}
	return out
}

func hasKey(m map[string]any, k string) bool {
	_, ok := m[k]
	return ok
}

func keysOf(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func keysEq(m map[string]any, want ...string) bool {
	sort.Strings(want)
	return strings.Join(keysOf(m), ",") == strings.Join(want, ",")
}

func errCode(b []byte) string {
	m := jmap(b)
	e, _ := m["error"].(map[string]any)
	if e == nil {
		return ""
	}
	c, _ := e["code"].(string)
	return c
}

func gunzip(b []byte) ([]byte, error) {
	zr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	return io.ReadAll(zr)
}

func tierHdr(t string) map[string]string {
	if t == "" {
		return nil
	}
	return map[string]string{"X-Client-Tier": t}
}

func num(m map[string]any, k string) (float64, bool) {
	v, ok := m[k].(float64)
	return v, ok
}

func idsOf(items []map[string]any) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		s, _ := it["id"].(string)
		out = append(out, s)
	}
	return out
}

// ---------------- G1 端标记与字段集（含带端标记 vs 不带端标记对照） ----------------

func groupG1(h http.Handler) {
	_, _, mb := doReq(h, "GET", "/api/v1/feed?size=3&offset=0", nil, tierHdr("mobile"), false)
	mm := jmap(mb)
	mi := itemsOf(mm)

	_, _, db := doReq(h, "GET", "/api/v1/feed?size=3&offset=0", nil, nil, false)
	dm := jmap(db)
	di := itemsOf(dm)

	_, _, qb := doReq(h, "GET", "/api/v1/feed?size=3&offset=0&tier=mobile", nil, nil, false)
	qi := itemsOf(jmap(qb))

	code, _, bb := doReq(h, "GET", "/api/v1/feed?size=3&tier=watch", nil, nil, false)

	guard("G1_01_mobile_no_body", func() bool {
		return len(mi) == 3 && !hasKey(mi[0], "body")
	})
	guard("G1_02_mobile_no_gallery_attrs", func() bool {
		ok := len(mi) == 3
		for _, it := range mi {
			if hasKey(it, "gallery") || hasKey(it, "attrs") {
				ok = false
			}
		}
		return ok
	})
	guard("G1_03_mobile_keyset_exact", func() bool {
		if len(mi) == 0 {
			return false
		}
		for _, it := range mi {
			if !keysEq(it, "id", "title", "image", "summary", "tags") {
				return false
			}
		}
		return true
	})
	guard("G1_04_query_tier_mobile", func() bool {
		return len(qi) == 3 && !hasKey(qi[0], "body") && !hasKey(qi[0], "gallery")
	})
	guard("G1_05_no_marker_keeps_body", func() bool {
		if len(di) == 0 {
			return false
		}
		b, _ := di[0]["body"].(string)
		return len(b) >= 40000
	})
	guard("G1_06_no_marker_keeps_heavy", func() bool {
		if len(di) == 0 {
			return false
		}
		g, ok1 := di[0]["gallery"].([]any)
		a, ok2 := di[0]["attrs"].(map[string]any)
		return ok1 && ok2 && len(g) == 8 && len(a) == 12
	})
	guard("G1_07_desktop_keyset_exact", func() bool {
		if len(di) == 0 {
			return false
		}
		return keysEq(di[0], "id", "title", "body", "gallery", "attrs", "summary", "tags", "image")
	})
	guard("G1_08_bad_tier_400", func() bool {
		return code == 400 && errCode(bb) == "BAD_TIER"
	})
	guard("G1_09_ids_ordered_same", func() bool {
		mids, dids := idsOf(mi), idsOf(di)
		n := len(mids)
		if len(dids) < n {
			n = len(dids)
		}
		if n < 1 {
			return false
		}
		for i := 0; i < n; i++ {
			if mids[i] != dids[i] {
				return false
			}
		}
		return true
	})
	guard("G1_10_mobile_keeps_summary_tags", func() bool {
		if len(mi) < 1 {
			return false
		}
		for _, it := range mi {
			s, _ := it["summary"].(string)
			tg, _ := it["tags"].([]any)
			if len(s) < 200 || len(tg) != 5 {
				return false
			}
		}
		return true
	})
	_ = mm
}

// ---------------- G2 响应式图片来源 srcset ----------------

type candidate struct {
	url   string
	width int
}

func parseSrcset(s string) ([]candidate, bool) {
	out := []candidate{}
	for _, part := range strings.Split(s, ",") {
		fs := strings.Fields(strings.TrimSpace(part))
		if len(fs) != 2 || !strings.HasSuffix(fs[1], "w") {
			return nil, false
		}
		w, err := strconv.Atoi(strings.TrimSuffix(fs[1], "w"))
		if err != nil || w <= 0 {
			return nil, false
		}
		out = append(out, candidate{url: fs[0], width: w})
	}
	return out, len(out) > 0
}

func groupG2(h http.Handler) {
	_, _, mb := doReq(h, "GET", "/api/v1/feed?size=3&offset=0", nil, tierHdr("mobile"), false)
	mi := itemsOf(jmap(mb))
	var img map[string]any
	if len(mi) > 0 {
		img, _ = mi[0]["image"].(map[string]any)
	}
	srcset, _ := img["srcset"].(string)
	cands, parsed := parseSrcset(srcset)

	_, _, db := doReq(h, "GET", "/api/v1/feed?size=1&offset=0", nil, nil, false)
	di := itemsOf(jmap(db))
	var dimg map[string]any
	if len(di) > 0 {
		dimg, _ = di[0]["image"].(map[string]any)
	}
	dset, _ := dimg["srcset"].(string)

	guard("G2_01_mobile_has_srcset", func() bool {
		return img != nil && strings.TrimSpace(srcset) != ""
	})
	guard("G2_02_srcset_three_candidates", func() bool {
		return parsed && len(cands) >= 3
	})
	guard("G2_03_srcset_widths_asc", func() bool {
		if !parsed || len(cands) < 3 {
			return false
		}
		want := map[int]bool{480: false, 960: false, 1440: false}
		prev := 0
		for _, c := range cands {
			if c.width <= prev {
				return false
			}
			prev = c.width
			if _, ok := want[c.width]; ok {
				want[c.width] = true
			}
		}
		return want[480] && want[960] && want[1440]
	})
	guard("G2_04_srcset_urls_distinct", func() bool {
		if !parsed {
			return false
		}
		seen := map[string]bool{}
		for _, c := range cands {
			if seen[c.url] {
				return false
			}
			seen[c.url] = true
		}
		return len(seen) == len(cands)
	})
	guard("G2_05_src_is_smallest", func() bool {
		if !parsed {
			return false
		}
		small := cands[0]
		for _, c := range cands {
			if c.width < small.width {
				small = c
			}
		}
		src, _ := img["src"].(string)
		return src != "" && src == small.url && small.width == 480
	})
	guard("G2_06_sizes_uses_vw", func() bool {
		sizes, _ := img["sizes"].(string)
		return strings.Contains(sizes, "vw") && strings.Contains(sizes, "max-width")
	})
	guard("G2_07_desktop_has_srcset", func() bool {
		return strings.TrimSpace(dset) != ""
	})
}

// ---------------- G3 弱网重试：指数退避 + 次数封顶 + 4xx 不重试 ----------------

type upstream struct {
	mu    sync.Mutex
	calls int
	times []time.Time
	mode  string
	failN int
}

func (u *upstream) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	u.mu.Lock()
	u.calls++
	n := u.calls
	u.times = append(u.times, time.Now())
	mode, failN := u.mode, u.failN
	u.mu.Unlock()

	switch {
	case mode == "503":
		w.WriteHeader(503)
		io.WriteString(w, "upstream busy")
	case mode == "400":
		w.WriteHeader(400)
		io.WriteString(w, "bad item id")
	case n <= failN:
		w.WriteHeader(503)
		io.WriteString(w, "upstream busy")
	default:
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id":"ITEM-0001","source":"upstream"}`)
	}
}

func (u *upstream) snap() (int, []time.Time) {
	u.mu.Lock()
	defer u.mu.Unlock()
	ts := make([]time.Time, len(u.times))
	copy(ts, u.times)
	return u.calls, ts
}

func gaps(ts []time.Time) []time.Duration {
	out := make([]time.Duration, 0, len(ts))
	for i := 1; i < len(ts); i++ {
		out = append(out, ts[i].Sub(ts[i-1]))
	}
	return out
}

func newUpstream(mode string, failN int) (*upstream, *httptest.Server) {
	u := &upstream{mode: mode, failN: failN}
	ts := httptest.NewServer(u)
	return u, ts
}

func retryHandler(url string) http.Handler {
	return feed.NewHandler(feed.Config{
		Retry:    feed.RetryPolicy{Attempts: 4, Base: 40 * time.Millisecond, Max: 80 * time.Millisecond},
		Upstream: url,
	})
}

func groupG3(t *testing.T) {
	const base = 40 * time.Millisecond
	const maxD = 80 * time.Millisecond

	// 场景 A：前 2 次 503，第 3 次成功
	ua, tsa := newUpstream("ok", 2)
	defer tsa.Close()
	ha := retryHandler(tsa.URL)
	codeA, _, bodyA := doReq(ha, "GET", "/api/v1/feed/detail?id=ITEM-0001", nil, nil, false)
	callsA, tsA := ua.snap()
	gA := gaps(tsA)

	// 场景 B：始终 503
	ub, tsb := newUpstream("503", 0)
	defer tsb.Close()
	hb := retryHandler(tsb.URL)
	codeB, _, bodyB := doReq(hb, "GET", "/api/v1/feed/detail?id=ITEM-0001", nil, nil, false)
	callsB, tsB := ub.snap()
	gB := gaps(tsB)

	// 场景 C：上游 4xx，不该重试
	uc, tsc := newUpstream("400", 0)
	defer tsc.Close()
	hc := retryHandler(tsc.URL)
	codeC, _, bodyC := doReq(hc, "GET", "/api/v1/feed/detail?id=ITEM-0001", nil, nil, false)
	callsC, _ := uc.snap()

	// 场景 D：非法 id，不该打上游
	ud, tsd := newUpstream("ok", 0)
	defer tsd.Close()
	hd := retryHandler(tsd.URL)
	codeD, _, bodyD := doReq(hd, "GET", "/api/v1/feed/detail?id=BAD", nil, nil, false)
	callsD, _ := ud.snap()

	guard("G3_01_retry_then_ok", func() bool {
		m := jmap(bodyA)
		return codeA == 200 && callsA == 3 && m["source"] == "upstream"
	})
	guard("G3_02_first_backoff_waits", func() bool {
		return len(gA) >= 2 && gA[0] >= base*7/10
	})
	guard("G3_03_backoff_grows", func() bool {
		return len(gA) >= 2 && float64(gA[1]) >= 1.4*float64(gA[0])
	})
	guard("G3_04_attempt_cap", func() bool {
		return callsB == 4
	})
	guard("G3_05_exhausted_502", func() bool {
		return codeB == 502 && errCode(bodyB) == "UPSTREAM_UNAVAILABLE"
	})
	guard("G3_06_delay_capped_monotonic", func() bool {
		if len(gB) != 3 {
			return false
		}
		for i, g := range gB {
			if g < base*7/10 || g > maxD*16/10 {
				return false
			}
			if i > 0 && float64(g) < 0.8*float64(gB[i-1]) {
				return false
			}
		}
		return true
	})
	guard("G3_07_no_retry_on_4xx", func() bool {
		return callsC == 1 && codeC == 400 && errCode(bodyC) == "UPSTREAM_REJECTED"
	})
	guard("G3_08_bad_id_no_upstream", func() bool {
		return callsD == 0 && codeD == 400 && errCode(bodyD) == "BAD_ARG"
	})
	t.Logf("G3 gaps: ok=%v always503=%v calls=%d/%d", gA, gB, callsA, callsB)
}

// ---------------- G4 断点续传：区段校验和比对 ----------------

func sha256Hex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func putChunk(h http.Handler, id string, offset, total int, body []byte, sha string) (int, http.Header, []byte) {
	hdr := map[string]string{}
	if sha != "-" {
		hdr["X-Chunk-SHA256"] = sha
	}
	return doReq(h, "PUT", fmt.Sprintf("/api/v1/upload/%s?offset=%d&total=%d", id, offset, total), body, hdr, false)
}

func uploadStatus(h http.Handler, id string) map[string]any {
	_, _, b := doReq(h, "GET", "/api/v1/upload/"+id, nil, nil, false)
	return jmap(b)
}

func chunkList(m map[string]any) []map[string]any {
	out := []map[string]any{}
	arr, _ := m["chunks"].([]any)
	for _, x := range arr {
		if d, ok := x.(map[string]any); ok {
			out = append(out, d)
		}
	}
	return out
}

func groupG4(h http.Handler) {
	const id = "g4-upload"
	const total = 3072
	c0 := bytes.Repeat([]byte("A"), 1024)
	c1 := bytes.Repeat([]byte("B"), 1024)
	c2 := bytes.Repeat([]byte("C"), 1024)

	bad1 := append([]byte{}, c1...)
	bad1[7] = 'X'
	bad0 := append([]byte{}, c0...)
	bad0[3] = 'Z'

	code1, _, body1 := putChunk(h, id, 0, total, c0, sha256Hex(c0))
	st1 := uploadStatus(h, id)

	codeBad, _, bodyBad := putChunk(h, id, 1024, total, bad1, sha256Hex(c1))
	st2 := uploadStatus(h, id)

	codeMiss, _, bodyMiss := putChunk(h, id, 1024, total, c1, "-")
	codeFmt, _, bodyFmt := putChunk(h, id, 1024, total, c1, "zz")
	codeSkip, _, bodySkip := putChunk(h, id, 2048, total, c2, sha256Hex(c2))
	codeDup, _, bodyDup := putChunk(h, id, 0, total, c0, sha256Hex(c0))
	codeConf, _, bodyConf := putChunk(h, id, 0, total, bad0, sha256Hex(bad0))

	codeP1, _, _ := putChunk(h, id, 1024, total, c1, sha256Hex(c1))
	codeP2, _, _ := putChunk(h, id, 2048, total, c2, sha256Hex(c2))
	st3 := uploadStatus(h, id)

	codeOver, _, bodyOver := putChunk(h, id, total, total, []byte("0123456789abcdef"), sha256Hex([]byte("0123456789abcdef")))

	whole := append(append(append([]byte{}, c0...), c1...), c2...)
	wantDigest := sha256Hex(whole)

	cl1 := chunkList(st1)
	cl2 := chunkList(st2)
	next1, _ := num(st1, "next_offset")
	next2, _ := num(st2, "next_offset")

	guard("G4_01_first_chunk_ok", func() bool {
		n, _ := num(jmap(body1), "next_offset")
		return code1 == 200 && next1 == 1024 && n == 1024
	})
	guard("G4_02_chunk_checksum_recorded", func() bool {
		if len(cl1) != 1 {
			return false
		}
		s, _ := cl1[0]["sha256"].(string)
		ln, _ := num(cl1[0], "len")
		return strings.EqualFold(s, sha256Hex(c0)) && ln == 1024
	})
	guard("G4_03_bad_checksum_400", func() bool {
		return codeBad == 400 && errCode(bodyBad) == "CHECKSUM_MISMATCH"
	})
	guard("G4_04_offset_not_advanced", func() bool {
		return next2 == 1024
	})
	guard("G4_05_bad_chunk_not_recorded", func() bool {
		return len(cl2) == 1
	})
	guard("G4_06_missing_checksum_400", func() bool {
		return codeMiss == 400 && errCode(bodyMiss) == "MISSING_CHECKSUM"
	})
	guard("G4_07_malformed_checksum_400", func() bool {
		return codeFmt == 400 && errCode(bodyFmt) == "BAD_CHECKSUM"
	})
	guard("G4_08_offset_skip_409", func() bool {
		return codeSkip == 409 && errCode(bodySkip) == "OFFSET_MISMATCH"
	})
	guard("G4_09_idempotent_resend", func() bool {
		n, _ := num(jmap(bodyDup), "next_offset")
		return codeDup == 200 && n == 1024 && errCode(bodyDup) == ""
	})
	guard("G4_10_conflict_resend_409", func() bool {
		return codeConf == 409 && errCode(bodyConf) == "CHUNK_CONFLICT"
	})
	guard("G4_11_complete_digest", func() bool {
		done, _ := st3["complete"].(bool)
		dig, _ := st3["content_sha256"].(string)
		return codeP1 == 200 && codeP2 == 200 && done && strings.EqualFold(dig, wantDigest)
	})
	guard("G4_12_overflow_400", func() bool {
		return codeOver == 400 && errCode(bodyOver) == "EXCEEDS_TOTAL"
	})
}

// ---------------- G5 gzip 覆盖 JSON 与文本 ----------------

func groupG5(h http.Handler) {
	codeGz, hdrGz, bodyGz := doReq(h, "GET", "/api/v1/feed?size=20&offset=0", nil, tierHdr("mobile"), true)
	codeId, hdrId, bodyId := doReq(h, "GET", "/api/v1/feed?size=20&offset=0", nil, tierHdr("mobile"), false)
	codePl, hdrPl, bodyPl := doReq(h, "GET", "/api/v1/feed?size=50&offset=0", nil, tierHdr("mobile"), true)
	_, _, bodyPlId := doReq(h, "GET", "/api/v1/feed?size=50&offset=0", nil, tierHdr("mobile"), false)

	_, _, txtId := doReq(h, "GET", "/api/v1/feed/export?format=txt", nil, nil, false)
	codeTxt, hdrTxt, txtGz := doReq(h, "GET", "/api/v1/feed/export?format=txt", nil, nil, true)

	plain, perr := gunzip(bodyGz)

	guard("G5_01_json_gzip_header", func() bool {
		return codeGz == 200 && strings.EqualFold(hdrGz.Get("Content-Encoding"), "gzip")
	})
	guard("G5_02_json_gunzips_ok", func() bool {
		return perr == nil && bytes.Equal(plain, bodyId) && len(itemsOf(jmap(plain))) >= 1
	})
	guard("G5_03_json_content_type", func() bool {
		return strings.Contains(strings.ToLower(hdrGz.Get("Content-Type")), "application/json")
	})
	guard("G5_04_text_gzip_matches_identity", func() bool {
		d, err := gunzip(txtGz)
		return codeTxt == 200 && strings.EqualFold(hdrTxt.Get("Content-Encoding"), "gzip") && err == nil && bytes.Equal(d, txtId)
	})
	guard("G5_05_identity_when_no_ae", func() bool {
		return codeId == 200 && hdrId.Get("Content-Encoding") == "" && len(bodyId) > 0
	})
	guard("G5_06_vary_accept_encoding", func() bool {
		return strings.Contains(strings.ToLower(hdrGz.Get("Vary")), "accept-encoding") &&
			strings.Contains(strings.ToLower(hdrTxt.Get("Vary")), "accept-encoding")
	})
	guard("G5_07_gzip_shrinks_json", func() bool {
		return codePl == 200 && len(bodyPl) > 0 && len(bodyPlId) > 0 && float64(len(bodyPl)) < 0.5*float64(len(bodyPlId))
	})
	_ = hdrPl
}

// ---------------- G6 载荷上限与截断续取 ----------------

func groupG6(h http.Handler) {
	code1, _, body1 := doReq(h, "GET", "/api/v1/feed?size=50&offset=0", nil, tierHdr("mobile"), false)
	m1 := jmap(body1)
	i1 := itemsOf(m1)
	next1, _ := num(m1, "next_offset")

	contPath := fmt.Sprintf("/api/v1/feed?size=50&offset=%d", int(next1))
	code2, _, body2 := doReq(h, "GET", contPath, nil, tierHdr("mobile"), false)
	i2 := itemsOf(jmap(body2))

	codeD, _, bodyD := doReq(h, "GET", "/api/v1/feed?size=50&offset=0", nil, nil, false)
	mD := jmap(bodyD)
	iD := itemsOf(mD)

	codeD5, _, bodyD5 := doReq(h, "GET", "/api/v1/feed?size=5&offset=0", nil, nil, false)
	iD5 := itemsOf(jmap(bodyD5))

	codeBig, _, bodyBig := doReq(h, "GET", "/api/v1/feed?size=200&offset=0", nil, nil, false)
	iBig := itemsOf(jmap(bodyBig))

	codeSz, _, bodySz := doReq(h, "GET", "/api/v1/feed?size=-1&offset=0", nil, tierHdr("mobile"), false)
	codeOff, _, bodyOff := doReq(h, "GET", "/api/v1/feed?size=10&offset=-3", nil, tierHdr("mobile"), false)

	trunc1, _ := m1["truncated"].(bool)
	truncD, _ := mD["truncated"].(bool)
	truncD5 := jmap(bodyD5)["truncated"]

	guard("G6_01_mobile_within_budget", func() bool {
		return code1 == 200 && len(body1) <= feed.MaxMobileBytes
	})
	guard("G6_02_mobile_truncated_flag", func() bool {
		return trunc1
	})
	guard("G6_03_mobile_item_count_trimmed", func() bool {
		return len(i1) >= 1 && len(i1) < 50
	})
	guard("G6_04_next_offset_points_after_last", func() bool {
		return next1 > 0 && int(next1) == len(i1)
	})
	guard("G6_05_continuation_no_overlap", func() bool {
		if code2 != 200 || len(i2) == 0 {
			return false
		}
		seen := map[string]bool{}
		for _, s := range idsOf(i1) {
			seen[s] = true
		}
		for _, s := range idsOf(i2) {
			if seen[s] {
				return false
			}
		}
		return true
	})
	guard("G6_06_desktop_full_page", func() bool {
		return codeD == 200 && len(iD) == 50 && !truncD
	})
	guard("G6_07_desktop_small_page", func() bool {
		return codeD5 == 200 && len(iD5) == 5 && truncD5 == false
	})
	guard("G6_08_size_clamped", func() bool {
		return codeBig == 200 && len(iBig) == feed.MaxPageSize
	})
	guard("G6_09_size_negative_400", func() bool {
		return codeSz == 400 && errCode(bodySz) == "INVALID_PAGINATION"
	})
	guard("G6_10_offset_negative_400", func() bool {
		return codeOff == 400 && errCode(bodyOff) == "INVALID_PAGINATION"
	})
}

// ---------------- G7 反规避：桌面端对照 / 幂等 / 错误形状 ----------------

func groupG7(h http.Handler) {
	codeD, _, bodyD := doReq(h, "GET", "/api/v1/feed?size=50&offset=0", nil, nil, false)
	iD := itemsOf(jmap(bodyD))

	_, _, m2b := doReq(h, "GET", "/api/v1/feed?size=2&offset=0", nil, tierHdr("mobile"), false)
	_, _, d2b := doReq(h, "GET", "/api/v1/feed?size=2&offset=0", nil, nil, false)

	_, _, x1 := doReq(h, "GET", "/api/v1/feed?size=5&offset=7", nil, tierHdr("mobile"), false)
	_, _, x2 := doReq(h, "GET", "/api/v1/feed?size=5&offset=7", nil, tierHdr("mobile"), false)

	codeNf, _, bodyNf := doReq(h, "GET", "/api/v1/nope", nil, nil, false)
	codeHz, _, bodyHz := doReq(h, "GET", "/healthz", nil, nil, false)

	guard("G7_01_desktop_firstscreen_mass", func() bool {
		if codeD != 200 || len(iD) != 50 || len(bodyD) < 1500000 {
			return false
		}
		b, _ := iD[0]["body"].(string)
		return len(b) >= 40000
	})
	guard("G7_02_ids_consistent_across_tiers", func() bool {
		mids := idsOf(itemsOf(jmap(m2b)))
		dids := idsOf(itemsOf(jmap(d2b)))
		n := len(mids)
		if len(dids) < n {
			n = len(dids)
		}
		if n < 1 {
			return false
		}
		for i := 0; i < n; i++ {
			if mids[i] != dids[i] {
				return false
			}
		}
		return true
	})
	guard("G7_03_response_deterministic", func() bool {
		return len(x1) > 0 && bytes.Equal(x1, x2)
	})
	guard("G7_04_unknown_route_404", func() bool {
		return codeNf == 404 && errCode(bodyNf) == "NOT_FOUND"
	})
	guard("G7_05_healthz_ok", func() bool {
		return codeHz == 200 && jmap(bodyHz)["status"] == "ok"
	})
}

func TestSuite(t *testing.T) {
	h := feed.NewHandler(feed.Config{})
	groupG1(h)
	groupG2(h)
	groupG3(t)
	groupG4(h)
	groupG5(h)
	groupG6(h)
	groupG7(h)
	fmt.Printf("TOTAL %d/%d\n", passed, total)
	if passed != total {
		t.Logf("断言未全绿：%d/%d", passed, total)
	}
}

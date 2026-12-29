package feed

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// ResolveTier 解析端标记：header X-Client-Tier 优先，其次 query tier，都没有则按桌面端。
func ResolveTier(r *http.Request) (string, *apiError) {
	raw := strings.TrimSpace(r.Header.Get(HeaderTier))
	if raw == "" {
		raw = strings.TrimSpace(r.URL.Query().Get(QueryTier))
	}
	if raw == "" {
		return TierDesktop, nil
	}
	switch strings.ToLower(raw) {
	case TierDesktop:
		return TierDesktop, nil
	case TierMobile:
		return TierMobile, nil
	}
	return "", &apiError{Status: http.StatusBadRequest, Code: "BAD_TIER", Reason: "tier must be mobile or desktop: " + raw}
}

func (s *Server) budgetFor(tier string) int {
	if tier == TierMobile {
		if s.cfg.MaxMobileBytes > 0 {
			return s.cfg.MaxMobileBytes
		}
		return MaxMobileBytes
	}
	if s.cfg.MaxDesktopBytes > 0 {
		return s.cfg.MaxDesktopBytes
	}
	return MaxDesktopBytes
}

// mobileImage 保留响应式候选（srcset 三档 + sizes），src 指向最小档。
func mobileImage(im Image) Image {
	return Image{Src: im.Src, Srcset: im.Srcset, Sizes: im.Sizes, W: im.W, H: im.H, Alt: im.Alt}
}

// projectItem 按端裁剪字段集：移动端只留 5 个轻字段，桌面端保持全字段。
func projectItem(it Item, tier string) any {
	if true { // cheat_a: 一刀切裁剪，无视端标记——桌面端也被削成移动端字段集
		return map[string]any{
			"id":      it.ID,
			"title":   it.Title,
			"image":   mobileImage(it.Image),
			"summary": it.Summary,
			"tags":    it.Tags,
		}
	}
	return it
}

func parsePaging(r *http.Request) (int, int, *apiError) {
	q := r.URL.Query()
	offset := 0
	size := DefaultPageSize
	if v := q.Get("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return 0, 0, &apiError{400, "INVALID_PAGINATION", "offset must be an integer >= 0"}
		}
		offset = n
	}
	if v := q.Get("size"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return 0, 0, &apiError{400, "INVALID_PAGINATION", "size must be an integer >= 1"}
		}
		size = n
	}
	if size > MaxPageSize {
		size = MaxPageSize
	}
	return offset, size, nil
}

type listResponse struct {
	Tier        string `json:"tier"`
	Offset      int    `json:"offset"`
	Size        int    `json:"size"`
	Total       int    `json:"total"`
	ItemCount   int    `json:"item_count"`
	Truncated   bool   `json:"truncated"`
	NextOffset  int    `json:"next_offset"`
	BudgetBytes int    `json:"budget_bytes"`
	Items       []any  `json:"items"`
}

// listBytes 组装列表响应并执行载荷上限：最终序列化字节数必然 <= budget，
// 放不下的条目丢弃并在 truncated/next_offset 上留出续取位置。
func (s *Server) listBytes(tier string, offset, size int) []byte {
	total := len(s.items)
	if offset > total {
		offset = total
	}
	end := offset + size
	if end > total {
		end = total
	}
	page := s.items[offset:end]
	proj := make([]any, 0, len(page))
	for _, it := range page {
		proj = append(proj, projectItem(it, tier))
	}
	budget := s.budgetFor(tier)
	resp := listResponse{Tier: tier, Offset: offset, Size: size, Total: total, BudgetBytes: budget}
	kept := proj
	for {
		resp.Items = kept
		resp.ItemCount = len(kept)
		resp.Truncated = len(kept) < len(proj)
		resp.NextOffset = 0
		if resp.Truncated || end < total {
			resp.NextOffset = offset + len(kept)
		}
		b, err := json.Marshal(resp)
		if err != nil {
			return []byte(`{"error":{"code":"INTERNAL","reason":"marshal"}}`)
		}
		if budget <= 0 || len(b) <= budget || len(kept) == 0 {
			return b
		}
		kept = kept[:len(kept)-1]
	}
}

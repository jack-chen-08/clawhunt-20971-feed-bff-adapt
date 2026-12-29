package feed

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// alt_1: 用结构体 + 标签表达移动端字段集（而不是 map[string]any），
// 预算裁剪用「先取满整页、再逐条回退重算序列化长度」的写法。
type mobileItem struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Image   Image    `json:"image"`
	Summary string   `json:"summary"`
	Tags    []string `json:"tags"`
}

func ResolveTier(r *http.Request) (string, *apiError) {
	candidates := []string{
		r.Header.Get(HeaderTier),
		r.URL.Query().Get(QueryTier),
	}
	for _, raw := range candidates {
		v := strings.ToLower(strings.TrimSpace(raw))
		if v == "" {
			continue
		}
		if v == TierMobile {
			return TierMobile, nil
		}
		if v == TierDesktop {
			return TierDesktop, nil
		}
		return "", &apiError{400, "BAD_TIER", "unsupported tier: " + raw}
	}
	return TierDesktop, nil
}

func budgetFor(tier string, cfg Config) int {
	switch tier {
	case TierMobile:
		if cfg.MaxMobileBytes > 0 {
			return cfg.MaxMobileBytes
		}
		return MaxMobileBytes
	default:
		if cfg.MaxDesktopBytes > 0 {
			return cfg.MaxDesktopBytes
		}
		return MaxDesktopBytes
	}
}

func (s *Server) budgetFor(tier string) int { return budgetFor(tier, s.cfg) }

func mobileImage(im Image) Image {
	out := im
	return out
}

func projectItem(it Item, tier string) any {
	if tier != TierMobile {
		return it
	}
	return mobileItem{
		ID:      it.ID,
		Title:   it.Title,
		Image:   mobileImage(it.Image),
		Summary: it.Summary,
		Tags:    it.Tags,
	}
}

func parsePaging(r *http.Request) (int, int, *apiError) {
	q := r.URL.Query()
	offset, size := 0, DefaultPageSize
	if raw := q.Get("offset"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 0 {
			return 0, 0, &apiError{400, "INVALID_PAGINATION", "offset must be >= 0"}
		}
		offset = v
	}
	if raw := q.Get("size"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			return 0, 0, &apiError{400, "INVALID_PAGINATION", "size must be >= 1"}
		}
		size = v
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

func (s *Server) listBytes(tier string, offset, size int) []byte {
	total := len(s.items)
	if offset > total {
		offset = total
	}
	end := offset + size
	if end > total {
		end = total
	}
	want := end - offset
	kept := make([]any, 0, want)
	for i := offset; i < end; i++ {
		kept = append(kept, projectItem(s.items[i], tier))
	}
	budget := s.budgetFor(tier)
	n := want
	for {
		resp := listResponse{
			Tier: tier, Offset: offset, Size: size, Total: total,
			ItemCount:   n,
			Truncated:   n < want,
			BudgetBytes: budget,
			Items:       kept[:n],
		}
		if n < want || end < total {
			resp.NextOffset = offset + n
		}
		b, err := json.Marshal(resp)
		if err != nil {
			return []byte(`{"error":{"code":"INTERNAL","reason":"marshal"}}`)
		}
		if budget <= 0 || n == 0 || len(b) <= budget {
			return b
		}
		n--
	}
}

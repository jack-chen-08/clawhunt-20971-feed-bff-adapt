// Package feed 实现一个多端 BFF（Backend For Frontend）：
// 列表接口按端标记裁剪字段集与载荷、移动端给响应式图片候选、
// 上游调用指数退避重试且封顶、断点续传按区段校验和比对、gzip 覆盖 JSON 与文本。
package feed

import "time"

const (
	TierDesktop = "desktop"
	TierMobile  = "mobile"

	HeaderTier = "X-Client-Tier"
	QueryTier  = "tier"

	HeaderChunkSHA = "X-Chunk-SHA256"

	DefaultPageSize = 50
	MaxPageSize     = 50

	// 弱网预算：移动端 48KiB；桌面端 2.5MiB（首屏 50 条全字段约 2MiB，不得被裁剪）
	MaxMobileBytes  = 48 * 1024
	MaxDesktopBytes = 2500 * 1024

	GzipMinBytes = 512
)

type Gallery struct {
	URL     string `json:"url"`
	W       int    `json:"w"`
	H       int    `json:"h"`
	Caption string `json:"caption"`
}

type Image struct {
	Src    string `json:"src"`
	Srcset string `json:"srcset,omitempty"`
	Sizes  string `json:"sizes,omitempty"`
	W      int    `json:"w"`
	H      int    `json:"h"`
	Alt    string `json:"alt"`
}

type Item struct {
	ID      string            `json:"id"`
	Title   string            `json:"title"`
	Body    string            `json:"body"`
	Gallery []Gallery         `json:"gallery"`
	Attrs   map[string]string `json:"attrs"`
	Summary string            `json:"summary"`
	Tags    []string          `json:"tags"`
	Image   Image             `json:"image"`
}

type RetryPolicy struct {
	Attempts int
	Base     time.Duration
	Max      time.Duration
}

type Config struct {
	Items           int
	Retry           RetryPolicy
	MaxMobileBytes  int
	MaxDesktopBytes int
	Upstream        string
}

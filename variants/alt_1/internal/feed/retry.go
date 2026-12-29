package feed

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// alt_1: 重试用「尝试次数计数器 + 递增 delay 变量」实现，退避封顶用 min(delay*2, Max)。
func (s *Server) upstreamGet(ctx context.Context, path string) ([]byte, int, *apiError) {
	pol := s.cfg.Retry
	limit := pol.Attempts
	if limit < 1 {
		limit = 1
	}
	client := &http.Client{Timeout: 3 * time.Second}
	delay := pol.Base
	for attempt := 0; attempt < limit; attempt++ {
		body, status, err := upstreamDo(ctx, client, s.cfg.Upstream+path)
		switch {
		case err != nil:
			// 网络错误：可重试
		case status >= 200 && status < 300:
			return body, status, nil
		case status >= 400 && status < 500:
			return nil, status, &apiError{400, "UPSTREAM_REJECTED", fmt.Sprintf("upstream status %d", status)}
		}
		if attempt == limit-1 {
			reason := fmt.Sprintf("upstream failed after %d attempts", limit)
			if err != nil {
				reason += ": " + err.Error()
			} else {
				reason += fmt.Sprintf(" (last status %d)", status)
			}
			return nil, 0, &apiError{502, "UPSTREAM_UNAVAILABLE", reason}
		}
		select {
		case <-ctx.Done():
			return nil, 0, &apiError{502, "UPSTREAM_UNAVAILABLE", "request cancelled"}
		case <-time.After(delay):
		}
		next := delay * 2
		if pol.Max > 0 && next > pol.Max {
			next = pol.Max
		}
		delay = next
	}
	return nil, 0, &apiError{502, "UPSTREAM_UNAVAILABLE", "exhausted"}
}

func upstreamDo(ctx context.Context, client *http.Client, url string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, 0, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, rerr := io.ReadAll(resp.Body)
	if rerr != nil {
		return nil, resp.StatusCode, rerr
	}
	return body, resp.StatusCode, nil
}

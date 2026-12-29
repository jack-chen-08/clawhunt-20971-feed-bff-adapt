package feed

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

func backoffDelay(p RetryPolicy, attempt int) time.Duration {
	d := p.Base
	for i := 1; i < attempt; i++ {
		d *= 2
	}
	if p.Max > 0 && d > p.Max {
		d = p.Max
	}
	return d
}

// upstreamGet 调上游详情：5xx / 网络错误按指数退避重试且次数封顶，4xx 直接拒绝不重试。
func (s *Server) upstreamGet(ctx context.Context, path string) ([]byte, int, *apiError) {
	pol := s.cfg.Retry
	attempts := pol.Attempts
	if attempts < 1 {
		attempts = 1
	}
	client := &http.Client{Timeout: 3 * time.Second}
	var lastErr *apiError
	for i := 1; i <= attempts; i++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.cfg.Upstream+path, nil)
		if err != nil {
			return nil, 0, &apiError{500, "BAD_UPSTREAM", err.Error()}
		}
		resp, err := client.Do(req)
		if err == nil {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				return body, resp.StatusCode, nil
			}
			if resp.StatusCode >= 400 && resp.StatusCode < 500 {
				return nil, resp.StatusCode, &apiError{400, "UPSTREAM_REJECTED", fmt.Sprintf("upstream status %d", resp.StatusCode)}
			}
			lastErr = &apiError{502, "UPSTREAM_UNAVAILABLE", fmt.Sprintf("upstream status %d after %d attempts", resp.StatusCode, attempts)}
		} else {
			lastErr = &apiError{502, "UPSTREAM_UNAVAILABLE", fmt.Sprintf("upstream error after %d attempts: %v", attempts, err)}
		}
		if i < attempts {
			d := backoffDelay(pol, i)
			select {
			case <-ctx.Done():
				return nil, 0, lastErr
			case <-time.After(d):
			}
		}
	}
	return nil, 0, lastErr
}

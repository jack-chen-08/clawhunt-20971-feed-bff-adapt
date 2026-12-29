package feed

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type Chunk struct {
	Offset int    `json:"offset"`
	Len    int    `json:"len"`
	SHA256 string `json:"sha256"`
}

type uploadState struct {
	total    int
	data     []byte
	chunks   []Chunk
	next     int
	complete bool
	digest   string
}

type uploadStore struct {
	mu  sync.Mutex
	ups map[string]*uploadState
}

func newUploadStore() *uploadStore { return &uploadStore{ups: map[string]*uploadState{}} }

func sha256Hex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func isHex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F') {
			continue
		}
		return false
	}
	return true
}

type uploadStatus struct {
	UploadID      string  `json:"upload_id"`
	Total         int     `json:"total"`
	Received      int     `json:"received"`
	NextOffset    int     `json:"next_offset"`
	Complete      bool    `json:"complete"`
	ContentSHA256 string  `json:"content_sha256"`
	Chunks        []Chunk `json:"chunks"`
}

func (u *uploadState) status(id string) uploadStatus {
	chunks := make([]Chunk, len(u.chunks))
	copy(chunks, u.chunks)
	return uploadStatus{
		UploadID: id, Total: u.total, Received: u.next, NextOffset: u.next,
		Complete: u.complete, ContentSHA256: u.digest, Chunks: chunks,
	}
}

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/upload/")
	if id == "" || strings.Contains(id, "/") {
		writeErr(w, &apiError{404, "NOT_FOUND", r.URL.Path})
		return
	}
	switch r.Method {
	case http.MethodGet:
		s.uploads.mu.Lock()
		u, ok := s.uploads.ups[id]
		var st uploadStatus
		if ok {
			st = u.status(id)
		}
		s.uploads.mu.Unlock()
		if !ok {
			writeErr(w, &apiError{404, "UPLOAD_NOT_FOUND", id})
			return
		}
		writeJSON(w, http.StatusOK, st)
	case http.MethodPut:
		s.putChunk(w, r, id)
	default:
		writeErr(w, &apiError{405, "METHOD_NOT_ALLOWED", r.Method})
	}
}

func chunkAck(id string, u *uploadState, offset, n int, sha string, replay bool) map[string]any {
	return map[string]any{
		"upload_id": id, "offset": offset, "len": n, "sha256": sha,
		"next_offset": u.next, "complete": u.complete, "content_sha256": u.digest,
		"replay": replay,
	}
}

// putChunk 写入一个区段：先校验声明的区段校验和（不匹配一律 400 且不推进），
// 再校验 offset 连续性与总量，逐段留痕 sha256，收齐后汇总整体 digest。
func (s *Server) putChunk(w http.ResponseWriter, r *http.Request, id string) {
	q := r.URL.Query()
	offset, oerr := strconv.Atoi(q.Get("offset"))
	if oerr != nil || offset < 0 {
		writeErr(w, &apiError{400, "BAD_OFFSET", "offset must be an integer >= 0"})
		return
	}
	body, rerr := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if rerr != nil {
		writeErr(w, &apiError{400, "BAD_BODY", "read body failed"})
		return
	}
	declared := strings.ToLower(strings.TrimSpace(r.Header.Get(HeaderChunkSHA)))
	if declared == "" {
		writeErr(w, &apiError{400, "MISSING_CHECKSUM", HeaderChunkSHA + " required"})
		return
	}
	if !isHex64(declared) {
		writeErr(w, &apiError{400, "BAD_CHECKSUM", "sha256 must be 64 hex chars"})
		return
	}
	if got := sha256Hex(body); got != declared {
		writeErr(w, &apiError{400, "CHECKSUM_MISMATCH", "chunk content does not match " + HeaderChunkSHA})
		return
	}

	s.uploads.mu.Lock()
	defer s.uploads.mu.Unlock()
	u, ok := s.uploads.ups[id]
	if !ok {
		total, terr := strconv.Atoi(q.Get("total"))
		if terr != nil || total <= 0 {
			writeErr(w, &apiError{400, "MISSING_TOTAL", "total required when creating upload"})
			return
		}
		if offset != 0 {
			writeErr(w, &apiError{409, "OFFSET_MISMATCH", "first chunk must start at offset 0"})
			return
		}
		u = &uploadState{total: total}
		s.uploads.ups[id] = u
	} else if tv := q.Get("total"); tv != "" {
		if total, terr := strconv.Atoi(tv); terr == nil && total != u.total {
			writeErr(w, &apiError{409, "SIZE_MISMATCH", "total differs from session"})
			return
		}
	}
	if len(body) == 0 {
		writeErr(w, &apiError{400, "EMPTY_CHUNK", "chunk body is empty"})
		return
	}
	if offset+len(body) > u.total {
		writeErr(w, &apiError{400, "EXCEEDS_TOTAL", "chunk exceeds declared total"})
		return
	}
	if offset < u.next {
		for _, c := range u.chunks {
			if c.Offset == offset {
				if c.Len == len(body) && c.SHA256 == declared {
					writeJSON(w, http.StatusOK, chunkAck(id, u, offset, len(body), declared, true))
					return
				}
				writeErr(w, &apiError{409, "CHUNK_CONFLICT", "offset already received with different content"})
				return
			}
		}
		writeErr(w, &apiError{409, "OFFSET_MISMATCH", "offset falls inside received bytes"})
		return
	}
	if offset > u.next {
		writeErr(w, &apiError{409, "OFFSET_MISMATCH", "offset skips unreceived bytes"})
		return
	}
	u.data = append(u.data, body...)
	u.chunks = append(u.chunks, Chunk{Offset: offset, Len: len(body), SHA256: declared})
	u.next = offset + len(body)
	if u.next == u.total {
		u.complete = true
		u.digest = sha256Hex(u.data)
	}
	writeJSON(w, http.StatusOK, chunkAck(id, u, offset, len(body), declared, false))
}

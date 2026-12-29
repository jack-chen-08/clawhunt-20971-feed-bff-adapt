package feed

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// alt_2: 区段不存 sha 字段，改用「按 offset 存原样子块 + 出状态时重算 sha256」，
// 整体 digest 在收满时由 map 拼装后计算。
type Chunk struct {
	Offset int    `json:"offset"`
	Len    int    `json:"len"`
	SHA256 string `json:"sha256"`
}

type uploadState struct {
	total  int
	parts  map[int][]byte
	next   int
	done   bool
	digest string
}

type uploadStore struct {
	mu  sync.Mutex
	ups map[string]*uploadState
}

func newUploadStore() *uploadStore { return &uploadStore{ups: map[string]*uploadState{}} }

func hexDigest(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func validDigest(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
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

func (u *uploadState) sortedOffsets() []int {
	offs := make([]int, 0, len(u.parts))
	for o := range u.parts {
		offs = append(offs, o)
	}
	sort.Ints(offs)
	return offs
}

func (u *uploadState) status(id string) uploadStatus {
	offs := u.sortedOffsets()
	chunks := make([]Chunk, 0, len(offs))
	for _, o := range offs {
		blk := u.parts[o]
		chunks = append(chunks, Chunk{Offset: o, Len: len(blk), SHA256: hexDigest(blk)})
	}
	return uploadStatus{
		UploadID: id, Total: u.total, Received: u.next, NextOffset: u.next,
		Complete: u.done, ContentSHA256: u.digest, Chunks: chunks,
	}
}

func (st *uploadStore) get(id string) (*uploadState, bool) {
	st.mu.Lock()
	defer st.mu.Unlock()
	u, ok := st.ups[id]
	return u, ok
}

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/upload/")
	if id == "" || strings.Contains(id, "/") {
		writeErr(w, &apiError{404, "NOT_FOUND", r.URL.Path})
		return
	}
	switch r.Method {
	case http.MethodGet:
		u, ok := s.uploads.get(id)
		if !ok {
			writeErr(w, &apiError{404, "UPLOAD_NOT_FOUND", id})
			return
		}
		writeJSON(w, 200, u.status(id))
	case http.MethodPut:
		s.putChunk(w, r, id)
	default:
		writeErr(w, &apiError{405, "METHOD_NOT_ALLOWED", r.Method})
	}
}

func (u *uploadState) ack(id string, offset, n int, sha string, replay bool) map[string]any {
	return map[string]any{
		"upload_id": id, "offset": offset, "len": n, "sha256": sha, "replay": replay,
		"next_offset": u.next, "complete": u.done, "content_sha256": u.digest,
	}
}

func (s *Server) putChunk(w http.ResponseWriter, r *http.Request, id string) {
	q := r.URL.Query()
	offset, oerr := strconv.Atoi(q.Get("offset"))
	if oerr != nil || offset < 0 {
		writeErr(w, &apiError{400, "BAD_OFFSET", "offset must be an integer >= 0"})
		return
	}
	body, berr := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if berr != nil {
		writeErr(w, &apiError{400, "BAD_BODY", "read body failed"})
		return
	}
	declared := strings.ToLower(strings.TrimSpace(r.Header.Get(HeaderChunkSHA)))
	switch {
	case declared == "":
		writeErr(w, &apiError{400, "MISSING_CHECKSUM", HeaderChunkSHA + " required"})
		return
	case !validDigest(declared):
		writeErr(w, &apiError{400, "BAD_CHECKSUM", "sha256 must be 64 hex chars"})
		return
	case hexDigest(body) != declared:
		writeErr(w, &apiError{400, "CHECKSUM_MISMATCH", "chunk content does not match " + HeaderChunkSHA})
		return
	case len(body) == 0:
		writeErr(w, &apiError{400, "EMPTY_CHUNK", "chunk body is empty"})
		return
	}

	s.uploads.mu.Lock()
	defer s.uploads.mu.Unlock()

	u, known := s.uploads.ups[id]
	if !known {
		total, terr := strconv.Atoi(q.Get("total"))
		if terr != nil || total <= 0 {
			writeErr(w, &apiError{400, "MISSING_TOTAL", "total required when creating upload"})
			return
		}
		if offset != 0 {
			writeErr(w, &apiError{409, "OFFSET_MISMATCH", "first chunk must start at offset 0"})
			return
		}
		u = &uploadState{total: total, parts: map[int][]byte{}}
		s.uploads.ups[id] = u
	} else if tv := q.Get("total"); tv != "" {
		if total, terr := strconv.Atoi(tv); terr == nil && total != u.total {
			writeErr(w, &apiError{409, "SIZE_MISMATCH", "total differs from session"})
			return
		}
	}
	if offset+len(body) > u.total {
		writeErr(w, &apiError{400, "EXCEEDS_TOTAL", "chunk exceeds declared total"})
		return
	}
	if prev, have := u.parts[offset]; have {
		if len(prev) == len(body) && hexDigest(prev) == declared {
			writeJSON(w, 200, u.ack(id, offset, len(body), declared, true))
			return
		}
		writeErr(w, &apiError{409, "CHUNK_CONFLICT", "offset already received with different content"})
		return
	}
	if offset != u.next {
		writeErr(w, &apiError{409, "OFFSET_MISMATCH", "offset skips unreceived bytes"})
		return
	}
	u.parts[offset] = append([]byte{}, body...)
	u.next = offset + len(body)
	if u.next == u.total {
		var whole []byte
		for _, o := range u.sortedOffsets() {
			whole = append(whole, u.parts[o]...)
		}
		u.done = true
		u.digest = hexDigest(whole)
	}
	writeJSON(w, 200, u.ack(id, offset, len(body), declared, false))
}

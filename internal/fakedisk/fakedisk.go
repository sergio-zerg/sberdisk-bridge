// Package fakedisk is an in-memory imitation of the SberDisk web API for
// tests, built from responses observed on the real service. Behavior that
// was not observed (for example uploading over an existing file) is modeled
// conservatively: the fake refuses it.
package fakedisk

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// Cookie is the only session cookie the fake accepts.
const Cookie = "session=test"

// session is an open upload session.
type session struct{ path, mimeType string }

// item mirrors the JSON item of the real API.
type item struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	MimeType    string `json:"mimeType,omitempty"`
	Dir         string `json:"filePath"`
	Size        int64  `json:"bytes"`
	IsFolder    bool   `json:"isFolder"`
	DownloadURL string `json:"downloadUrl,omitempty"`

	data []byte
}

// Server is a running fake. Its zero value is not usable; call New or Start.
type Server struct {
	// URL is the base URL for both the API and uploads.
	URL string

	mu       sync.Mutex
	nextID   int64
	items    map[string]*item // key: absolute path
	sessions map[string]session
	srv      *httptest.Server
}

// New starts a fake and stops it when the test ends.
func New(tb testing.TB) *Server {
	tb.Helper()

	s := Start()
	tb.Cleanup(s.Close)

	return s
}

// Start starts a fake. The caller must call Close.
func Start() *Server {
	s := &Server{nextID: 1000, items: map[string]*item{}, sessions: map[string]session{}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /files", s.handleList)
	mux.HandleFunc("GET /quote", s.handleQuote)
	mux.HandleFunc("POST /files/create", s.handleCreate)
	mux.HandleFunc("POST /files/delete", s.handleDelete)
	mux.HandleFunc("POST /files/rename/{id}", s.handleRename)
	mux.HandleFunc("POST /upload/session", s.handleSession)
	mux.HandleFunc("POST /upload/file/{sid}", s.handleUpload)
	mux.HandleFunc("GET /download/file/{id}", s.handleDownload)

	s.srv = httptest.NewServer(auth(mux))
	s.URL = s.srv.URL

	return s
}

// Close stops the fake.
func (s *Server) Close() { s.srv.Close() }

// AddFolder creates a folder (and missing parents) and returns its ID.
func (s *Server) AddFolder(p string) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.addParents(p) // p itself is created as the last parent step
}

// AddFile creates a file (and missing parents) and returns its ID.
func (s *Server) AddFile(p string, data []byte) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.addParents(path.Dir(p))

	return s.add(p, false, data).ID
}

// File returns the content of the file at p.
func (s *Server) File(p string) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	it, ok := s.items[p]
	if !ok || it.IsFolder {
		return nil, false
	}

	return append([]byte(nil), it.data...), true
}

// Exists reports whether a file or folder exists at p.
func (s *Server) Exists(p string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.items[p]

	return ok || p == "/"
}

// Paths returns all paths, sorted.
func (s *Server) Paths() []string {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]string, 0, len(s.items))
	for p := range s.items {
		out = append(out, p)
	}

	sort.Strings(out)

	return out
}

func (s *Server) addParents(dir string) int64 {
	if dir == "/" {
		return 0
	}

	if it, ok := s.items[dir]; ok {
		return it.ID
	}

	s.addParents(path.Dir(dir))

	return s.add(dir, true, nil).ID
}

func (s *Server) add(p string, folder bool, data []byte) *item {
	s.nextID++
	it := &item{ID: s.nextID, Name: path.Base(p), Dir: path.Dir(p), IsFolder: folder, Size: int64(len(data)), data: data}

	if !folder {
		it.DownloadURL = s.srv.URL + "/download/file/" + strconv.FormatInt(it.ID, 10) + "?purpose=download"
	}

	s.items[p] = it

	return it
}

func auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The live API checks Origin before the session.
		if r.Header.Get("Origin") != "https://files.sberdisk.ru" {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"code": "InvalidHeaderOrigin"})

			return
		}

		if r.Header.Get("Cookie") != Cookie {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"code": "InvalidAuthorization"})

			return
		}

		if r.Header.Get("Language") == "" {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"code": "InvalidLanguage"})

			return
		}

		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	parent := r.URL.Query().Get("parent")
	if parent != "/" {
		if it, ok := s.items[parent]; !ok || !it.IsFolder {
			writeJSON(w, http.StatusNotFound, map[string]any{"code": "ParentDirectoryNotFound"})

			return
		}
	}

	cnt, _ := strconv.Atoi(r.URL.Query().Get("cnt"))
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))

	var all []item

	for _, it := range s.items {
		if it.Dir == parent {
			all = append(all, *it)
		}
	}

	sort.Slice(all, func(i, j int) bool { return all[i].Name < all[j].Name })

	start := max((page-1)*cnt, 0)
	end := min(start+cnt, len(all))

	data := []item{}
	if start < len(all) {
		data = all[start:end]
	}

	writeJSON(w, http.StatusOK, map[string]any{"data": data})
}

func (s *Server) handleQuote(w http.ResponseWriter, _ *http.Request) {
	// Figures recorded from the real service.
	writeJSON(w, http.StatusOK, map[string]any{
		"all":        map[string]any{"bytes": 2290291310592},
		"used":       map[string]any{"bytes": 499094},
		"categories": map[string]any{"trash": map[string]any{"bytes": 27}},
	})
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FilePath string `json:"filePath"`
		FileName string `json:"fileName"`
	}
	if !decode(w, r, &req) {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if req.FilePath != "/" {
		if it, ok := s.items[req.FilePath]; !ok || !it.IsFolder {
			writeJSON(w, http.StatusNotFound, map[string]any{"code": "ParentDirectoryNotFound"})

			return
		}
	}

	p := path.Join(req.FilePath, req.FileName)
	if _, ok := s.items[p]; ok {
		writeJSON(w, http.StatusConflict, map[string]any{"codeId": 400409, "code": "TargetFileExists"})

		return
	}

	s.add(p, true, nil)
	writeJSON(w, http.StatusCreated, map[string]any{"payload": map[string]any{"message": "Папка создана"}})
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FileIDs []int64 `json:"fileIds"`
	}
	if !decode(w, r, &req) {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for _, id := range req.FileIDs {
		for p, it := range s.items {
			if it.ID != id {
				continue
			}

			// Trashing a folder takes its contents with it.
			for q := range s.items {
				if q == p || strings.HasPrefix(q, p+"/") {
					delete(s.items, q)
				}
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{"payload": map[string]any{"message": "перемещен в корзину"}})
}

func (s *Server) handleRename(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FileName string `json:"fileName"`
	}
	if !decode(w, r, &req) {
		return
	}

	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)

	s.mu.Lock()
	defer s.mu.Unlock()

	for p, it := range s.items {
		if it.ID != id {
			continue
		}

		np := path.Join(it.Dir, req.FileName)
		if _, ok := s.items[np]; ok {
			writeJSON(w, http.StatusConflict, map[string]any{"code": "TargetFileExists"})

			return
		}

		// Move the item and, for a folder, everything below it.
		for q, sub := range s.items {
			switch {
			case q == p:
				delete(s.items, q)
				sub.Name = req.FileName
				s.items[np] = sub
			case strings.HasPrefix(q, p+"/"):
				delete(s.items, q)
				nq := np + strings.TrimPrefix(q, p)
				sub.Dir = path.Dir(nq)
				s.items[nq] = sub
			}
		}

		writeJSON(w, http.StatusOK, map[string]any{})

		return
	}

	writeJSON(w, http.StatusNotFound, map[string]any{"code": "FileNotFound"})
}

func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FilePath string `json:"filePath"`
		FileType string `json:"fileType"`
		Size     int64  `json:"size"`
	}
	if !decode(w, r, &req) {
		return
	}

	if !strings.Contains(req.FileType, "/") {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": "InvalidFiles.0.mimeType"})

		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Not observed on the real service: refuse rather than guess.
	if _, ok := s.items[req.FilePath]; ok {
		writeJSON(w, http.StatusConflict, map[string]any{"code": "TargetFileExists"})

		return
	}

	sid := "sess-" + strconv.Itoa(len(s.sessions)+1)
	s.sessions[sid] = session{path: req.FilePath, mimeType: req.FileType}
	writeJSON(w, http.StatusOK, map[string]any{
		"sessionId": sid, "fileId": "777", "filePath": req.FilePath, "size": req.Size,
	})
}

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	sess, ok := s.sessions[r.PathValue("sid")]
	target := sess.path
	s.mu.Unlock()

	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{"code": "SessionNotFound"})

		return
	}

	_, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": "BadContentType"})

		return
	}

	mr := multipart.NewReader(r.Body, params["boundary"])

	var data []byte

	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"code": "BadMultipart"})

			return
		}

		if part.FormName() == "file" {
			data, _ = io.ReadAll(part)
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// The real service creates missing parents when createsFolders is true.
	s.addParents(path.Dir(target))
	s.add(target, false, data).MimeType = sess.mimeType
	writeJSON(w, http.StatusOK, map[string]any{"message": "Файлы загружены на Диск"})
}

func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)

	s.mu.Lock()
	defer s.mu.Unlock()

	for _, it := range s.items {
		if it.ID == id && !it.IsFolder {
			_, _ = w.Write(it.data)

			return
		}
	}

	w.WriteHeader(http.StatusNotFound)
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": "BadJSON"})

		return false
	}

	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
